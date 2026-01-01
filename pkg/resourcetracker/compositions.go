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

package resourcetracker

import (
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/api/equality"

	pkgmulticluster "github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// CompositionResource is what stands for e where resources are told apart. No cluster has one: a composition is only ever an
// entry of the root tracker.
func CompositionResource(e v1beta1.CompositionEntry) v1beta1.ManagedResource {
	mr := v1beta1.ManagedResource{}
	mr.APIVersion, mr.Kind = v1beta1.SchemeGroupVersion.String(), "Composition"
	mr.Component, mr.Name, mr.Namespace, mr.Cluster = e.Path, e.Path, e.Namespace, e.Cluster
	if mr.Cluster == "" {
		mr.Cluster = pkgmulticluster.Local
	}
	return mr
}

// IsPart reports whether e is a part of another composition, rather than a component of the Application.
func IsPart(e v1beta1.CompositionEntry) bool { return strings.Contains(e.Path, "/") }

// SameEntry reports whether a and b are one entry: the same run in the same cluster, of the type the component has or of the same
// one that it had.
func SameEntry(a, b *v1beta1.CompositionEntry) bool {
	return a.Path == b.Path && a.Retired == b.Retired && entryCluster(a) == entryCluster(b)
}

func entryCluster(e *v1beta1.CompositionEntry) string {
	return CompositionResource(*e).Cluster
}

// HubPart is the path of the hub-only part that e is, or is a part of, or "", among entries retired as e is. Of one in another,
// it is the outer.
func HubPart(entries []v1beta1.CompositionEntry, e *v1beta1.CompositionEntry) string {
	at := ""
	if entryCluster(e) != pkgmulticluster.Local {
		return at
	}
	for i := range entries {
		hub := &entries[i]
		if len(hub.Asks) > 0 && hub.Retired == e.Retired && (e.Path == hub.Path || strings.HasPrefix(e.Path, hub.Path+"/")) && (at == "" || len(hub.Path) < len(at)) {
			at = hub.Path
		}
	}
	return at
}

// RetireCompositions is entries with those of component in cluster that are retired as from, and of its parts, retired as to
// instead. "" is for those that are not retired. What comes back is run again: some of it may be gone. A hub-only part is of
// every placement asking for it, so it is retired and comes back by its own path only. What comes back in the place of another is
// added to it.
func RetireCompositions(entries []v1beta1.CompositionEntry, component, cluster, from, to string) []v1beta1.CompositionEntry {
	at := &v1beta1.CompositionEntry{Path: component, Cluster: cluster}
	out := make([]v1beta1.CompositionEntry, 0, len(entries))
	for i := range entries {
		e := *entries[i].DeepCopy()
		hub := HubPart(entries, &entries[i])
		if (e.Path == component || strings.HasPrefix(e.Path, component+"/")) && entryCluster(&e) == entryCluster(at) && e.Retired == from &&
			(hub == "" || hub == component) {
			e.Retired = to
			if to == "" {
				e.Settled, e.DeleteFailingSince = false, nil
			}
		}
		if j := slices.IndexFunc(out, func(o v1beta1.CompositionEntry) bool { return SameEntry(&o, &e) }); j >= 0 {
			kept, back := out[j], e
			if len(kept.Asks) == 0 {
				kept, back = back, kept
			}
			out[j] = merged(kept, back)
			continue
		}
		out = append(out, e)
	}
	return out
}

// merged is e, to be run again, with what o has as well.
func merged(e, o v1beta1.CompositionEntry) v1beta1.CompositionEntry {
	e.Settled = false
	e.Records = union(e.Records, o.Records)
	e.Objects = union(e.Objects, o.Objects)
	e.Secrets = union(e.Secrets, o.Secrets)
	for _, c := range o.Children {
		if !slices.ContainsFunc(e.Children, func(have v1beta1.CompositionChild) bool { return have.Name == c.Name }) {
			e.Children = append(e.Children, c)
		}
	}
	return e
}

func union[T any](a, b []T) []T {
	for _, x := range b {
		if !slices.ContainsFunc(a, func(have T) bool { return equality.Semantic.DeepEqual(have, x) }) {
			a = append(a, x)
		}
	}
	return a
}
