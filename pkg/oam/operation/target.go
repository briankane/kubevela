/*
 Copyright 2026. The KubeVela Authors.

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
	"slices"
	"strings"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// FindTemplate reads the OperationTemplate name an Operation in namespace invokes: the namespace's own first, then
// vela-system's. A crate's is named <crate>/<line>/<name>, as a component's type is. The error is NotFound when neither
// has it.
func FindTemplate(ctx context.Context, c client.Reader, namespace, name string) (*v2alpha1.OperationTemplate, error) {
	_, _, _, isRef := naming.ParseReference(name)
	missing := apierrors.NewNotFound(v2alpha1.Resource("operationtemplates"), name)
	if !isRef && strings.Contains(name, "/") {
		return nil, missing
	}
	for _, ns := range []string{namespace, oam.SystemDefinitionNamespace} {
		tmpl := &v2alpha1.OperationTemplate{}
		err := c.Get(ctx, client.ObjectKey{Namespace: ns, Name: naming.DefinitionNameOf(name)}, tmpl)
		switch {
		case apierrors.IsNotFound(err):
		case err != nil:
			return nil, err
		case !isRef || TemplateReference(tmpl) == name:
			return tmpl, nil
		}
	}
	return nil, missing
}

// TemplateReference is what an Operation calls tmpl: <crate>/<line>/<name> for a crate's, its own name otherwise.
func TemplateReference(tmpl *v2alpha1.OperationTemplate) string {
	if ref, ok := naming.ReferenceOfMetadata(tmpl.Name, tmpl.Labels, tmpl.Annotations); ok {
		return ref
	}
	return tmpl.Name
}

// TemplateOf reads the OperationTemplate op, in namespace, runs. That of a change is vela-system's, whatever the namespace has
// of that name.
func TemplateOf(ctx context.Context, c client.Reader, namespace string, op *v2alpha1.Operation) (*v2alpha1.OperationTemplate, error) {
	if OfAChange(op) {
		namespace = oam.SystemDefinitionNamespace
	}
	return FindTemplate(ctx, c, namespace, op.Spec.Template)
}

// AsTemplate is taken, the copy that an Operation keeps of the template it runs, as that template.
func AsTemplate(taken *v2alpha1.OperationTemplateSnapshot) *v2alpha1.OperationTemplate {
	tmpl := &v2alpha1.OperationTemplate{Spec: taken.Spec}
	tmpl.Namespace, tmpl.Name = taken.Namespace, taken.Name
	return tmpl
}

// holderOf is the template that decides who may skip op, which holds something: the copy op took when it started, which stands
// when the template itself is deleted, or until then the template. It is nil where op never started and its template is gone:
// nobody can skip that one.
func holderOf(ctx context.Context, c client.Reader, op *v2alpha1.Operation) (*v2alpha1.OperationTemplate, error) {
	if op.Status.Template != nil {
		return AsTemplate(op.Status.Template), nil
	}
	tmpl, err := TemplateOf(ctx, c, op.Namespace, op)
	if err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	return tmpl, nil
}

// Scope is attach's scope, with the CRD's default for an object no API server has defaulted.
func Scope(attach *v2alpha1.OperationAttach) v2alpha1.OperationAttachScope {
	if attach.Scope == "" {
		return v2alpha1.OperationAttachScopeComponent
	}
	return attach.Scope
}

// CheckTargetKind says why target is not one a template of scope runs against, or returns nil.
func CheckTargetKind(scope v2alpha1.OperationAttachScope, target *v2alpha1.OperationTarget) error {
	switch {
	case scope == v2alpha1.OperationAttachScopeNone && target != nil:
		return fmt.Errorf("spec.target must be omitted for attach.scope %q", scope)
	case scope == v2alpha1.OperationAttachScopeNone:
		return nil
	case target == nil:
		return fmt.Errorf("spec.target is required for attach.scope %q", scope)
	case string(target.Kind) != string(scope):
		return fmt.Errorf("operation template is %q-scoped, cannot be invoked against a target of kind %q", scope, target.Kind)
	}
	return nil
}

// ErrNoTarget marks an error about a target that is not there. It adds nothing to the message.
var ErrNoTarget = noTarget{}

type noTarget struct{}

func (noTarget) Error() string { return "" }

// MatchComponent finds the component name of Application app among components, if a Component-scoped template
// attaches to it.
func MatchComponent(app string, components []common.ApplicationComponent, name string, attach *v2alpha1.OperationAttach) (*common.ApplicationComponent, error) {
	i := slices.IndexFunc(components, func(c common.ApplicationComponent) bool { return c.Name == name })
	if i < 0 {
		return nil, fmt.Errorf("component %q not found in application %q%w", name, app, ErrNoTarget)
	}
	if allowed := attach.AllowedComponentTypes; len(allowed) > 0 && !slices.ContainsFunc(allowed, func(want string) bool { return SameType(want, components[i].Type) }) {
		return nil, fmt.Errorf("operation template does not allow component type %q (allowed: %v)", components[i].Type, allowed)
	}
	return &components[i], nil
}

// RunName is what an Operation somebody starts of template against target is called: what ran, on what and when, and
// suffix to tell two of them apart. The first part is cut for the whole to fit a label.
func RunName(template string, target *v2alpha1.OperationTarget, now time.Time, suffix string) string {
	on := "op"
	if target != nil {
		on = target.Name
	}
	end := now.UTC().Format("-20060102-") + suffix
	what := naming.DefinitionNameOf(template) + "-" + on
	return strings.TrimRight(what[:min(len(what), maxChildName-len(end))], "-.") + end
}
