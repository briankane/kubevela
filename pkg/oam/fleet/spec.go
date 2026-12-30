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

package fleet

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/Masterminds/semver/v3"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velatypes "github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// Why a change to a plane or a blueprint is refused before the hub is asked for it.
var (
	// ErrSpecChanged is that it is not as it was when the change was thought of.
	ErrSpecChanged = errors.New("somebody else changed it since it was read")
	// ErrPublishVersion is a version to publish that is not a semantic one.
	ErrPublishVersion = errors.New("a version is three numbers, such as 1.4.0")
	// ErrVersionPublished is a version to publish that is there already.
	ErrVersionPublished = errors.New("this version is already published, and a published version can't be changed")
	// ErrNeverPublished is changes to discard with no version to go back to.
	ErrNeverPublished = errors.New("there is no published version to go back to")
)

// InvalidSpecError is a plane or a blueprint that is not written as one.
type InvalidSpecError struct{ err error }

// Error implements error.
func (e *InvalidSpecError) Error() string { return e.err.Error() }

// Unwrap gives what was wrong.
func (e *InvalidSpecError) Unwrap() error { return e.err }

// written is a ClusterPlane or a ClusterBlueprint with its versions, or a ClusterPool or a SharedInfrastructure, which have none.
type written interface {
	object() client.Object
	kind() Kind
	// annotation is what asks for a version, and empty for what has none.
	annotation() string
	// spec is the Spec of the object, not a pointer to it.
	spec() any
	set(spec any) error
	status() *v1alpha1.PublishedStatus
	versions(ctx context.Context, cli client.Reader) (*versionsOf, error)
}

// versionsOf is the versions there are of a plane or a blueprint, with what the newest was written as.
type versionsOf struct {
	// spec is nil where nothing is published.
	spec   any
	newest string
	hash   string
	// has gives what each version was written as.
	has map[string]func() any
}

type writtenPlane struct{ *v1beta1.ClusterPlane }

func (w writtenPlane) object() client.Object             { return w.ClusterPlane }
func (w writtenPlane) kind() Kind                        { return KindPlane }
func (w writtenPlane) annotation() string                { return v1alpha1.AnnotationPlaneVersion }
func (w writtenPlane) spec() any                         { return w.Spec }
func (w writtenPlane) status() *v1alpha1.PublishedStatus { return &w.Status }
func (w writtenPlane) set(spec any) error {
	to, ok := spec.(v1beta1.ClusterPlaneSpec)
	if !ok {
		return &InvalidSpecError{errors.New("it is not the spec of a plane")}
	}
	w.Spec = to
	return nil
}

func (w writtenPlane) versions(ctx context.Context, cli client.Reader) (*versionsOf, error) {
	var all v1beta1.ClusterPlaneRevisionList
	if err := cli.List(ctx, &all, client.InNamespace(w.Namespace)); err != nil {
		return nil, err
	}
	out := &versionsOf{has: map[string]func() any{}}
	for i := range all.Items {
		r := &all.Items[i]
		if !IsPlaneRevisionOf(r, w.Name) {
			continue
		}
		out.has[r.Spec.Version] = func() any { return PlaneAsWritten(r) }
		if out.spec == nil || CompareVersions(r.Spec.Version, out.newest) > 0 {
			out.spec, out.newest, out.hash = PlaneAsWritten(r), r.Spec.Version, r.Spec.Hash
		}
	}
	return out, nil
}

type writtenBlueprint struct{ *v1beta1.ClusterBlueprint }

func (w writtenBlueprint) object() client.Object             { return w.ClusterBlueprint }
func (w writtenBlueprint) kind() Kind                        { return KindBlueprint }
func (w writtenBlueprint) annotation() string                { return v1alpha1.AnnotationBlueprintVersion }
func (w writtenBlueprint) spec() any                         { return w.Spec }
func (w writtenBlueprint) status() *v1alpha1.PublishedStatus { return &w.Status }
func (w writtenBlueprint) set(spec any) error {
	to, ok := spec.(v1beta1.ClusterBlueprintSpec)
	if !ok {
		return &InvalidSpecError{errors.New("it is not the spec of a blueprint")}
	}
	w.Spec = to
	return nil
}

func (w writtenBlueprint) versions(ctx context.Context, cli client.Reader) (*versionsOf, error) {
	var all v1beta1.ClusterBlueprintRevisionList
	if err := cli.List(ctx, &all, client.InNamespace(w.Namespace)); err != nil {
		return nil, err
	}
	out := &versionsOf{has: map[string]func() any{}}
	for i := range all.Items {
		r := &all.Items[i]
		if !IsRevisionOf(r, w.Name) {
			continue
		}
		out.has[r.Spec.Version] = func() any { return BlueprintAsWritten(r, w.Spec) }
		if out.spec == nil || CompareVersions(r.Spec.Version, out.newest) > 0 {
			out.spec, out.newest, out.hash = BlueprintAsWritten(r, w.Spec), r.Spec.Version, r.Spec.Hash
		}
	}
	return out, nil
}

// Versioned is whether what is written of a kind waits to be published. A pool and shared infrastructure do not: KubeVela sets
// them up as they are written.
func Versioned(of Kind) bool { return of == KindPlane || of == KindBlueprint }

type writtenPool struct{ *v1beta1.ClusterPool }

func (w writtenPool) object() client.Object             { return w.ClusterPool }
func (w writtenPool) kind() Kind                        { return KindPool }
func (w writtenPool) annotation() string                { return "" }
func (w writtenPool) spec() any                         { return w.Spec }
func (w writtenPool) status() *v1alpha1.PublishedStatus { return &v1alpha1.PublishedStatus{} }
func (w writtenPool) set(spec any) error {
	to, ok := spec.(v1beta1.ClusterPoolSpec)
	if !ok {
		return &InvalidSpecError{errors.New("it is not the spec of a pool")}
	}
	w.Spec = to
	return nil
}
func (w writtenPool) versions(context.Context, client.Reader) (*versionsOf, error) {
	return &versionsOf{}, nil
}

type writtenShared struct{ *v1beta1.SharedInfrastructure }

func (w writtenShared) object() client.Object             { return w.SharedInfrastructure }
func (w writtenShared) kind() Kind                        { return KindShared }
func (w writtenShared) annotation() string                { return "" }
func (w writtenShared) spec() any                         { return w.Spec }
func (w writtenShared) status() *v1alpha1.PublishedStatus { return &v1alpha1.PublishedStatus{} }
func (w writtenShared) set(spec any) error {
	to, ok := spec.(v1beta1.SharedInfrastructureSpec)
	if !ok {
		return &InvalidSpecError{errors.New("it is not the spec of shared infrastructure")}
	}
	w.Spec = to
	return nil
}
func (w writtenShared) versions(context.Context, client.Reader) (*versionsOf, error) {
	return &versionsOf{}, nil
}

// blank is something of a kind with nothing written.
func blank(of Kind, namespace, name string) (written, error) {
	at := metav1.ObjectMeta{Namespace: namespace, Name: name}
	switch of {
	case KindPlane:
		return writtenPlane{&v1beta1.ClusterPlane{ObjectMeta: at}}, nil
	case KindBlueprint:
		return writtenBlueprint{&v1beta1.ClusterBlueprint{ObjectMeta: at}}, nil
	case KindPool:
		return writtenPool{&v1beta1.ClusterPool{ObjectMeta: at}}, nil
	case KindShared:
		return writtenShared{&v1beta1.SharedInfrastructure{ObjectMeta: at}}, nil
	default:
		return nil, &InvalidSpecError{errors.New("only a plane, a blueprint, a pool or shared infrastructure is written this way")}
	}
}

func readWritten(ctx context.Context, cli client.Reader, of Kind, namespace, name string) (written, error) {
	w, err := blank(of, namespace, name)
	if err != nil {
		return nil, err
	}
	if err := get(ctx, cli, of, namespace, name, w.object()); err != nil {
		return nil, err
	}
	return w, nil
}

// DecodeSpec reads the JSON of a spec, as a v1beta1.ClusterPlaneSpec, ClusterBlueprintSpec, ClusterPoolSpec or
// SharedInfrastructureSpec.
// It refuses a field that is not there, which would be dropped without a word.
func DecodeSpec(of Kind, raw []byte) (any, error) {
	w, err := blank(of, "", "")
	if err != nil {
		return nil, err
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	switch w := w.(type) {
	case writtenPlane:
		err = d.Decode(&w.Spec)
	case writtenBlueprint:
		err = d.Decode(&w.Spec)
	case writtenPool:
		err = d.Decode(&w.Spec)
	case writtenShared:
		err = d.Decode(&w.Spec)
	}
	if err != nil {
		return nil, &InvalidSpecError{err}
	}
	return w.spec(), nil
}

// Changeable is nil where the hub lets the caller change o. It is tried, and nothing is changed.
func Changeable(ctx context.Context, cli client.Client, o client.Object) error {
	return cli.Patch(ctx, o.DeepCopyObject().(client.Object), client.RawPatch(types.MergePatchType, []byte("{}")), client.DryRunAll)
}

// Spec is a plane, a blueprint, a pool or shared infrastructure with every value, for whoever may change it.
type Spec struct {
	// Spec is what DecodeSpec gives for its kind.
	Spec any
	// Published is the newest version as it was written, and Newest which it is, where there is one.
	Published any
	Newest    string
	// Changes are since Published, with the values.
	Changes []SpecChange
	// Definitions are what a plane uses, at the version that publishing it now would keep.
	Definitions []UsedDefinition
	// Labels are the object's own.
	Labels map[string]string
	// State tells what is written from what it was or will be, and a change to it names it.
	State string
}

// GetSpec reads a plane or a blueprint for whoever may change it, and fails for anybody else.
func GetSpec(ctx context.Context, cli client.Client, of Kind, namespace, name string) (*Spec, error) {
	w, err := readWritten(ctx, cli, of, namespace, name)
	if err != nil {
		return nil, err
	}
	if err := Changeable(ctx, cli, w.object()); err != nil {
		return nil, err
	}
	has, err := w.versions(ctx, cli)
	if err != nil {
		return nil, err
	}
	out := &Spec{Spec: w.spec(), Published: has.spec, Newest: has.newest, Labels: w.object().GetLabels(), State: stateOf(w)}
	if has.spec != nil {
		out.Changes = SpecChanges(has.spec, w.spec(), true)
	}
	if p, ok := w.(writtenPlane); ok {
		out.Definitions = usedBy(ctx, cli, p.ClusterPlane)
	}
	return out, nil
}

// SpecDiff is what differs from one version of a plane or a blueprint to another.
type SpecDiff struct {
	// From and To are the versions. To is empty for what is written now.
	From, To string
	Changes  []SpecChange
}

// DiffSpec compares two versions of a plane or a blueprint. Without from that is the newest, and without to what is written now.
// values has it say what each is set to, for whoever may change it.
func DiffSpec(ctx context.Context, cli client.Client, of Kind, namespace, name, from, to string, values bool) (*SpecDiff, error) {
	w, err := readWritten(ctx, cli, of, namespace, name)
	if err != nil {
		return nil, err
	}
	if values {
		if err := Changeable(ctx, cli, w.object()); err != nil {
			return nil, err
		}
	}
	has, err := w.versions(ctx, cli)
	if err != nil {
		return nil, err
	}
	if from == "" {
		from = has.newest
	}
	at := func(version string) (any, error) {
		if spec := has.has[strings.TrimPrefix(version, "v")]; spec != nil {
			return spec(), nil
		}
		all := slices.Collect(maps.Keys(has.has))
		slices.SortFunc(all, func(a, b string) int { return CompareVersions(b, a) })
		return nil, &NoVersionError{Kind: of, Name: name, Version: version, Has: all}
	}
	was, err := at(from)
	if err != nil {
		return nil, err
	}
	is := w.spec()
	if to != "" {
		if is, err = at(to); err != nil {
			return nil, err
		}
	}
	return &SpecDiff{From: strings.TrimPrefix(from, "v"), To: strings.TrimPrefix(to, "v"), Changes: SpecChanges(was, is, values)}, nil
}

// CreateSpec makes a plane or a blueprint with no version. No cluster has it.
func CreateSpec(ctx context.Context, cli client.Client, of Kind, at metav1.ObjectMeta, spec any, opts ...client.CreateOption) error {
	w, err := blank(of, at.Namespace, at.Name)
	if err != nil {
		return err
	}
	if err := w.set(spec); err != nil {
		return err
	}
	w.object().SetLabels(at.Labels)
	asks := maps.Clone(at.Annotations)
	delete(asks, w.annotation())
	w.object().SetAnnotations(asks)
	return cli.Create(ctx, w.object(), opts...)
}

// EditSpec changes what the next version is to be, where it is still as state says, and gives its state after. The versions that
// are published stay as they are. change is given a copy of what is written, and may be called again.
func EditSpec(ctx context.Context, cli client.Client, of Kind, namespace, name, state string, change func(is any) (any, error), opts ...client.UpdateOption) (string, error) {
	return changeSpec(ctx, cli, of, namespace, name, state, func(w written, has *versionsOf) (string, error) {
		if err := setTo(w, change); err != nil {
			return "", err
		}
		return has.ifWritten(w), nil
	}, opts...)
}

// SetSpec writes the next version as to, where what is written is still as state says, and gives it as the hub keeps it: with the
// defaults of what to leaves out. A pool or shared infrastructure is changed at once.
func SetSpec(ctx context.Context, cli client.Client, of Kind, namespace, name, state string, to any, opts ...client.UpdateOption) (any, error) {
	kept, _, err := SetSpecAndLabels(ctx, cli, of, namespace, name, state, to, nil, opts...)
	return kept, err
}

// SetSpecAndLabels is SetSpec, which also puts labels in the place of those there are unless it is nil, and gives the state after.
func SetSpecAndLabels(ctx context.Context, cli client.Client, of Kind, namespace, name, state string, to any, labels *map[string]string, opts ...client.UpdateOption) (any, string, error) {
	var kept written
	after, err := changeSpec(ctx, cli, of, namespace, name, state, func(w written, has *versionsOf) (string, error) {
		kept = w
		if err := w.set(to); err != nil {
			return "", err
		}
		if labels != nil {
			w.object().SetLabels(*labels)
		}
		return has.ifWritten(w), nil
	}, opts...)
	if err != nil {
		return nil, "", err
	}
	return kept.spec(), after, nil
}

func setTo(w written, change func(is any) (any, error)) error {
	is := w.spec()
	switch spec := is.(type) {
	case v1beta1.ClusterPlaneSpec:
		is = *spec.DeepCopy()
	case v1beta1.ClusterBlueprintSpec:
		is = *spec.DeepCopy()
	case v1beta1.ClusterPoolSpec:
		is = *spec.DeepCopy()
	case v1beta1.SharedInfrastructureSpec:
		is = *spec.DeepCopy()
	}
	to, err := change(is)
	if err != nil {
		return err
	}
	return w.set(to)
}

// DiscardSpec puts back what the newest version was written as, where what is written is still as state says.
func DiscardSpec(ctx context.Context, cli client.Client, of Kind, namespace, name, state string, opts ...client.UpdateOption) (string, error) {
	return changeSpec(ctx, cli, of, namespace, name, state, func(w written, has *versionsOf) (string, error) {
		if has.spec == nil {
			return "", ErrNeverPublished
		}
		if err := w.set(has.spec); err != nil {
			return "", err
		}
		return has.ifWritten(w), nil
	}, opts...)
}

// PublishSpec asks KubeVela for version of what is written, where that is still as state says. KubeVela may not have made it yet:
// Publishing tells.
func PublishSpec(ctx context.Context, cli client.Client, of Kind, namespace, name, version, state string, opts ...client.UpdateOption) (string, error) {
	if !Versioned(of) {
		return "", &InvalidSpecError{errors.New("only a plane or a blueprint is published")}
	}
	version, err := PublishVersion(version)
	if err != nil {
		return "", err
	}
	return changeSpec(ctx, cli, of, namespace, name, state, func(_ written, has *versionsOf) (string, error) {
		if has.has[version] != nil {
			return "", ErrVersionPublished
		}
		return version, nil
	}, opts...)
}

// PublishVersion is version as it is published, without a v, where it can be.
func PublishVersion(version string) (string, error) {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	if _, err := semver.StrictNewVersion(version); err != nil {
		return "", ErrPublishVersion
	}
	return version, nil
}

// NextVersion is the minor version after newest, or 1.0.0 where there is none.
func NextVersion(newest string) string {
	v, err := semver.NewVersion(newest)
	if err != nil {
		return "1.0.0"
	}
	return strconv.FormatUint(v.Major(), 10) + "." + strconv.FormatUint(v.Minor()+1, 10) + ".0"
}

// AsPublished is whether what is written is what the newest version was written as.
func (s *Spec) AsPublished() bool {
	return s.Published != nil && tenancy.SpecHash(s.Spec) == tenancy.SpecHash(s.Published)
}

// ifWritten is the newest version where w is what it was written as, which leaves nothing to publish.
func (v *versionsOf) ifWritten(w written) string {
	if v.spec != nil && tenancy.SpecHash(w.spec()) == v.hash {
		return v.newest
	}
	return ""
}

// stateOf tells one state of what people write from another. The resourceVersion does not: KubeVela's writes to the status move
// it.
func stateOf(w written) string {
	if w.annotation() == "" {
		return tenancy.SpecHash([]any{w.object().GetUID(), w.object().GetLabels(), w.spec()})
	}
	return tenancy.SpecHash([]any{w.object().GetUID(), w.object().GetAnnotations()[w.annotation()], w.spec()})
}

// changeSpec changes what is written, where it is still as state says. change says which version it asks to publish, if any.
func changeSpec(ctx context.Context, cli client.Client, of Kind, namespace, name, state string, change func(w written, has *versionsOf) (string, error), opts ...client.UpdateOption) (string, error) {
	var w written
	// The API server refuses the write where anything has moved since the read, the status included.
	err := retry.RetryOnConflict(retry.DefaultBackoff, func() (err error) {
		if w, err = readWritten(ctx, cli, of, namespace, name); err != nil {
			return err
		}
		if stateOf(w) != state {
			return ErrSpecChanged
		}
		has, err := w.versions(ctx, cli)
		if err != nil {
			return err
		}
		publish, err := change(w, has)
		if err != nil {
			return err
		}
		asks := maps.Clone(w.object().GetAnnotations())
		delete(asks, w.annotation())
		if publish != "" {
			if asks == nil {
				asks = map[string]string{}
			}
			asks[w.annotation()] = publish
		}
		w.object().SetAnnotations(asks)
		return cli.Update(ctx, w.object(), opts...)
	})
	if apierrors.IsConflict(err) {
		return "", ErrSpecChanged
	}
	if err != nil {
		return "", err
	}
	return stateOf(w), nil
}

// Publication is where a plane or a blueprint stands between what is written and its newest version.
type Publication struct {
	// Changed is that what is written differs from the newest version, or that there is no version.
	Changed bool `json:"changed,omitempty"`
	// Changes are since the newest version. What a value was and is now is left out where it can be a password.
	Changes []SpecChange `json:"changes,omitempty"`
	// Publishing is a version that was asked for and is not there yet, and Problem why KubeVela does not publish it.
	Publishing string `json:"publishing,omitempty"`
	Problem    string `json:"problem,omitempty"`
}

// PlanePublication is where p stands.
func (f *Fleet) PlanePublication(p *v1beta1.ClusterPlane) Publication {
	own := map[string]bool{}
	versions := f.PlaneVersionsOf(p.Namespace, p.Name)
	for _, r := range versions {
		own[r.Name] = true
	}
	if len(versions) == 0 {
		return publication(writtenPlane{p}, nil, own)
	}
	return publication(writtenPlane{p}, PlaneAsWritten(versions[0]), own)
}

// BlueprintPublication is where b stands.
func (f *Fleet) BlueprintPublication(b *v1beta1.ClusterBlueprint) Publication {
	own := map[string]bool{}
	versions := f.VersionsOf(b.Namespace, b.Name)
	for _, r := range versions {
		own[r.Name] = true
	}
	if len(versions) == 0 {
		return publication(writtenBlueprint{b}, nil, own)
	}
	return publication(writtenBlueprint{b}, BlueprintAsWritten(versions[0], b.Spec), own)
}

func publication(w written, newest any, own map[string]bool) Publication {
	out := Publication{Changed: newest == nil}
	if newest != nil {
		out.Changes = SpecChanges(newest, w.spec(), false)
		out.Changed = len(out.Changes) > 0
	}
	asked := w.object().GetAnnotations()[w.annotation()]
	if asked == "" || own[tenancy.RevisionName(w.object().GetName(), asked)] {
		return out
	}
	out.Publishing = strings.TrimPrefix(asked, "v")
	// A draft is what it was before the version was asked for.
	if c := meta.FindStatusCondition(w.status().Conditions, "Published"); c != nil && c.Status == metav1.ConditionFalse && c.Reason != "Draft" && c.Reason != "VersionChanged" {
		out.Problem = c.Message
	}
	return out
}

// Publishing is whether version of a plane or a blueprint is there and, where it is not, why KubeVela does not publish it, if it
// has said.
func Publishing(ctx context.Context, cli client.Reader, of Kind, namespace, name, version string) (there bool, problem string, err error) {
	w, err := readWritten(ctx, cli, of, namespace, name)
	if err != nil {
		return false, "", err
	}
	has, err := w.versions(ctx, cli)
	if err != nil {
		return false, "", err
	}
	version = strings.TrimPrefix(version, "v")
	if has.has[version] != nil {
		return true, "", nil
	}
	// KubeVela has yet to look at the edit that is to be published.
	if c := meta.FindStatusCondition(w.status().Conditions, "Published"); c != nil && c.ObservedGeneration != 0 && c.ObservedGeneration < w.object().GetGeneration() {
		return false, "", nil
	}
	return false, publication(w, nil, map[string]bool{}).Problem, nil
}

// UsedDefinition is a definition that a plane uses.
type UsedDefinition struct {
	Name string `json:"name"`
	// Kind is component, trait, source, policy or workflowstep.
	Kind   string   `json:"kind"`
	UsedBy []string `json:"usedBy"`
	// Version is the version or the API line that is kept. Latest is that there is neither.
	Version string `json:"version,omitempty"`
	Latest  bool   `json:"latest,omitempty"`
}

const (
	usesComponent = "component"
	usesTrait     = "trait"
	usesSource    = "source"
	usesPolicy    = "policy"
	usesStep      = "workflowstep"
)

// usedBy is what p uses, at what publishing it now would keep. Policies and workflow steps are kept at a version only where p
// names it.
func usedBy(ctx context.Context, cli client.Reader, p *v1beta1.ClusterPlane) []UsedDefinition {
	var out []UsedDefinition
	use := func(kind, typ, by string) {
		i := slices.IndexFunc(out, func(d UsedDefinition) bool { return d.Kind == kind && d.Name == typ })
		if i < 0 {
			i = len(out)
			out = append(out, UsedDefinition{Kind: kind, Name: typ})
		}
		if !slices.Contains(out[i].UsedBy, by) {
			out[i].UsedBy = append(out[i].UsedBy, by)
		}
	}
	for _, c := range p.Spec.Components {
		use(usesComponent, c.Type, c.Name)
	}
	for _, c := range p.Spec.Components {
		for _, t := range c.Traits {
			use(usesTrait, t.Type, c.Name)
		}
	}
	for _, x := range p.Spec.Sources {
		use(usesSource, x.Type, x.Name)
	}
	for _, x := range p.Spec.Policies {
		use(usesPolicy, x.Type, x.Name)
	}
	if p.Spec.Workflow != nil {
		for _, step := range p.Spec.Workflow.Steps {
			use(usesStep, step.Type, step.Name)
			for _, sub := range step.SubSteps {
				use(usesStep, sub.Type, sub.Name)
			}
		}
	}
	for i := range out {
		d := &out[i]
		name, version, pinned := strings.Cut(d.Name, "@")
		parts := strings.Split(name, "/")
		switch {
		case pinned:
			d.Name, d.Version = name, version
		case len(parts) > 1:
			d.Version = parts[len(parts)-2]
		case d.Kind == usesPolicy || d.Kind == usesStep:
			d.Latest = true
		default:
			at, err := definitionVersion(ctx, cli, d.Kind, p.Namespace, name)
			d.Version, d.Latest = at, err == nil && at == ""
		}
	}
	return out
}

// definitionVersion is the version that a component, trait or source definition sets, looked up in namespace and then in
// vela-system.
func definitionVersion(ctx context.Context, cli client.Reader, kind, namespace, name string) (string, error) {
	var err error
	for _, home := range []string{namespace, velatypes.DefaultKubeVelaNS} {
		at, version := types.NamespacedName{Namespace: home, Name: name}, ""
		switch kind {
		case usesComponent:
			def := &v1beta1.ComponentDefinition{}
			err = cli.Get(ctx, at, def)
			version = def.Spec.Version
		case usesTrait:
			def := &v1beta1.TraitDefinition{}
			err = cli.Get(ctx, at, def)
			version = def.Spec.Version
		default:
			def := &v1beta1.SourceDefinition{}
			err = cli.Get(ctx, at, def)
			version = def.Spec.Version
		}
		if err == nil && version != "" {
			return "v" + strings.TrimPrefix(version, "v"), nil
		}
		if err == nil || !apierrors.IsNotFound(err) {
			return "", err
		}
	}
	return "", err
}
