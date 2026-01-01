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
	"encoding/json"

	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// PlaneAsWritten is a version with the definitions it was written with, and not at the versions that publishing it added. Where
// the author wrote a version too, it can't be told which are whose, so all of them stay.
func PlaneAsWritten(r *v1beta1.ClusterPlaneRevision) v1beta1.ClusterPlaneSpec {
	bare := *r.Spec.Plane.DeepCopy()
	for i := range bare.Components {
		c := &bare.Components[i]
		c.Type = unpinned(c.Type)
		for j := range c.Traits {
			c.Traits[j].Type = unpinned(c.Traits[j].Type)
		}
	}
	for i := range bare.Sources {
		bare.Sources[i].Type = unpinned(bare.Sources[i].Type)
	}
	for i := range bare.Policies {
		if p := &bare.Policies[i]; p.Type == v1alpha1.OverridePolicyType && p.Properties != nil {
			p.Properties = unpinnedOverride(p.Properties)
		}
	}
	if r.Spec.Hash == tenancy.SpecHash(bare) {
		return bare
	}
	return r.Spec.Plane
}

func unpinnedOverride(properties *runtime.RawExtension) *runtime.RawExtension {
	v := decoded(properties.Raw)
	props, _ := v.(map[string]any)
	components, _ := props["components"].([]any)
	bare := func(of any) {
		if m, ok := of.(map[string]any); ok {
			if typ, ok := m["type"].(string); ok {
				m["type"] = unpinned(typ)
			}
		}
	}
	for _, c := range components {
		bare(c)
		if m, ok := c.(map[string]any); ok {
			traits, _ := m["traits"].([]any)
			for _, t := range traits {
				bare(t)
			}
		}
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return properties
	}
	return &runtime.RawExtension{Raw: raw}
}

// triedPlanes is how many planes a blueprint can have for every way of writing them to be tried.
const triedPlanes = 8

// BlueprintAsWritten is a version with a revision on only the planes that were written with one: publishing puts one on the
// others. The version's hash is of what was written, which tells when the right ones are bare. The planes that now has bare are
// tried first.
func BlueprintAsWritten(r *v1beta1.ClusterBlueprintRevision, now v1beta1.ClusterBlueprintSpec) v1beta1.ClusterBlueprintSpec {
	planes := r.Spec.Blueprint.Planes
	with := func(bare func(i int) bool) (*v1beta1.ClusterBlueprintSpec, bool) {
		out := r.Spec.Blueprint.DeepCopy()
		for i := range out.Planes {
			if bare(i) {
				out.Planes[i].Ref.Revision = ""
			}
		}
		return out, r.Spec.Hash == tenancy.SpecHash(*out)
	}
	bareNow := map[string]bool{}
	for _, p := range now.Planes {
		bareNow[p.Name] = p.Ref.Revision == ""
	}
	if out, ok := with(func(i int) bool { return bareNow[planes[i].Name] }); ok {
		return *out
	}
	if out, ok := with(func(int) bool { return true }); ok {
		return *out
	}
	if len(planes) <= triedPlanes {
		for set := range 1 << len(planes) {
			if out, ok := with(func(i int) bool { return set&(1<<i) != 0 }); ok {
				return *out
			}
		}
	}
	return r.Spec.Blueprint
}
