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

package cli

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	authorizationv1 "k8s.io/api/authorization/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/assume"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/cmd/ui/params"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/schema"
	"github.com/oam-dev/kubevela/pkg/schema/form"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	uischema "github.com/oam-dev/kubevela/pkg/utils/schema"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

const (
	// FlagClusterTarget command flag for the cluster an Operation is run on, which --clusters does not say: that is where one
	// against something else runs.
	FlagClusterTarget = "cluster-target"
	// FlagPool command flag for the pool whose clusters an Operation is run on.
	FlagPool = "pool"
	// FlagShared command flag for the shared infrastructure an Operation is run for.
	FlagShared = "shared"
)

var operationPlaces = []struct {
	flag, usage string
	kind        fleet.Kind
	resource    string
}{
	{FlagClusterTarget, "the cluster to run on", fleet.KindCluster, "spokeclusters"},
	{FlagPool, "the pool to run on every cluster of; --clusters narrows them", fleet.KindPool, "clusterpools"},
	{FlagShared, "the shared infrastructure to run for, once, on the hub", fleet.KindShared, "sharedinfrastructures"},
}

func addOperationPlaceFlags(cmd *cobra.Command) {
	for _, p := range operationPlaces {
		cmd.Flags().String(p.flag, "", p.usage)
	}
}

// operationPlace is the kind and name of what --cluster-target, --pool or --shared names, or nil for none of them.
func operationPlace(cmd *cobra.Command) (*fleet.Place, error) {
	var out *fleet.Place
	was := ""
	for _, other := range []string{App, FlagComponent} {
		if cmd.Flags().Changed(other) {
			was = other
		}
	}
	for _, p := range operationPlaces {
		f := cmd.Flags().Lookup(p.flag)
		if f == nil || !f.Changed {
			continue
		}
		if was != "" {
			return nil, ui.Usagef("--%s and --%s can't be used together", was, p.flag)
		}
		if f.Value.String() == "" {
			return nil, ui.Usagef("--%s must not be empty", p.flag)
		}
		was, out = p.flag, &fleet.Place{Kind: p.kind, Name: f.Value.String()}
	}
	if out != nil && out.Kind != fleet.KindPool {
		if f := cmd.Flags().Lookup(FlagClusters); f != nil && f.Changed {
			return nil, ui.Usagef("--%s narrows the clusters of a pool or of an Application; leave it out with --%s", FlagClusters, was)
		}
	}
	return out, nil
}

// operationNamespaceAt is operationNamespace, except that a place is looked for where clusters are managed from.
func operationNamespaceAt(cmd *cobra.Command, c common.Args, place *fleet.Place) (string, error) {
	if place != nil && !cmd.Flags().Changed(Namespace) && !cmd.Flags().Changed("env") {
		return types.DefaultKubeVelaNS, nil
	}
	return operationNamespace(cmd, c)
}

// operationNamed is op as another `vela op` command takes it, which looks for clusters' nowhere by itself.
func operationNamed(cmd *cobra.Command, op *v2alpha1.Operation) string {
	for _, p := range operationPlaces {
		if cmd.Flags().Changed(p.flag) {
			return op.Name + " -n " + op.Namespace
		}
	}
	return op.Name
}

// operationRunner makes Operations as the person, or as a role they assume.
type operationRunner struct {
	*ui.UI

	cmd  *cobra.Command
	args []string
	from common.Args
	hub  client.Client

	who    *acting
	values *params.Flags
	// asked is what a form was answered with, and asks its fields.
	asked map[string]any
	asks  uischema.UISchema
}

// running builds a command that makes an Operation, and has it do run.
func running(cmd *cobra.Command, c common.Args, streams cmdutil.IOStreams, run func(context.Context, *operationRunner) error) *cobra.Command {
	who, values := &acting{ends: true}, &params.Flags{}
	who.addFlags(cmd)
	values.AddTo(cmd.Flags())
	cmd.Args = usageArgs(cobra.MaximumNArgs(1))
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		r := &operationRunner{UI: NewUI(streams), cmd: cmd, args: args, from: c, who: who, values: values}
		who.repeat = r.again
		var err error
		if r.hub, err = c.GetClient(); err != nil {
			return errors.Wrap(err, "failed to get k8s client")
		}
		return run(contextOf(cmd), r)
	}
	return cmd
}

// again is the command as it was given, with what was asked for.
func (r *operationRunner) again() []ui.Arg {
	return append(given(r.cmd, r.args), setArgs("", r.asks, r.asked)...)
}

func (r *operationRunner) repeat() {
	if r.asked == nil && r.who.in == "" {
		return
	}
	args := r.again()
	if r.who.in != "" {
		args = append(args, r.who.roleFlags(r.who.in)...)
	}
	r.Repeat(r.cmd.CommandPath(), args...)
}

// may has what is left be done as whoever may do needs.
func (r *operationRunner) may(ctx context.Context, needs ...assume.Need) error {
	if r.who.in != "" {
		return nil
	}
	// A refusal names the last need, which is then one they do not have.
	slices.SortStableFunc(needs, func(a, b assume.Need) int { return refusedLast(r.has(ctx, a), r.has(ctx, b)) })
	f, c, err := r.who.as(r.cmd, r.args, r.UI, velacmd.NewDelegateFactory(func() (client.Client, error) { return r.hub, nil }, r.from.GetConfig), r.from, needs...)
	if err != nil || r.who.in == "" {
		return err
	}
	r.hub, r.from = f.Client(), c
	return nil
}

func refusedLast(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return -1
	}
	return 1
}

func (r *operationRunner) has(ctx context.Context, n assume.Need) bool {
	review := &authorizationv1.SelfSubjectAccessReview{Spec: authorizationv1.SelfSubjectAccessReviewSpec{ResourceAttributes: &authorizationv1.ResourceAttributes{
		Verb: n.Verb, Group: n.Group, Resource: n.Resource, Subresource: n.Subresource, Name: n.Name, Namespace: n.Namespace}}}
	return r.hub.Create(ctx, review) == nil && review.Status.Allowed
}

// place reads the place that at names, in a role where the person may not.
func (r *operationRunner) place(ctx context.Context, at *fleet.Place, ns string) (*fleet.Place, error) {
	i := slices.IndexFunc(operationPlaces, func(p struct {
		flag, usage string
		kind        fleet.Kind
		resource    string
	}) bool {
		return p.kind == at.Kind
	})
	found, err := fleet.FindPlace(ctx, r.hub, at.Kind, ns, at.Name)
	if kerrors.IsForbidden(err) && r.who.in == "" {
		if err := r.may(ctx, fleetNeed("create", "operations", ns, ""), fleetNeed("get", operationPlaces[i].resource, ns, at.Name)); err != nil {
			return nil, err
		}
		found, err = fleet.FindPlace(ctx, r.hub, at.Kind, ns, at.Name)
	}
	return found, fleetError(err)
}

// offered are the templates that may be run in ns, looked for in a role where the person may not ask.
func (r *operationRunner) offered(ctx context.Context, ns string) ([]views.OperationTemplate, error) {
	out, err := offeredOperations(ctx, r.from, r.hub, ns)
	if !kerrors.IsForbidden(err) || r.who.in != "" {
		return out, err
	}
	var refused *assume.NotPermitted
	list := assume.Need{Verb: "list", Group: viewsGroupVersion.Group, Resource: "operationtemplates", Namespace: ns}
	switch as := r.may(ctx, fleetNeed("get", "operations", ns, ""), list, fleetNeed("create", "operations", ns, "")); {
	case errors.As(as, &refused) && len(refused.Candidates) == 0:
		return nil, ui.Exit(ui.CodeNotPermitted, "%w", err)
	case as != nil:
		return nil, as
	case r.who.in == "":
		return nil, err
	}
	return offeredOperations(ctx, r.from, r.hub, ns)
}

// operationNeeds are what KubeVela asks of whoever makes op, of a template in home whose worst step has impact.
func operationNeeds(op *v2alpha1.Operation, home, impact string) []assume.Need {
	needs := []assume.Need{fleetNeed("get", "operations", op.Namespace, ""), fleetNeed(access.VerbInvoke, "operationtemplates", op.Namespace, access.QualifiedName(home, op.Spec.Template))}
	clusters := op.Spec.Clusters
	switch {
	case op.Spec.Target.OfApplication():
		verb := access.VerbOperate
		if impact == "irreversible" {
			verb = access.VerbOperateIrreversible
		}
		needs = append(needs, fleetNeed(verb, "applications", op.Namespace, op.Spec.Target.ApplicationName()))
	case len(clusters) == 0:
		clusters = []string{multicluster.ClusterLocalName}
	}
	for _, c := range clusters {
		needs = append(needs, assume.Need{Verb: access.VerbOperate, Group: roles.GroupCluster, Resource: "virtualclusters", Namespace: op.Namespace, Name: c})
	}
	return append(needs, fleetNeed("create", "operations", op.Namespace, ""))
}

// create makes op. Where the hub refuses it, and a review of access says that it is for what the person may not do, it is
// tried again in a role that may.
func (r *operationRunner) create(ctx context.Context, op *v2alpha1.Operation, needs []assume.Need, opts ...client.CreateOption) error {
	if r.who.role != "" {
		if err := r.may(ctx, needs...); err != nil {
			return err
		}
	}
	err := r.hub.Create(ctx, op, opts...)
	if !kerrors.IsForbidden(err) {
		return err
	}
	if r.who.in != "" {
		return r.notEnough(ctx, needs, err)
	}
	var refused *assume.NotPermitted
	switch as := r.may(ctx, needs...); {
	case errors.As(as, &refused) && len(refused.Candidates) == 0:
		return ui.Exit(ui.CodeNotPermitted, "%w", err)
	case as != nil:
		return as
	case r.who.in == "":
		return err
	}
	if err = r.hub.Create(ctx, op, opts...); kerrors.IsForbidden(err) {
		return r.notEnough(ctx, needs, err)
	}
	return err
}

// notEnough is err as what the role taken lacks, where a review of access says that it is about that.
func (r *operationRunner) notEnough(ctx context.Context, needs []assume.Need, err error) error {
	needs = slices.DeleteFunc(slices.Clone(needs), func(n assume.Need) bool { return r.has(ctx, n) })
	if len(needs) == 0 {
		return err
	}
	return ui.Exit(ui.CodeNotPermitted, "%w", &assume.RoleNotEnough{Role: r.who.in, Needs: needs})
}

// operationRefused is err with what was being done, where it is not about a role to take.
func operationRefused(err error, doing string) error {
	var coded *ui.ExitError
	if errors.As(err, &coded) || errors.Is(err, ui.ErrCancelled) {
		return err
	}
	return errors.Wrap(err, doing)
}

// checkOperationPlace says why a template is not one to run on place.
func checkOperationPlace(template string, attach *v2alpha1.OperationAttach, place *fleet.Place) error {
	scope := opoperation.Scope(attach)
	switch {
	case scope == v2alpha1.OperationAttachScopeComponent, scope == v2alpha1.OperationAttachScopeApplication:
		return ui.Usagef("%s runs against %s of an Application, not on %s", template, map[bool]string{true: "a component", false: "the whole"}[scope == v2alpha1.OperationAttachScopeComponent], place.Kind)
	case scope == v2alpha1.OperationAttachScopeCluster && attach.Hook == nil:
		if place.Kind != fleet.KindCluster {
			return ui.Exit(ui.CodeUsage, "%w", checkOperationTarget(template, attach, nil))
		}
	case scope != v2alpha1.OperationAttachScopeNone:
		return checkOperationTarget(template, attach, nil)
	case place.Kind != fleet.KindShared && !fleet.ForClusters(attach):
		return ui.Usagef("%s does not say which clusters it is for: its template needs an attach.clusterSelector to be run on a %s", template, place.Kind)
	}
	return nil
}

// skippedCluster is one that an Operation is not run in, and why.
type skippedCluster struct{ name, why string }

// placeClusters are where a template that attaches so runs on place, of the clusters given, and those of them that it does
// not. attach is nil for one the person can't see, which KubeVela then checks.
func (r *operationRunner) placeClusters(ctx context.Context, place *fleet.Place, attach *v2alpha1.OperationAttach, given string) (in []string, skipped []skippedCluster, err error) {
	if place.Kind == fleet.KindShared {
		return []string{multicluster.ClusterLocalName}, nil, nil
	}
	if place.Kind == fleet.KindCluster {
		return place.Clusters, nil, nil
	}
	if given != "" && !strings.Contains(given, "=") {
		if in, _, err = resolveOperationClusters(ctx, r.from, r.hub, place.Namespace, given, nil); err != nil {
			return nil, nil, err
		}
		for _, c := range in {
			if !slices.Contains(place.Clusters, c) {
				return nil, nil, fmt.Errorf("pool %s has no cluster %s", place.Name, c)
			}
		}
		return in, nil, nil
	}
	for _, c := range place.Clusters {
		if slices.Contains(place.Leaving, c) {
			skipped = append(skipped, skippedCluster{c, "being deleted"})
		} else {
			in = append(in, c)
		}
	}
	if len(in) == 0 {
		return nil, nil, fmt.Errorf("pool %s has no clusters", place.Name)
	}
	known, some, err := clusterLabels(ctx, r.from, r.hub, place.Namespace)
	if err != nil || some {
		if given != "" {
			return nil, nil, errors.Wrapf(err, "--%s %s: you may not see the labels of the clusters; give their names instead", FlagClusters, given)
		}
		// KubeVela names those that the template is not for.
		return in, skipped, nil
	}
	asked, err := labels.Parse(given)
	if err != nil {
		return nil, nil, ui.Usagef("--%s: %w", FlagClusters, err)
	}
	var of map[string]labels.Set
	if attach != nil {
		of = map[string]labels.Set{}
	}
	all := in
	in = nil
	for _, c := range all {
		set, joined := known[c]
		switch {
		case !joined:
			skipped = append(skipped, skippedCluster{c, "not connected yet"})
			continue
		case !asked.Matches(set):
			continue
		}
		in = append(in, c)
		if of != nil {
			of[c] = set
		}
	}
	if len(in) == 0 && given != "" {
		return nil, nil, fmt.Errorf("no cluster of pool %s matches --%s %s", place.Name, FlagClusters, given)
	}
	if of != nil {
		fits, err := fleet.FitsClusters(attach, of)
		if err != nil {
			return nil, nil, err
		}
		for _, c := range in {
			if !slices.Contains(fits, c) {
				skipped = append(skipped, skippedCluster{c, "not one the operation is for"})
			}
		}
		in = fits
	}
	if len(in) == 0 {
		why := make([]string, len(skipped))
		for i, s := range skipped {
			why[i] = s.name + " is " + s.why
		}
		return nil, nil, fmt.Errorf("there is no cluster of pool %s to run it on: %s", place.Name, strings.Join(why, ", "))
	}
	return in, skipped, nil
}

// onPlace are those of offered that can be run on place.
func (r *operationRunner) onPlace(ctx context.Context, offered []views.OperationTemplate, place *fleet.Place) ([]views.OperationTemplate, error) {
	known, some, err := clusterLabels(ctx, r.from, r.hub, place.Namespace)
	unsure := err != nil || some
	clusters := place.Clusters
	if place.Kind == fleet.KindShared {
		clusters = []string{multicluster.ClusterLocalName}
	}
	of := map[string]labels.Set{}
	for _, c := range clusters {
		if set, ok := known[c]; ok {
			of[c] = set
		}
	}
	var out []views.OperationTemplate
	for i := range offered {
		attach, err := operationAttach(&offered[i])
		if err != nil {
			return nil, err
		}
		if checkOperationPlace(offered[i].Name, attach, place) != nil {
			continue
		}
		if attach.ClusterSelector != nil && !unsure {
			// One that can't be read fits nothing.
			if fits, _ := fleet.FitsClusters(attach, of); len(fits) == 0 {
				continue
			}
		}
		out = append(out, offered[i])
	}
	return out, nil
}

// pickTemplate is the template that the command names, or that is picked of those that fits gives.
func (r *operationRunner) pickTemplate(ctx context.Context, offered []views.OperationTemplate, fits func([]views.OperationTemplate) ([]views.OperationTemplate, error)) (string, error) {
	if len(r.args) > 0 {
		return r.args[0], nil
	}
	var options []ui.Option
	if r.Interactive() {
		may, err := fits(offered)
		if err != nil {
			return "", err
		}
		if len(may) == 0 {
			return "", errors.New("there is no operation you may run here")
		}
		for _, t := range may {
			options = append(options, ui.Option{Value: t.Spec.Name, Note: t.Spec.Description})
		}
	}
	name, err := r.Pick(ctx, "operation", "vela op "+r.cmd.Name()+" <template>", options)
	if err == nil {
		r.args = []string{name}
	}
	return name, err
}

// operationForm are the fields of the parameters that a template takes, or none where the person may not read them.
func (r *operationRunner) operationForm(ctx context.Context, ns, template string) (uischema.UISchema, error) {
	of, err := opoperation.FindTemplate(ctx, r.hub, ns, template)
	if err == nil {
		if of.Spec.Parameters == nil {
			return nil, nil
		}
		schemas, err := schema.GenerateParameterSchemas(ctx, of.Spec.Parameters.CUE)
		if err != nil {
			return nil, errors.Wrapf(err, "the parameters of %s can't be read", template)
		}
		return schemas.UI, nil
	}
	if !kerrors.IsForbidden(err) {
		return nil, client.IgnoreNotFound(err)
	}
	dc, err := openViews(r.from)
	if err != nil {
		return nil, nil //nolint:nilerr // KubeVela says which parameters are missing
	}
	item, err := dc.Resource(viewsGroupVersion.WithResource("operationtemplates")).Namespace(ns).Get(ctx, template, metav1.GetOptions{})
	if err != nil {
		return nil, nil //nolint:nilerr // as above
	}
	view := &views.OperationTemplate{}
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(item.Object, view); err != nil || view.Spec.Schema == nil {
		return nil, err
	}
	api, err := schema.ConvertOpenAPISchema2SwaggerObject(view.Spec.Schema.Raw)
	if err != nil {
		return nil, errors.Wrapf(err, "the parameters of %s can't be read", template)
	}
	// The schema requires a parameter that has a default too.
	api.Required = nil
	for _, p := range view.Spec.Parameters {
		if p.Required {
			api.Required = append(api.Required, p.Name)
		}
	}
	return form.FromOpenAPI(api), nil
}

// fillOperation gives op its parameters: those of --set and --values, or in a terminal where none are given, what a form is
// answered with. Whether it may be run at all is asked before the form.
func (r *operationRunner) fillOperation(ctx context.Context, op *v2alpha1.Operation, needs []assume.Need) error {
	set := len(r.values.Sets)+len(r.values.Files) > 0
	if !set && (op.Spec.Parameters != nil || !r.Interactive()) {
		return nil
	}
	asks, err := r.operationForm(ctx, op.Namespace, op.Spec.Template)
	if err != nil {
		return err
	}
	given, err := r.values.Read(asks, r.In)
	if err != nil {
		return err
	}
	if !set {
		if len(asks) == 0 {
			return nil
		}
		// Without its parameters it is refused whoever asks, so only a role to take, or not to, counts here.
		var refused *assume.NotPermitted
		if err := r.hub.Create(ctx, op.DeepCopy(), client.DryRunAll); kerrors.IsForbidden(err) {
			if err := r.may(ctx, needs...); err != nil && (!errors.As(err, &refused) || len(refused.Candidates) > 0) {
				return err
			}
		}
	}
	if len(asks) > 0 {
		if given, err = (params.Form{Schema: asks}).Fill(ctx, r.UI, given); err != nil {
			return err
		}
		if !set {
			r.asks, r.asked = asks, given
		}
	}
	return putProps(&op.Spec.Parameters, given)
}
