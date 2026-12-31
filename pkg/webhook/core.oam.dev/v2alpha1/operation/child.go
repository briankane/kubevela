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

package operation

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

const notAChild = "metadata: Forbidden: only KubeVela writes what says that another Operation dispatched this one"

// parentOf reads the Operation in ns that dispatched op.
func parentOf(ctx context.Context, live client.Reader, ns string, op *v2alpha1.Operation) (*v2alpha1.Operation, error) {
	ref, parent := oamoperation.ParentOf(op), &v2alpha1.Operation{}
	if ref == nil {
		return nil, apierrors.NewNotFound(v2alpha1.Resource("operations"), op.Labels[v2alpha1.LabelOperationParent])
	}
	if err := live.Get(ctx, client.ObjectKey{Namespace: ns, Name: ref.Name}, parent); err != nil {
		return nil, err
	}
	if parent.UID != ref.UID {
		return nil, apierrors.NewNotFound(v2alpha1.Resource("operations"), ref.Name)
	}
	return parent, nil
}

func (v *Validator) parentOf(ctx context.Context, ns string, op *v2alpha1.Operation) (*v2alpha1.Operation, error) {
	return parentOf(ctx, v.Live, ns, op)
}

// child admits an Operation another one dispatched. Only KubeVela creates one, and it is held to what its parent took
// when it started: the invoker, the templates and the Application. What the invoker may do was asked of them then, but for
// a cluster no step names outright.
func (v *Validator) child(ctx context.Context, req admission.Request, op *v2alpha1.Operation) admission.Response {
	if self, err := v.Self.Is(ctx, req.UserInfo); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if !self {
		return admission.Denied(notAChild)
	}
	parent, err := v.parentOf(ctx, req.Namespace, op)
	if apierrors.IsNotFound(err) {
		return admission.Denied("metadata.ownerReferences: Forbidden: the Operation that dispatched it is not there")
	}
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if why := notOf(op, parent); why != "" {
		return admission.Denied(why)
	}
	taken := oamoperation.TakenChild(parent.Status.Template, parent.Status.ChildTemplates, op.Spec.Template)
	if taken == nil {
		return admission.Denied(field.Forbidden(field.NewPath("spec", "template"),
			fmt.Sprintf("Operation %s did not take OperationTemplate %s when it started", parent.Name, op.Spec.Template)).Error())
	}
	tmpl := oamoperation.AsTemplate(taken)
	holder, err := v.holdingAbove(ctx, req.Namespace, op, parent, tmpl)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if holder != "" {
		return admission.Denied(field.Forbidden(field.NewPath("spec", "target"),
			fmt.Sprintf("Operation %s, which this one is part of, holds it until it is over", holder)).Error())
	}
	refusals, err := v.newClusters(ctx, req.Namespace, op, parent)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	refusals, warnings := underMode(refusals)
	if len(refusals) == 0 {
		if refusals, _, err = v.identity(ctx, req.Namespace, op, tmpl); err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		}
	}
	if len(refusals) == 0 {
		if refusals, _, err = v.misfits(ctx, req.Namespace, op, tmpl); err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		}
	}
	if len(refusals) > 0 {
		return admission.Denied(refusals.ToAggregate().Error()).WithWarnings(warnings...)
	}
	return admission.Allowed("").WithWarnings(warnings...)
}

// notOf is why op cannot be a child of parent as they stand, or "".
func notOf(op, parent *v2alpha1.Operation) string {
	depth := oamoperation.Depth(op)
	switch {
	case parent.DeletionTimestamp != nil || parent.IsTerminal():
		return fmt.Sprintf("metadata.ownerReferences: Forbidden: Operation %s is over", parent.Name)
	case op.Labels[v2alpha1.LabelOperationParent] != oamoperation.ParentLabel(parent.Name):
		return fmt.Sprintf("metadata.labels[%s]: Forbidden: it is not Operation %s's", v2alpha1.LabelOperationParent, parent.Name)
	case depth != oamoperation.Depth(parent)+1:
		return fmt.Sprintf("metadata.labels[%s]: Forbidden: KubeVela's mutating webhook did not record it", v2alpha1.LabelOperationDepth)
	case depth > oamoperation.MaxDepth:
		return fmt.Sprintf("metadata.labels[%s]: Forbidden: it would have %d Operations above it, and this hub allows %d (--operation-max-depth)", v2alpha1.LabelOperationDepth, depth, oamoperation.MaxDepth)
	case op.Spec.Invoker == nil || !equality.Semantic.DeepEqual(op.Spec.Invoker, parent.CurrentInvoker()):
		return fmt.Sprintf("spec.invoker: Forbidden: it is not Operation %s's", parent.Name)
	case parent.Spec.Target == nil || op.Spec.Target == nil || op.Spec.Target.ApplicationName() != parent.Spec.Target.ApplicationName():
		return fmt.Sprintf("spec.target: Forbidden: it is not in the Application Operation %s runs against", parent.Name)
	}
	return ""
}

// holdingAbove is the Operation among those op is under that has op's target for as long as op would wait for it, or "".
func (v *Validator) holdingAbove(ctx context.Context, ns string, op, parent *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplate) (string, error) {
	if !oamoperation.Exclusive(op, &tmpl.Spec) {
		return "", nil
	}
	for above := parent; ; {
		if taken := above.Status.Template; taken != nil && oamoperation.Exclusive(above, &taken.Spec) && oamoperation.SameTarget(above, op) {
			return above.Name, nil
		}
		if oamoperation.ParentOf(above) == nil {
			return "", nil
		}
		next, err := v.parentOf(ctx, ns, above)
		if err != nil {
			return "", client.IgnoreNotFound(err)
		}
		above = next
	}
}

// newClusters are the clusters op runs in that its parent does not and op's invoker may not operate on.
func (v *Validator) newClusters(ctx context.Context, ns string, op, parent *v2alpha1.Operation) (field.ErrorList, error) {
	var errs field.ErrorList
	for i, c := range op.Spec.Clusters {
		if slices.Contains(parent.Spec.Clusters, c) {
			continue
		}
		who := op.Spec.Invoker
		ask, err := oamoperation.AskerFor(ctx, v.Client, v.Decider, ns, access.Subject{User: who.User, Groups: who.Groups})
		if err != nil {
			return nil, err
		}
		ok, err := ask(access.VerbOperate, oamoperation.ClusterResource, c)
		if err != nil {
			return nil, err
		}
		if !ok {
			errs = append(errs, field.Forbidden(field.NewPath("spec", "clusters").Index(i), oamoperation.NotOnCluster(who.User, c, ns)))
		}
	}
	return errs, nil
}

// sameChild refuses a change, by anyone but KubeVela, to what says which Operation dispatched op.
func (v *Validator) sameChild(ctx context.Context, req admission.Request, op, old *v2alpha1.Operation) admission.Response {
	if equality.Semantic.DeepEqual(oamoperation.ChildMarks(op), oamoperation.ChildMarks(old)) &&
		equality.Semantic.DeepEqual(oamoperation.ParentOf(op), oamoperation.ParentOf(old)) {
		return admission.Allowed("")
	}
	if self, err := v.Self.Is(ctx, req.UserInfo); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if !self {
		return admission.Denied(notAChild)
	}
	return admission.Allowed("")
}
