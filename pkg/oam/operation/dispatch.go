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
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// DispatchStepType is the step that starts an Operation for each component it selects, and waits for them.
const DispatchStepType = "dispatch-operations"

// DefaultMaxDepth is the default of --operation-max-depth.
const DefaultMaxDepth = 3

// MaxReached is how many templates one may dispatch, itself or through those it does: what status.childTemplates holds.
const MaxReached = 16

var (
	// MaxDepth is how many Operations may be above another, hub wide (--operation-max-depth).
	MaxDepth = DefaultMaxDepth
	// RequireDirectGrant has every template need the invoke verb of its own to be dispatched, hub wide
	// (--operation-require-direct-grant).
	RequireDirectGrant bool
)

// NeedsDirectGrant reports whether dispatching a template with spec takes the invoke verb on it.
func NeedsDirectGrant(spec *v2alpha1.OperationTemplateSpec) bool {
	return RequireDirectGrant || spec.RequireDirectGrant
}

// OnMissing values: what a dispatch step does when it selects no component.
const (
	OnMissingFail = "Fail"
	OnMissingSkip = "Skip"
)

// ComponentSelector picks components of an Application by all it gives.
type ComponentSelector struct {
	// ComponentType with no version is any version of it.
	ComponentType string `json:"componentType,omitempty"`
	// MatchLabels are labels of the component's main object.
	MatchLabels map[string]string `json:"matchLabels,omitempty"`
}

// ChildFailure is what children that did not succeed do to the step that dispatched them.
type ChildFailure struct {
	// FailFast fails the step at the first of them.
	FailFast bool
	// All has every one of them succeed, once all are over.
	All bool
	// Threshold is how many must succeed, once all are over: one, if nil.
	Threshold *int
}

// Needs is how many of n children must succeed.
func (f ChildFailure) Needs(n int) int {
	if f.FailFast || f.All {
		return n
	}
	return ptr.Deref(f.Threshold, 1)
}

// UnmarshalJSON implements json.Unmarshaler.
func (f *ChildFailure) UnmarshalJSON(raw []byte) error {
	*f = ChildFailure{}
	if raw = bytes.TrimSpace(raw); len(raw) > 0 && raw[0] == '{' {
		given := struct {
			Threshold *int `json:"threshold"`
		}{}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&given); err != nil || given.Threshold == nil {
			return fmt.Errorf("onChildFailure is continue, failFast or {threshold: <n>}, not %s", raw)
		}
		if *given.Threshold < 0 {
			return fmt.Errorf("onChildFailure: threshold must be 0 or more, not %d", *given.Threshold)
		}
		f.Threshold = given.Threshold
		return nil
	}
	switch string(raw) {
	case `null`, `""`, `"continue"`:
		return nil
	case `"failFast"`:
		f.FailFast = true
		return nil
	}
	return fmt.Errorf("onChildFailure is continue, failFast or {threshold: <n>}, not %s", raw)
}

// DispatchProperties are the properties of a dispatch step.
type DispatchProperties struct {
	Selector          ComponentSelector            `json:"selector"`
	Template          string                       `json:"template"`
	Cluster           string                       `json:"cluster,omitempty"`
	Parameters        map[string]interface{}       `json:"parameters,omitempty"`
	InheritParameters []string                     `json:"inheritParameters,omitempty"`
	OnChildFailure    *ChildFailure                `json:"onChildFailure,omitempty"`
	OnMissing         string                       `json:"onMissing,omitempty"`
	Retention         *v2alpha1.OperationRetention `json:"retention,omitempty"`
}

// Failure is what children that did not succeed do to the step in op: what it says, or that one is enough. All of them must
// where an Application is removed, since what they were to keep goes next.
func (p *DispatchProperties) Failure(op *v2alpha1.Operation) ChildFailure {
	if p.OnChildFailure != nil {
		return *p.OnChildFailure
	}
	return ChildFailure{All: op.Spec.Removal != nil}
}

// ClustersIn are the clusters the step dispatches in, for the workflow of op in cluster: the one it names, or that one. The
// removal of an Application has one workflow for all the clusters it is in, so it is each of those.
func (p *DispatchProperties) ClustersIn(op *v2alpha1.Operation, cluster string) []string {
	switch r := op.Spec.Removal; {
	case p.Cluster != "":
		return []string{p.Cluster}
	case r != nil && r.Application != nil && len(r.Application.Clusters) > 0:
		return r.Application.Clusters
	}
	return []string{cluster}
}

// Dispatch is a dispatch step of a template: the Index-th, or the Sub-th inside that where Sub is not -1.
type Dispatch struct {
	DispatchProperties
	Step       string
	Index, Sub int
}

// DispatchError is what is wrong with a dispatch step, for its author to mend.
type DispatchError struct {
	Dispatch
	Why string
}

// Error implements error.
func (e *DispatchError) Error() string { return "step " + e.Step + " " + e.Why }

func isDispatch(typ string) bool {
	name, _, _ := strings.Cut(typ, "@")
	return name == DispatchStepType
}

// Dispatches are the dispatch steps of spec.
func Dispatches(spec *v2alpha1.OperationTemplateSpec) ([]Dispatch, error) {
	var out []Dispatch
	add := func(s *oamv1alpha1.WorkflowStepBase, i, sub int) error {
		if !isDispatch(s.Type) {
			return nil
		}
		d := Dispatch{Step: s.Name, Index: i, Sub: sub}
		if s.Properties != nil && len(s.Properties.Raw) > 0 {
			if err := json.Unmarshal(s.Properties.Raw, &d.DispatchProperties); err != nil {
				return &DispatchError{Dispatch: d, Why: "cannot be read: " + err.Error()}
			}
		}
		out = append(out, d)
		return nil
	}
	for i := range spec.Workflow.Steps {
		s := &spec.Workflow.Steps[i]
		if err := add(&s.WorkflowStepBase, i, -1); err != nil {
			return nil, err
		}
		for j := range s.SubSteps {
			if err := add(&s.SubSteps[j], i, j); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// CheckDispatches is what is wrong with the dispatch steps of spec, whichever templates there are.
func CheckDispatches(spec *v2alpha1.OperationTemplateSpec) error {
	dispatches, err := Dispatches(spec)
	if err != nil {
		return err
	}
	for _, d := range dispatches {
		wrong := func(format string, args ...interface{}) error {
			return &DispatchError{Dispatch: d, Why: "cannot dispatch: " + fmt.Sprintf(format, args...)}
		}
		switch {
		case Scope(&spec.Attach) == v2alpha1.OperationAttachScopeNone:
			return wrong("a template of scope None has no components to dispatch to")
		case Scope(&spec.Attach) == v2alpha1.OperationAttachScopeCluster:
			return wrong("a cluster has no components of its own to dispatch to")
		case HookOnly(Scope(&spec.Attach)):
			return wrong("a removal or an upgrade is of no component, and has none to dispatch to")
		case d.Template == "":
			return wrong("template must be written in the step, since its author is asked about it")
		case holdsExpression(d.Template):
			return wrong("template must be written out, not come from an expression, since its author is asked about it")
		case d.Selector.ComponentType == "" && len(d.Selector.MatchLabels) == 0:
			return wrong("selector needs a componentType or matchLabels")
		case d.OnMissing != "" && d.OnMissing != OnMissingFail && d.OnMissing != OnMissingSkip:
			return wrong("onMissing is Fail or Skip, not %q", d.OnMissing)
		}
		for _, name := range d.InheritParameters {
			if _, both := d.Parameters[name]; both {
				return wrong("%s is both in parameters and in inheritParameters", name)
			}
			if !declares(spec.Parameters, name) {
				return wrong("inheritParameters: this template declares no parameter %s", name)
			}
		}
	}
	return nil
}

// declares reports whether declared has a parameter called name, optional or not.
func declares(declared *v2alpha1.OperationTemplateParameters, name string) bool {
	if declared == nil {
		return false
	}
	schema, err := parameterSchema(declared)
	if err != nil {
		return false
	}
	fields, err := schema.Fields(cue.Optional(true))
	if err != nil {
		return false
	}
	for fields.Next() {
		if fields.Selector().Unquoted() == name {
			return true
		}
	}
	return false
}

// Reach are the templates that tmpl can dispatch, and those they can in turn. Each is looked for beside the template that
// names it, then in vela-system, so that nobody can put their own in the way of one the platform's templates name. tmpl
// is among them if it can reach itself.
func Reach(ctx context.Context, cli client.Reader, tmpl *v2alpha1.OperationTemplate) ([]*v2alpha1.OperationTemplate, error) {
	var out []*v2alpha1.OperationTemplate
	seen := map[client.ObjectKey]bool{}
	for queue := []*v2alpha1.OperationTemplate{tmpl}; len(queue) > 0; queue = queue[1:] {
		from := queue[0]
		dispatches, err := Dispatches(&from.Spec)
		if err != nil {
			return nil, err
		}
		for _, d := range dispatches {
			child, err := FindTemplate(ctx, cli, from.Namespace, d.Template)
			if kerrors.IsNotFound(err) {
				where := from.Namespace
				if where != oam.SystemDefinitionNamespace {
					where += " or " + oam.SystemDefinitionNamespace
				}
				return nil, &DispatchError{Dispatch: d, Why: fmt.Sprintf("dispatches OperationTemplate %s, and there is none in %s", d.Template, where)}
			}
			if err != nil {
				return nil, fmt.Errorf("step %s: read OperationTemplate %s: %w", d.Step, d.Template, err)
			}
			if scope := Scope(&child.Spec.Attach); scope != v2alpha1.OperationAttachScopeComponent {
				return nil, &DispatchError{Dispatch: d, Why: fmt.Sprintf("dispatches OperationTemplate %s, whose scope is %s: only one of scope Component can be dispatched", d.Template, scope)}
			}
			if child.Spec.Attach.Hook != nil {
				return nil, &DispatchError{Dispatch: d, Why: fmt.Sprintf("dispatches OperationTemplate %s, a hook, which only KubeVela starts", d.Template)}
			}
			if key := client.ObjectKeyFromObject(child); !seen[key] {
				if len(out) == MaxReached {
					return nil, &DispatchError{Dispatch: d, Why: fmt.Sprintf("dispatches one template too many: at most %d can be reached from one", MaxReached)}
				}
				seen[key] = true
				out, queue = append(out, child), append(queue, child)
			}
		}
	}
	return out, nil
}

// Take is tmpl as an Operation starting now records it, and those it can reach.
func Take(ctx context.Context, cli client.Client, tmpl *v2alpha1.OperationTemplate) (*v2alpha1.OperationTemplateSnapshot, []v2alpha1.OperationTemplateSnapshot, error) {
	reached, err := Reach(ctx, cli, tmpl)
	if err != nil {
		return nil, nil, err
	}
	var out []v2alpha1.OperationTemplateSnapshot
	for _, t := range append([]*v2alpha1.OperationTemplate{tmpl}, reached...) {
		pins, err := PinStepDefinitions(ctx, cli, t)
		if err != nil {
			return nil, nil, err
		}
		sources, err := PinSourceDefinitions(ctx, cli, t)
		if err != nil {
			return nil, nil, err
		}
		out = append(out, v2alpha1.OperationTemplateSnapshot{
			Name: t.Name, Namespace: t.Namespace, Generation: t.Generation, Spec: *t.Spec.DeepCopy(), StepDefinitions: pins, SourceDefinitions: sources,
		})
	}
	if len(out) == 1 {
		return &out[0], nil, nil
	}
	return &out[0], out[1:], nil
}

// TakenChild is the template that a step of from names, as from's Operation took it, or nil.
func TakenChild(from *v2alpha1.OperationTemplateSnapshot, taken []v2alpha1.OperationTemplateSnapshot, name string) *v2alpha1.OperationTemplateSnapshot {
	if from == nil {
		return nil
	}
	name = naming.DefinitionNameOf(name)
	for _, ns := range []string{from.Namespace, oam.SystemDefinitionNamespace} {
		if i := slices.IndexFunc(taken, func(s v2alpha1.OperationTemplateSnapshot) bool { return s.Namespace == ns && s.Name == name }); i >= 0 {
			return &taken[i]
		}
	}
	return nil
}

// TakenBy are those of taken that from can reach, for an Operation of from.
func TakenBy(from *v2alpha1.OperationTemplateSnapshot, taken []v2alpha1.OperationTemplateSnapshot) ([]v2alpha1.OperationTemplateSnapshot, error) {
	var out []v2alpha1.OperationTemplateSnapshot
	seen := map[client.ObjectKey]bool{}
	for queue := []*v2alpha1.OperationTemplateSnapshot{from}; len(queue) > 0; queue = queue[1:] {
		dispatches, err := Dispatches(&queue[0].Spec)
		if err != nil {
			return nil, err
		}
		for _, d := range dispatches {
			child := TakenChild(queue[0], taken, d.Template)
			if child == nil {
				return nil, &DispatchError{Dispatch: d, Why: fmt.Sprintf("dispatches OperationTemplate %s, which the Operation above did not take when it started", d.Template)}
			}
			if key := (client.ObjectKey{Namespace: child.Namespace, Name: child.Name}); !seen[key] {
				seen[key] = true
				out, queue = append(out, *child.DeepCopy()), append(queue, child)
			}
		}
	}
	return out, nil
}

// SameType reports whether a component of type got is one of type want, which stands for each of its versions where it
// names none.
func SameType(want, got string) bool {
	name, _, _ := strings.Cut(got, "@")
	return want == got || want == name
}

const (
	maxChildName = 63
	hashLength   = 10
)

var notInAName = regexp.MustCompile(`[^a-z0-9.-]`)

// ChildNames are what the Operation that parent's step starts for component in cluster is called, and what it is called
// instead when that name is taken: "b-c" and "d" come to the same as "b" and "c-d".
func ChildNames(parent, step, component, cluster string) (name, otherwise string) {
	full := strings.Join([]string{parent, step, component, cluster}, "-")
	fit := notInAName.ReplaceAllString(strings.ToLower(full), "-")
	otherwise = shorten(fit, strings.Join([]string{parent, step, component, cluster}, "/"))
	if fit != full || len(full) > maxChildName {
		return otherwise, otherwise
	}
	return full, otherwise
}

// shorten is name with a hash of of, in as many characters as a label value may have.
func shorten(name, of string) string {
	sum := sha256.Sum256([]byte(of))
	return strings.TrimRight(name[:min(len(name), maxChildName-hashLength-1)], "-.") + "-" + hex.EncodeToString(sum[:])[:hashLength]
}

// ParentLabel is the value of v2alpha1.LabelOperationParent on the children of the Operation called name.
func ParentLabel(name string) string {
	if len(validation.IsValidLabelValue(name)) == 0 {
		return name
	}
	return shorten(name, name)
}

// ParentOf is the owner reference that says which Operation dispatched op, or nil.
func ParentOf(op *v2alpha1.Operation) *metav1.OwnerReference {
	for i, ref := range op.OwnerReferences {
		if ref.Kind == v2alpha1.OperationKind && strings.HasPrefix(ref.APIVersion, v2alpha1.Group+"/") {
			return &op.OwnerReferences[i]
		}
	}
	return nil
}

// IsChild reports whether op says in any way that another Operation dispatched it.
func IsChild(op *v2alpha1.Operation) bool {
	return ParentOf(op) != nil || len(ChildMarks(op)) > 0
}

// ChildMarks are the labels and annotations of op that only KubeVela writes, on a child.
func ChildMarks(op *v2alpha1.Operation) map[string]string {
	out := map[string]string{}
	for _, key := range []string{v2alpha1.LabelOperationParent, v2alpha1.LabelOperationDepth} {
		if v, ok := op.Labels[key]; ok {
			out[key] = v
		}
	}
	for _, key := range []string{v2alpha1.AnnotationOperationStep, v2alpha1.AnnotationOperationStepSession} {
		if v, ok := op.Annotations[key]; ok {
			out[key] = v
		}
	}
	return out
}

// NewChild is the Operation that parent's dispatch step d starts for c, in the run of the step called session.
func NewChild(parent *v2alpha1.Operation, d *DispatchProperties, c v2alpha1.OperationChild, session string) (*v2alpha1.Operation, error) {
	params := map[string]interface{}{}
	if len(d.InheritParameters) > 0 && parent.Status.Resolved != nil && parent.Status.Resolved.Parameters != nil {
		has := map[string]interface{}{}
		if err := json.Unmarshal(parent.Status.Resolved.Parameters.Raw, &has); err != nil {
			return nil, fmt.Errorf("read status.resolved.parameters: %w", err)
		}
		for _, name := range d.InheritParameters {
			if v, ok := has[name]; ok {
				params[name] = v
			}
		}
	}
	for name, v := range d.Parameters {
		params[name] = v
	}
	child := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{
		Namespace: parent.Namespace, Name: c.Name,
		Labels:      map[string]string{v2alpha1.LabelOperationParent: ParentLabel(parent.Name)},
		Annotations: map[string]string{v2alpha1.AnnotationOperationStep: c.Step, v2alpha1.AnnotationOperationStepSession: session},
		OwnerReferences: []metav1.OwnerReference{{APIVersion: v2alpha1.SchemeGroupVersion.String(), Kind: v2alpha1.OperationKind,
			Name: parent.Name, UID: parent.UID, Controller: ptr.To(true), BlockOwnerDeletion: ptr.To(true)}},
	}}
	child.Spec = v2alpha1.OperationSpec{
		Template: d.Template,
		Target:   &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: parent.Spec.Target.ApplicationName(), Name: c.Component},
		Invoker:  parent.CurrentInvoker().DeepCopy(), Clusters: []string{c.Cluster}, Retention: parent.Spec.Retention.DeepCopy(),
	}
	if d.Retention != nil {
		child.Spec.Retention = d.Retention.DeepCopy()
	}
	if len(params) > 0 {
		raw, err := json.Marshal(params)
		if err != nil {
			return nil, fmt.Errorf("write the parameters: %w", err)
		}
		child.Spec.Parameters = &runtime.RawExtension{Raw: raw}
	}
	return child, nil
}

// Depth is how many Operations are above op.
func Depth(op *v2alpha1.Operation) int {
	n, _ := strconv.Atoi(op.Labels[v2alpha1.LabelOperationDepth])
	return max(n, 0)
}
