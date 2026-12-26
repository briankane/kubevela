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

package clusterplane

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
	jsonpatch "github.com/evanphx/json-patch/v5"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// contextRead starts the path of what a plane reads that is not a parameter of its.
const contextRead = "context."

// InPlaceProblem says what is wrong with the inPlace of a plane as written.
func InPlaceProblem(spec v1beta1.ClusterPlaneSpec) error {
	in := spec.InPlace
	if in == nil {
		return nil
	}
	if spec.StageOf() != v1beta1.ClusterPlaneProvision {
		return errors.New("inPlace is only for a plane with stage: provision: changes to any other are always made on the cluster")
	}
	if in.From != "" {
		if _, err := semver.NewConstraint(in.From); err != nil {
			return fmt.Errorf("inPlace.from: %q is not a range of versions, such as ^1.2", in.From)
		}
	}
	if len(in.Parameters) == 0 {
		return nil
	}
	has, err := tenancy.ParameterNames(spec.Parameter)
	if err != nil {
		return err
	}
	for _, name := range in.Parameters {
		if !slices.Contains(has, name) {
			return fmt.Errorf("inPlace.parameters: the plane has no parameter %s", name)
		}
	}
	return nil
}

// Made reports whether sc, which makes itself, is there: from then on a change could cost what is on it.
func Made(sc *v1beta1.SpokeCluster) bool {
	return sc.Spec.Mode == v1beta1.SpokeClusterModeProvision &&
		(sc.Status.Connection == v1beta1.ConnectionStateConnected || sc.Status.ClusterInfo != nil ||
			slices.ContainsFunc(sc.Status.Planes, func(p v1beta1.SpokeClusterPlane) bool {
				return p.Stage != v1beta1.ClusterPlaneProvision && p.Run != nil
			}))
}

// Given is all that a plane is told of the cluster it makes: its parameters by name, and the rest of what it reads by path.
// reads is what it reads as context.
func Given(spec v1beta1.ClusterPlaneSpec, properties *runtime.RawExtension, reads map[string]any) (map[string]any, error) {
	var values []byte
	if properties != nil {
		values = properties.Raw
	}
	params, err := tenancy.PlaneParameter(spec.Parameter, values)
	if err != nil {
		return nil, err
	}
	paths, err := tenancy.Expressions([]any{spec.Components, spec.Sources, spec.Policies, spec.Workflow})
	if err != nil {
		return nil, err
	}
	out := maps.Clone(params)
	for _, path := range paths {
		if !strings.HasPrefix(path, contextRead) || path == "context.cluster.name" {
			continue
		}
		if v, ok := at(reads, strings.Split(path, ".")[1:]); ok {
			out[path] = v
		}
	}
	// As it is once it has been stored.
	raw, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	out = map[string]any{}
	return out, json.Unmarshal(raw, &out)
}

func at(in map[string]any, path []string) (any, bool) {
	v, ok := in[path[0]]
	if !ok || len(path) == 1 {
		return v, ok && v != nil
	}
	next, _ := v.(map[string]any)
	return at(next, path[1:])
}

// PlaneOf is the ClusterPlane that rev is a revision of.
func PlaneOf(rev *v1beta1.ClusterPlaneRevision) string {
	return strings.TrimSuffix(rev.Name, "-v"+strings.TrimPrefix(rev.Spec.Version, "v"))
}

// Unfit says why a cluster that was made with the plane was can't be brought to rev, which is told properties and reads, or "".
// from is the revision it was made with, or nil where that is gone.
func Unfit(was v1beta1.SpokeClusterPlane, from, rev *v1beta1.ClusterPlaneRevision, properties *runtime.RawExtension, reads map[string]any) (string, error) {
	in := v1beta1.ClusterPlaneInPlace{}
	if rev.Spec.Plane.InPlace != nil {
		in = *rev.Spec.Plane.InPlace
	}
	if was.Revision != "" && was.Revision != rev.Name {
		plane := PlaneOf(rev)
		had := clusterrequires.VersionOf(plane, was.Revision)
		if had == "" {
			return fmt.Sprintf("plane %s: it was made with %s, not with %s", was.Name, was.Revision, rev.Name), nil
		}
		if in.From == "" || !clusterrequires.InRange(plane, was.Revision, in.From) {
			return fmt.Sprintf("plane %s: an existing cluster can't be moved from %s to %s", was.Name, had, rev.Spec.Version), nil
		}
	}
	if was.Given == nil || len(was.Given.Raw) == 0 {
		return "", nil
	}
	given := map[string]any{}
	if err := json.Unmarshal(was.Given.Raw, &given); err != nil {
		return "", err
	}
	// What the version brings with it, such as another default, is for inPlace.from to allow.
	var now map[string]any
	err := errors.New("no longer there")
	if from != nil {
		now, err = Given(from.Spec.Plane, properties, reads)
	}
	other := err != nil
	if other {
		if now, err = Given(rev.Spec.Plane, properties, reads); err != nil {
			return "", err
		}
	}
	var changed []string
	for _, name := range slices.Sorted(maps.Keys(union(given, now))) {
		a, had := given[name]
		b, has := now[name]
		path := strings.HasPrefix(name, contextRead)
		if reflect.DeepEqual(a, b) || (!path && slices.Contains(in.Parameters, name)) || ((other || path) && (!had || !has)) {
			continue
		}
		if path {
			name = "$(" + name + ")"
		}
		changed = append(changed, name)
	}
	if len(changed) == 0 {
		return "", nil
	}
	return fmt.Sprintf("plane %s: %s can't be changed on an existing cluster", was.Name, strings.Join(changed, ", ")), nil
}

func union(a, b map[string]any) map[string]any {
	out := maps.Clone(a)
	maps.Copy(out, b)
	return out
}

// Reads is what the planes of sc read as context.
func Reads(sc *v1beta1.SpokeCluster, planes, requires map[string]any) map[string]any {
	return map[string]any{"cluster": map[string]any{"name": sc.Name, "labels": values(sc.Labels)}, "planes": planes, "requires": requires}
}

func values(in map[string]string) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// NeedsNew says why it takes a new cluster to have what sc asks for at revision of its blueprint, or "" where sc can be brought
// to it. shared and requires are what it would read of others. It fails where revision, or a plane of it, is not published.
func NeedsNew(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster, revision string, shared []v1beta1.SharedInfrastructureUse, requires map[string]any) (string, error) {
	if !Made(sc) {
		return "", nil
	}
	rev := &v1beta1.ClusterBlueprintRevision{}
	if err := cli.Get(ctx, client.ObjectKey{Namespace: sc.Namespace, Name: revision}, rev); err != nil {
		return "", err
	}
	planes, err := Valued(sc, rev.Spec.Blueprint.Planes, shared)
	if err != nil {
		return "", err
	}
	outputs := map[string]any{}
	had := map[string]v1beta1.SpokeClusterPlane{}
	for _, p := range sc.Status.Planes {
		if p.Stage == v1beta1.ClusterPlaneProvision {
			had[p.Name], outputs[p.Name] = p, values(p.Outputs)
		}
	}
	var whys []string
	for _, p := range planes {
		plane := &v1beta1.ClusterPlaneRevision{}
		if err := cli.Get(ctx, client.ObjectKey{Namespace: sc.Namespace, Name: p.Ref.Revision}, plane); err != nil {
			return "", err
		}
		if plane.Spec.Plane.StageOf() != v1beta1.ClusterPlaneProvision {
			continue
		}
		was, ok := had[p.Name]
		delete(had, p.Name)
		if !ok {
			whys = append(whys, fmt.Sprintf("plane %s: an existing cluster can't be given another Provision plane", p.Name))
			continue
		}
		from := plane
		if was.Revision != plane.Name {
			from = &v1beta1.ClusterPlaneRevision{}
			if err := cli.Get(ctx, client.ObjectKey{Namespace: sc.Namespace, Name: was.Revision}, from); apierrors.IsNotFound(err) || was.Revision == "" {
				from = nil
			} else if err != nil {
				return "", err
			}
		}
		why, err := Unfit(was, from, plane, p.Properties, Reads(sc, outputs, requires))
		if err != nil {
			return "", fmt.Errorf("plane %s: %w", p.Name, err)
		}
		if why != "" {
			whys = append(whys, why)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(had)) {
		whys = append(whys, fmt.Sprintf("plane %s: a Provision plane can't be taken from an existing cluster", name))
	}
	return strings.Join(whys, "; "), nil
}

// AdmitInPlace refuses a change to was, a cluster in no pool, that takes a new cluster. A pool replaces its own instead.
func AdmitInPlace(ctx context.Context, cli client.Reader, was, sc *v1beta1.SpokeCluster) error {
	if sc.Spec.BlueprintRef == nil || sc.Labels[v1beta1.LabelClusterPool] != "" || !Made(was) {
		return nil
	}
	// The status is not the writer's to change.
	sc = sc.DeepCopy()
	sc.Status = *was.Status.DeepCopy()
	revision := sc.Assigned()
	var err error
	if revision == "" {
		if revision, err = newest(ctx, cli, sc.Namespace, sc.Spec.BlueprintRef.Name); err != nil || revision == "" {
			return err
		}
	}
	fleet, err := clusterrequires.Load(ctx, cli, sc.Namespace)
	if err != nil {
		return err
	}
	why, err := NeedsNew(ctx, cli, sc, revision, fleet.Uses(sc.Spec.Shared, sc.Status.Shared), clusterrequires.Values(sc.Status.Requirements))
	switch {
	case apierrors.IsNotFound(err):
		return nil
	case err != nil:
		return err
	case why != "":
		return fmt.Errorf("this change needs a new cluster: %s", why)
	}
	return nil
}

// Valued is planes with the properties of sc over the blueprint's, and what those read worked out.
func Valued(sc *v1beta1.SpokeCluster, planes []v1beta1.ClusterBlueprintPlane, shared []v1beta1.SharedInfrastructureUse) ([]v1beta1.ClusterBlueprintPlane, error) {
	planes, err := WithProperties(planes, sc.Spec.Properties)
	if err != nil {
		return nil, err
	}
	vars := map[string]any{"context": map[string]any{
		"cluster": map[string]any{"name": sc.Name, "labels": values(sc.Labels)}, "shared": clusterrequires.SharedValues(shared)}}
	out := slices.Clone(planes)
	for i := range out {
		if out[i].Properties == nil {
			continue
		}
		if out[i].Properties, err = tenancy.ResolvePlane(out[i].Properties, vars); err != nil {
			return nil, fmt.Errorf("properties of plane %s: %w", out[i].Name, err)
		}
	}
	return out, nil
}

// WithProperties is planes with properties, which are by the name of the plane, over the blueprint's own.
func WithProperties(planes []v1beta1.ClusterBlueprintPlane, properties *runtime.RawExtension) ([]v1beta1.ClusterBlueprintPlane, error) {
	if properties == nil || len(properties.Raw) == 0 {
		return planes, nil
	}
	var of map[string]json.RawMessage
	if err := json.Unmarshal(properties.Raw, &of); err != nil {
		return nil, fmt.Errorf("spec.properties: %w", err)
	}
	out := slices.Clone(planes)
	for i := range out {
		over, ok := of[out[i].Name]
		if !ok {
			continue
		}
		delete(of, out[i].Name)
		if was := out[i].Properties; was != nil && len(was.Raw) > 0 {
			var err error
			if over, err = jsonpatch.MergePatch(was.Raw, over); err != nil {
				return nil, fmt.Errorf("spec.properties.%s: %w", out[i].Name, err)
			}
		}
		out[i].Properties = &runtime.RawExtension{Raw: over}
	}
	if len(of) > 0 {
		return nil, fmt.Errorf("spec.properties names planes the blueprint does not have: %s", strings.Join(slices.Sorted(maps.Keys(of)), ", "))
	}
	return out, nil
}
