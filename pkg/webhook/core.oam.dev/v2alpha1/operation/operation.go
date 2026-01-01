/*
Copyright 2026 The KubeVela Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package operation checks a KEP-2.15 Operation as the person invoking it (KEP-2.37, Operations).
package operation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	admissionv1 "k8s.io/api/admission/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation/field"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	velaaccess "github.com/oam-dev/kubevela/pkg/controller/access"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// Path is where the API server sends Operations.
const Path = "/validating-core-oam-dev-v2alpha1-operations"

// RegisterValidatingHandler serves Path and TemplatePath, deciding by SubjectAccessReview so every authorizer the
// hub runs answers. noRevisions is whether the hub keeps no ApplicationRevisions.
func RegisterValidatingHandler(mgr manager.Manager, noRevisions bool) {
	mgr.GetWebhookServer().Register(Path, &webhook.Admission{Handler: &Validator{
		Client: mgr.GetClient(), Live: mgr.GetAPIReader(), Self: &Self{Client: mgr.GetClient()}, Decider: access.Logged(access.Review{Client: mgr.GetClient()})}})
	mgr.GetWebhookServer().Register(TemplatePath, &webhook.Admission{Handler: &TemplateValidator{NoRevisions: noRevisions,
		Client: mgr.GetClient(), Decider: access.Logged(access.Review{Client: mgr.GetClient()})}})
}

// Validator admits an Operation only if its invoker may invoke the template, operate on the Application it
// acts on (operate-irreversible when a step is Irreversible) and operate on each cluster it runs in, all asked in
// the Operation's namespace; only if whoever its steps run as holds what the template requires there; and only if its target,
// clusters and parameters fit the template. The invoker is checked whether
// or not the hub has Tenants, and under --access-mode=off too: only audit turns those refusals into warnings.
//
// One that another Operation dispatches is checked against that one instead (child), one that migrates a Component
// against its Application (migration), one that removes a Tenant, a Project, an addon or an Application against that (removal), and one
// that upgrades an addon against its Application (upgrade).
type Validator struct {
	Client client.Client
	// Live reads past the cache: a child is created right after its parent records what it may dispatch.
	Live    client.Reader
	Decider access.Decider
	Self    *Self
}

// Handle implements admission.Handler.
func (v *Validator) Handle(ctx context.Context, req admission.Request) admission.Response {
	if req.Operation != admissionv1.Create && req.Operation != admissionv1.Update {
		return admission.Allowed("")
	}
	if req.Operation == admissionv1.Update {
		op, old, err := versions(req)
		if err != nil {
			return admission.Errored(http.StatusBadRequest, err)
		}
		if req.SubResource == statusSubresource {
			return v.status(ctx, req, op, old)
		}
		// The CRD says so too, but Helm never updates a CRD it has installed.
		if !equality.Semantic.DeepEqual(old.Spec, op.Spec) {
			return admission.Denied("spec is immutable; create another Operation instead")
		}
		return v.sameChild(ctx, req, op, old)
	}
	op := &v2alpha1.Operation{}
	if err := json.Unmarshal(req.Object.Raw, op); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if op.Spec.Pool != nil && (op.Spec.Migration != nil || op.Spec.Removal != nil || op.Spec.Upgrade != nil || oamoperation.IsChild(op)) {
		return admission.Denied("spec.pool: Forbidden: one that migrates, removes, upgrades or was dispatched by another is not for a pool")
	}
	if op.Spec.Upgrade != nil {
		return v.upgrade(ctx, req, op)
	}
	if op.Spec.Migration != nil && op.Spec.Removal == nil {
		return v.migration(ctx, req, op)
	}
	if op.Spec.Removal != nil {
		return v.removal(ctx, req, op)
	}
	if oamoperation.IsChild(op) {
		return v.child(ctx, req, op)
	}
	if resp := checkInvoker(ctx, v.Live, op, req.UserInfo); !resp.Allowed {
		return resp
	}
	tmpl, err := oamoperation.FindTemplate(ctx, v.Client, req.Namespace, op.Spec.Template)
	if apierrors.IsNotFound(err) {
		return admission.Denied(noTemplate(req.Namespace, op).Error())
	}
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	reached, err := oamoperation.Reach(ctx, v.Client, tmpl)
	var broken *oamoperation.DispatchError
	if err != nil && !errors.As(err, &broken) {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	refusals, err := v.mayRun(ctx, req, op, tmpl, reached)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	refusals, warnings := underMode(refusals)
	var causes []metav1.StatusCause
	if len(refusals) == 0 && tmpl.Spec.Attach.Hook != nil {
		refusals = field.ErrorList{field.Forbidden(field.NewPath("spec", "template"),
			fmt.Sprintf("OperationTemplate %s is a hook: KubeVela runs it when %s", tmpl.Name, whenRun(&tmpl.Spec.Attach)))}
	}
	if len(refusals) == 0 && broken != nil {
		refusals = field.ErrorList{field.Forbidden(field.NewPath("spec", "template"), fmt.Sprintf("OperationTemplate %s/%s cannot run: %s", tmpl.Namespace, tmpl.Name, broken))}
	}
	if len(refusals) == 0 {
		if refusals, causes, err = v.identity(ctx, req.Namespace, op, tmpl); err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		}
	}
	// Someone who may not run it learns nothing about the target.
	if len(refusals) == 0 {
		var told []string
		if refusals, told, err = v.misfits(ctx, req.Namespace, op, tmpl); err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		}
		warnings = append(warnings, told...)
	}
	if len(refusals) == 0 && op.Spec.Pool != nil {
		if why, err := v.pool(ctx, req, op); err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		} else if why != "" {
			refusals = field.ErrorList{field.Forbidden(field.NewPath("spec", "pool"), why)}
		}
	}
	if len(refusals) > 0 {
		return denied(refusals, causes).WithWarnings(warnings...)
	}
	if ahead, err := oamoperation.Ahead(ctx, v.Client, op, &tmpl.Spec); err == nil && len(ahead) > 0 {
		warnings = append(warnings, fmt.Sprintf("this Operation will wait for %s, which has the same target", strings.Join(ahead, ", ")))
	}
	if held, needed, err := oamoperation.WouldHold(ctx, v.Client, tmpl); err == nil && len(held) > 0 {
		says := "this Operation will wait before %s until approved by %d other than %s"
		if a := tmpl.Spec.Approval; a != nil && len(a.Rules) > 0 {
			// Its rules are worked out when it starts, and held is with all of them applying.
			says = "this Operation may wait before %s until approved by up to %d other than %s"
		}
		warnings = append(warnings, fmt.Sprintf(says, strings.Join(held, ", "), needed, req.UserInfo.Username))
	}
	return admission.Allowed("").WithWarnings(warnings...)
}

// mayRun is what refusals says, or, to somebody it refuses nothing, that tmpl is not to be run by anybody.
func (v *Validator) mayRun(ctx context.Context, req admission.Request, op *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplate, reached []*v2alpha1.OperationTemplate) (field.ErrorList, error) {
	refusals, err := v.refusals(ctx, req, op, tmpl, reached)
	if err != nil || len(refusals) > 0 {
		return refusals, err
	}
	why, err := oamoperation.TakenAway(ctx, v.Client, tmpl)
	if err != nil || why == "" {
		return nil, err
	}
	return field.ErrorList{field.Forbidden(field.NewPath("spec", "template"), why)}, nil
}

// denied refuses a request for refusals, with what they come down to in status.details.causes.
func denied(refusals field.ErrorList, causes []metav1.StatusCause) admission.Response {
	resp := admission.Denied(refusals.ToAggregate().Error())
	if len(causes) > 0 {
		resp.Result.Details = &metav1.StatusDetails{Causes: causes}
	}
	return resp
}

// underMode is what is left of refusals under --access-mode, and the warnings audit makes of the rest.
func underMode(refusals field.ErrorList) (field.ErrorList, []string) {
	if access.AccessMode != access.ModeAudit {
		return refusals, nil
	}
	var warnings []string
	for _, r := range refusals {
		warnings = append(warnings, "--access-mode=enforce would refuse "+r.Error())
	}
	return nil, warnings
}

// whenRun is the change that KubeVela runs a template with attach, a hook, for.
func whenRun(attach *v2alpha1.OperationAttach) string {
	if when := oamoperation.RunsWhen(attach); when != "" {
		return when
	}
	return "a component changes to the type it migrates to"
}

func noTemplate(ns string, op *v2alpha1.Operation) *field.Error {
	return field.NotFound(field.NewPath("spec", "template"),
		fmt.Sprintf("no OperationTemplate %s in %s or %s", op.Spec.Template, ns, oam.SystemDefinitionNamespace))
}

// identity is why op has nobody to run as, or what whoever it has lacks of what the template requires. It is refused
// under audit too: it could not finish.
func (v *Validator) identity(ctx context.Context, ns string, op *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplate) (field.ErrorList, []metav1.StatusCause, error) {
	at := field.NewPath("spec", "template")
	who, err := oamoperation.RunsAs(ctx, ns, tmpl.Namespace, tmpl.Spec.RunAs, op.Spec.Invoker)
	if errors.Is(err, oamoperation.ErrProjectNotRead) {
		return nil, nil, err
	}
	if err != nil {
		return field.ErrorList{field.Forbidden(at, err.Error())}, nil, nil
	}
	lacks, err := oamoperation.Lacks(ctx, v.Client, ns, who, tmpl.Spec.RunAs)
	if err != nil || len(lacks) == 0 {
		return nil, nil, err
	}
	causes := make([]metav1.StatusCause, len(lacks))
	for i, l := range lacks {
		causes[i] = metav1.StatusCause{Type: oamoperation.CauseLacksAccess, Field: at.String(), Message: l}
	}
	return field.ErrorList{field.Forbidden(at, fmt.Sprintf("OperationTemplate %s/%s runs as %s, which may not in %s: %s",
		tmpl.Namespace, tmpl.Name, who.GetName(), ns, strings.Join(lacks, ", ")))}, causes, nil
}

// misfits are the ways op does not fit tmpl, and what to warn its invoker of if there are none.
func (v *Validator) misfits(ctx context.Context, ns string, op *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplate) (field.ErrorList, []string, error) {
	spec := field.NewPath("spec")
	var errs field.ErrorList
	if _, err := oamoperation.ResolveParameters(tmpl.Spec.Parameters, op.Spec.Parameters); err != nil {
		errs = append(errs, field.Invalid(spec.Child("parameters"), field.OmitValueType{}, err.Error()))
	}
	target, attach := op.Spec.Target, &tmpl.Spec.Attach
	if err := oamoperation.CheckTargetKind(oamoperation.Scope(attach), target); err != nil {
		return append(errs, field.Forbidden(spec.Child("target"), err.Error())), nil, nil
	}
	if target == nil {
		misplaced, warnings, err := v.misplaced(ctx, op, tmpl, nil)
		return append(errs, misplaced...), warnings, err
	}
	if target.Kind == v2alpha1.OperationTargetCluster {
		if _, err := oamoperation.TargetCluster(ctx, v.Client, ns, target.Name); errors.Is(err, oamoperation.ErrNoTarget) {
			return append(errs, field.NotFound(spec.Child("target"), err.Error())), nil, nil
		} else if err != nil {
			return nil, nil, err
		}
		if len(op.Spec.Clusters) > 0 && !slices.Equal(op.Spec.Clusters, []string{target.Name}) {
			return append(errs, field.Forbidden(spec.Child("clusters"), "it runs in cluster "+target.Name+", its target, and in no other: leave clusters out")), nil, nil
		}
		misplaced, warnings, err := v.misplaced(ctx, op, tmpl, nil)
		return append(errs, misplaced...), warnings, err
	}
	app := &v1beta1.Application{}
	if err := v.Client.Get(ctx, client.ObjectKey{Namespace: ns, Name: target.ApplicationName()}, app); err != nil {
		if apierrors.IsNotFound(err) {
			return append(errs, field.NotFound(spec.Child("target"), fmt.Sprintf("no Application %s in %s", target.ApplicationName(), ns))), nil, nil
		}
		return nil, nil, err
	}
	var err error
	if target.Kind == v2alpha1.OperationTargetComponent {
		_, err = oamoperation.MatchComponent(app.Name, app.Spec.Components, target.Name, attach)
	} else {
		err = oamoperation.MatchesApplication(app, attach)
	}
	if err != nil {
		return append(errs, field.Forbidden(spec.Child("target"), err.Error())), nil, nil
	}
	misplaced, warnings, err := v.misplaced(ctx, op, tmpl, app)
	return append(errs, misplaced...), warnings, err
}

// misplaced are the clusters op may not run in: those its target, in app, is not dispatched to, and those tmpl's
// clusterSelector leaves out. app is nil for an op whose target is not in one.
func (v *Validator) misplaced(ctx context.Context, op *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplate, app *v1beta1.Application) (field.ErrorList, []string, error) {
	at, target, selector := field.NewPath("spec", "clusters"), op.Spec.Target, tmpl.Spec.Attach.ClusterSelector
	var placements []oamoperation.Placement
	what, once := "OperationTemplate "+tmpl.Name, tmpl.Spec.Attach.Once()
	if once && len(op.Spec.Clusters) > 0 {
		if !slices.Equal(op.Spec.Clusters, []string{multicluster.ClusterLocalName}) {
			return field.ErrorList{field.Forbidden(at, what+" runs once, in the hub, for the whole Application: leave clusters out")}, nil, nil
		}
		return nil, nil, nil
	}
	if target.OfApplication() && !once {
		var err error
		if placements, err = oamoperation.Placements(ctx, v.Client, app, target); err != nil {
			return nil, nil, err
		}
		what = fmt.Sprintf("%s %s", target.Kind, target.Name)
		if len(placements) == 0 {
			return field.ErrorList{field.Forbidden(at.Root().Child("target"), what+" is not dispatched to any cluster yet")}, nil, nil
		}
	}
	dispatched := oamoperation.ClusterNames(placements)
	if len(op.Spec.Clusters) == 0 {
		if selector != nil {
			if target != nil && target.Kind == v2alpha1.OperationTargetCluster {
				return field.ErrorList{field.Forbidden(at, fmt.Sprintf("OperationTemplate %s does not run in cluster %s: its clusterSelector is %s",
					tmpl.Name, target.Name, metav1.FormatLabelSelector(selector)))}, nil, nil
			}
			return field.ErrorList{field.Forbidden(at, fmt.Sprintf("the clusterSelector of OperationTemplate %s, %s, matches no cluster %s is in",
				tmpl.Name, metav1.FormatLabelSelector(selector), what))}, nil, nil
		}
		return field.ErrorList{field.Forbidden(at, "KubeVela's mutating webhook did not record where it runs")}, nil, nil
	}
	var errs field.ErrorList
	var there []string
	for i, c := range op.Spec.Clusters {
		if target.OfApplication() {
			p := slices.IndexFunc(placements, func(p oamoperation.Placement) bool { return p.Cluster == c })
			if p < 0 {
				errs = append(errs, field.Forbidden(at.Index(i), fmt.Sprintf("%s is not in cluster %s, only in %s", what, c, strings.Join(dispatched, ", "))))
				continue
			}
			if _, err := placements[p].Namespace(); err != nil {
				errs = append(errs, field.Forbidden(at.Index(i), fmt.Sprintf("%s: %s", what, err)))
				continue
			}
		} else if _, err := multicluster.GetVirtualCluster(ctx, v.Client, c); errors.Is(err, multicluster.ErrClusterNotExists) {
			errs = append(errs, field.NotFound(at.Index(i), c))
			continue
		} else if err != nil {
			return nil, nil, err
		}
		there = append(there, c)
	}
	if selector == nil {
		return errs, nil, nil
	}
	allowed, excluded, err := oamoperation.SelectClusters(ctx, v.Client, selector, there)
	if err != nil {
		return nil, nil, err
	}
	for _, c := range excluded {
		errs = append(errs, field.Forbidden(at.Index(slices.Index(op.Spec.Clusters, c)), fmt.Sprintf("OperationTemplate %s does not run in cluster %s: its clusterSelector is %s",
			tmpl.Name, c, metav1.FormatLabelSelector(selector))))
	}
	if len(errs) > 0 || !target.OfApplication() {
		return errs, nil, nil
	}
	// Left to KubeVela, the clusters are all the selector allows.
	could, not, err := oamoperation.SelectClusters(ctx, v.Client, selector, dispatched)
	if err != nil || len(not) == 0 || len(could) != len(allowed) {
		return nil, nil, err
	}
	return nil, []string{fmt.Sprintf("this Operation does not run in %s, where %s also is: the template's clusterSelector is %s",
		strings.Join(not, ", "), what, metav1.FormatLabelSelector(selector))}, nil
}

func (v *Validator) asker(ctx context.Context, req admission.Request) (oamoperation.Asker, error) {
	return oamoperation.AskerFor(ctx, v.Client, v.Decider, req.Namespace, access.Subject{User: req.UserInfo.Username, Groups: req.UserInfo.Groups})
}

// mayUse is why whoever made req does not hold verb on tmpl, or nil. In a project under a ceiling, a template from
// outside it is answered as one that is not there, and the reason logged.
func (v *Validator) mayUse(ctx context.Context, req admission.Request, ask oamoperation.Asker, verb string, op *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplate) (*field.Error, error) {
	ns, qualified := req.Namespace, access.QualifiedName(tmpl.GetNamespace(), tmpl.GetName())
	ok, err := ask(verb, "operationtemplates", qualified)
	if err != nil || ok {
		return nil, err
	}
	refusal := field.Forbidden(field.NewPath("spec", "template"), fmt.Sprintf("%s may not %s OperationTemplate %s/%s: no role they hold grants %s on operationtemplates %s in %s",
		req.UserInfo.Username, verb, tmpl.GetNamespace(), tmpl.GetName(), verb, qualified, ns))
	untold, err := untold(ctx, v.Client, ns, tmpl)
	if err != nil {
		return nil, err
	}
	if untold {
		klog.InfoS("OperationTemplate refused, answered as not found", "operation", klog.KRef(ns, req.Name), "reason", refusal.Detail)
		return noTemplate(ns, op), nil
	}
	return refusal, nil
}

// answererRefusals are why whoever made req does not hold verb, to approve or to skip, on op's template. What they may do to
// its target is not asked: they answer for what the template does, or for doing without it.
func (v *Validator) answererRefusals(ctx context.Context, req admission.Request, verb string, op *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplate) (field.ErrorList, error) {
	ask, err := v.asker(ctx, req)
	if err != nil {
		return nil, err
	}
	refusal, err := v.mayUse(ctx, req, ask, verb, op, tmpl)
	if err != nil || refusal == nil {
		return nil, err
	}
	return field.ErrorList{refusal}, nil
}

// refusals are the checks of KEP-2.37 the invoker fails, for op and for all it may dispatch, which reached is. Whoever is
// told a template is not there is told nothing else.
//
// Of a migration, or the removal of an Application or a component, only the Application and the clusters are asked about: its template is
// granted to nobody, and whoever may change the Application, or delete it, sets off as much.
func (v *Validator) refusals(ctx context.Context, req admission.Request, op *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplate, reached []*v2alpha1.OperationTemplate) (field.ErrorList, error) {
	if op.Spec.Removal != nil && op.Spec.Removal.Application == nil && op.Spec.Removal.Component == nil {
		return v.changerRefusals(ctx, req, op, "delete")
	}
	if op.Spec.Upgrade != nil {
		return v.changerRefusals(ctx, req, op, "update")
	}
	ns, who, spec := req.Namespace, req.UserInfo.Username, field.NewPath("spec")
	ask, err := v.asker(ctx, req)
	if err != nil {
		return nil, err
	}
	var errs field.ErrorList
	hook := oamoperation.OfAChange(op)
	if !hook {
		refusal, err := v.mayUse(ctx, req, ask, access.VerbInvoke, op, tmpl)
		switch {
		case err != nil:
			return nil, err
		case refusal != nil && refusal.Type == field.ErrorTypeNotFound:
			return field.ErrorList{refusal}, nil
		case refusal != nil:
			errs = append(errs, refusal)
		}
	}
	if op.Spec.Target.OfApplication() {
		app, verb := op.Spec.Target.ApplicationName(), access.VerbOperate
		for _, t := range append([]*v2alpha1.OperationTemplate{tmpl}, reached...) {
			if worst, err := irreversible(t); err != nil {
				return nil, err
			} else if worst && !hook {
				verb = access.VerbOperateIrreversible
			}
		}
		ok, err := ask(verb, "applications", app)
		if err != nil {
			return nil, err
		}
		if !ok {
			// Where the target is dispatched, which the clusters may tell, is not for them to know.
			return append(errs, field.Forbidden(spec.Child("target"), fmt.Sprintf("%s may not %s on Application %s in %s", who, verb, app, ns))), nil
		}
	}
	for i, c := range op.Spec.Clusters {
		ok, err := ask(access.VerbOperate, oamoperation.ClusterResource, c)
		if err != nil {
			return nil, err
		}
		if !ok {
			errs = append(errs, field.Forbidden(spec.Child("clusters").Index(i), oamoperation.NotOnCluster(who, c, ns)))
		}
	}
	if tmpl.Spec.Attach.Once() && op.Spec.Target != nil {
		away, err := v.unasked(ctx, ns, op)
		if err != nil {
			return nil, err
		}
		for _, c := range away {
			ok, err := ask(access.VerbOperate, oamoperation.ClusterResource, c)
			if err != nil {
				return nil, err
			}
			if !ok {
				errs = append(errs, field.Forbidden(spec.Child("target"), fmt.Sprintf("%s may not operate on cluster %s, which Application %s is in, for %s",
					who, c, op.Spec.Target.ApplicationName(), ns)))
			}
		}
	}
	if hook {
		return errs, nil
	}
	below, err := childRefusals(ask, ns, who, op, tmpl, reached)
	return append(errs, below...), err
}

// unasked are the clusters that op, which runs once in the hub, acts on without running there: those its Application is in.
func (v *Validator) unasked(ctx context.Context, ns string, op *v2alpha1.Operation) ([]string, error) {
	app := &v1beta1.Application{}
	if err := v.Client.Get(ctx, client.ObjectKey{Namespace: ns, Name: op.Spec.Target.ApplicationName()}, app); err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	placements, err := oamoperation.Placements(ctx, v.Client, app, op.Spec.Target)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(oamoperation.ClusterNames(placements), func(c string) bool { return slices.Contains(op.Spec.Clusters, c) }), nil
}

// childRefusals are why who may not have op do what its steps say: dispatch a template that takes a grant of its own, or go
// to a cluster they name. It is asked before op starts, so that as little as can be is refused half way.
func childRefusals(ask oamoperation.Asker, ns, who string, op *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplate, reached []*v2alpha1.OperationTemplate) (field.ErrorList, error) {
	at := field.NewPath("spec", "template")
	var errs field.ErrorList
	asked := map[string]bool{}
	mayReach := func(step, does, cluster string) error {
		if cluster == "" || asked[cluster] || slices.Contains(op.Spec.Clusters, cluster) {
			return nil
		}
		asked[cluster] = true
		ok, err := ask(access.VerbOperate, oamoperation.ClusterResource, cluster)
		if err == nil && !ok {
			errs = append(errs, field.Forbidden(at, fmt.Sprintf("its step %s %s cluster %s, and %s may not operate on it for %s", step, does, cluster, who, ns)))
		}
		return err
	}
	// Parameters that do not fit are refused elsewhere.
	params, _ := oamoperation.ResolveParameters(tmpl.Spec.Parameters, op.Spec.Parameters)
	for _, t := range append([]*v2alpha1.OperationTemplate{tmpl}, reached...) {
		if t != tmpl && oamoperation.NeedsDirectGrant(&t.Spec) {
			qualified := access.QualifiedName(t.Namespace, t.Name)
			ok, err := ask(access.VerbInvoke, "operationtemplates", qualified)
			if err != nil {
				return nil, err
			}
			if !ok {
				errs = append(errs, field.Forbidden(at, fmt.Sprintf("it dispatches OperationTemplate %s/%s, which takes a grant of its own, and no role %s holds grants invoke on operationtemplates %s in %s",
					t.Namespace, t.Name, who, qualified, ns)))
			}
		}
		// What a dispatched template is given is not known yet. A cluster that cannot be told now is asked about when its
		// Operation is created, or when a step gets to it.
		var given map[string]interface{}
		if t == tmpl {
			given = params
		}
		for _, s := range oamoperation.ClustersNamed(&t.Spec, given) {
			if err := mayReach(s.Step, "goes to", s.Cluster); err != nil {
				return nil, err
			}
		}
		dispatches, err := oamoperation.Dispatches(&t.Spec)
		if err != nil {
			// Whoever may run it is told why it cannot be.
			continue
		}
		for _, d := range dispatches {
			if err := mayReach(d.Step, "runs in", d.ClusterGiven(given)); err != nil {
				return nil, err
			}
		}
	}
	return errs, nil
}

func irreversible(tmpl *v2alpha1.OperationTemplate) (bool, error) {
	obj, err := runtime.DefaultUnstructuredConverter.ToUnstructured(tmpl)
	return err == nil && velaaccess.TemplateImpact(obj) == v1alpha1.OperationImpact("irreversible"), err
}

// untold reports whether those in ns are not told of tmpl: a ceiling limits them, and it is not their project's own.
func untold(ctx context.Context, cli client.Client, ns string, tmpl *v2alpha1.OperationTemplate) (bool, error) {
	if tmpl.Namespace == ns || access.AccessMode == access.ModeAudit || !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) {
		return false, nil
	}
	m, err := tenancy.Lookup(ctx, cli, ns)
	return tenancy.Limited(m.Chain), err
}
