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

package clusterrequires

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// sharedRead is any mention of what is shared, in whatever expression.
var sharedRead = regexp.MustCompile(`context\.shared(?:\.([A-Za-z0-9_-]+))?(?:\.([A-Za-z0-9_-]+))?`)

// SharedReads are the outputs that v reads of what is shared, by the name each goes by. One that names no output is "".
func SharedReads(v any) (map[string][]string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for _, m := range sharedRead.FindAllStringSubmatch(string(raw), -1) {
		if !slices.Contains(out[m[1]], m[2]) {
			out[m[1]] = append(out[m[1]], m[2])
		}
	}
	return out, nil
}

// Missing says what of that which is read is not named in shared, or "".
func Missing(read map[string][]string, shared map[string]v1beta1.SharedInfrastructureReference) string {
	for _, name := range slices.Sorted(maps.Keys(read)) {
		if _, ok := shared[name]; !ok {
			return fmt.Sprintf("$(context.shared.%s) is read, and spec.shared does not have %s", name, name)
		}
	}
	return ""
}

// Uses is what shared comes to, for one that had was of it before. What was healthy once stays as it was then, for as long as
// the same is named.
func (f Fleet) Uses(shared map[string]v1beta1.SharedInfrastructureReference, was []v1beta1.SharedInfrastructureUse) []v1beta1.SharedInfrastructureUse {
	var out []v1beta1.SharedInfrastructureUse
	for _, name := range slices.Sorted(maps.Keys(shared)) {
		use := v1beta1.SharedInfrastructureUse{Name: name, Infrastructure: shared[name].Name}
		if i := slices.IndexFunc(was, func(u v1beta1.SharedInfrastructureUse) bool {
			return u.Name == name && u.Infrastructure == use.Infrastructure
		}); i >= 0 {
			use.Ready, use.Outputs = was[i].Ready, was[i].Outputs
		}
		i := slices.IndexFunc(f.Clusters, func(c v1beta1.SpokeCluster) bool { return IsShared(&c) && c.Name == use.Infrastructure })
		switch {
		case i < 0:
			use.Message = "there is no SharedInfrastructure " + use.Infrastructure
		case f.Clusters[i].DeletionTimestamp != nil:
			use.Message = use.Infrastructure + " is being deleted"
		case f.Clusters[i].Status.Health == nil || f.Clusters[i].Status.Health.Status != v1beta1.SpokeHealthy:
			use.Message = use.Infrastructure + " is not healthy"
			if h := f.Clusters[i].Status.Health; h != nil && h.Message != "" {
				use.Message += ": " + h.Message
			}
		default:
			use.Ready, use.Outputs = true, nil
			for _, p := range f.Clusters[i].Status.Planes {
				use.Outputs = p.Outputs
			}
		}
		out = append(out, use)
	}
	return out
}

// Unready says what of all can't be used, or "". Where running is set, what was healthy once will do.
func Unready(all []v1beta1.SharedInfrastructureUse, running bool) string {
	var out []string
	for _, u := range all {
		if u.Message != "" && (!running || !u.Ready) {
			out = append(out, "shared."+u.Name+": "+u.Message)
		}
	}
	return strings.Join(out, "; ")
}

// SharedValues are what is read as context.shared.
func SharedValues(all []v1beta1.SharedInfrastructureUse) map[string]any {
	out := map[string]any{}
	for _, u := range all {
		values := map[string]any{}
		for k, v := range u.Outputs {
			values[k] = v
		}
		out[u.Name] = values
	}
	return out
}

func names(shared map[string]v1beta1.SharedInfrastructureReference, name string) bool {
	for _, ref := range shared {
		if ref.Name == name {
			return true
		}
	}
	return false
}

// UsedBy are those who use the SharedInfrastructure called name: clusters and other shared infrastructure until they are gone,
// pools whether they have members or not, and members that have no SpokeCluster yet, or no longer.
func (f Fleet) UsedBy(name string) []string {
	var out []string
	for i := range f.Clusters {
		c := &f.Clusters[i]
		if names(c.Spec.Shared, name) || slices.ContainsFunc(c.Status.Shared, func(u v1beta1.SharedInfrastructureUse) bool { return u.Infrastructure == name }) {
			out = append(out, c.Name)
		}
	}
	for i := range f.Pools {
		p := &f.Pools[i]
		if names(p.Spec.Template.Spec.Shared, name) {
			out = append(out, "pool "+p.Name)
		}
		for _, m := range p.Status.Members {
			if slices.Contains(m.Shared, name) && !slices.Contains(out, m.Name) {
				out = append(out, m.Name)
			}
		}
	}
	slices.Sort(out)
	return out
}

// circle is the way from the SharedInfrastructure called name, which has shared, back to it, or nil.
func (f Fleet) circle(name string, shared map[string]v1beta1.SharedInfrastructureReference) []string {
	done := map[string]bool{}
	var visit func(shared map[string]v1beta1.SharedInfrastructureReference, path []string) []string
	visit = func(shared map[string]v1beta1.SharedInfrastructureReference, path []string) []string {
		for _, key := range slices.Sorted(maps.Keys(shared)) {
			next := shared[key].Name
			through := append(slices.Clone(path), next)
			if next == name {
				return through
			}
			if done[next] {
				continue
			}
			done[next] = true
			for i := range f.Clusters {
				if c := &f.Clusters[i]; IsShared(c) && c.Name == next {
					if found := visit(c.Spec.Shared, through); found != nil {
						return found
					}
				}
			}
		}
		return nil
	}
	return visit(shared, []string{name})
}

// reader is something that reads outputs of what is shared.
type reader struct {
	name   string
	shared map[string]v1beta1.SharedInfrastructureReference
	reads  any
}

// readsOf says who reads one of outputs of the SharedInfrastructure called name.
func (f Fleet) readsOf(ctx context.Context, cli client.Reader, namespace, name string, outputs []string) ([]string, error) {
	var all []reader
	var shared v1beta1.SharedInfrastructureList
	if err := cli.List(ctx, &shared, client.InNamespace(namespace)); err != nil {
		return nil, err
	}
	for i := range shared.Items {
		all = append(all, reader{shared.Items[i].Name, shared.Items[i].Spec.Shared, shared.Items[i].Spec.Plane})
	}
	for i := range f.Pools {
		all = append(all, reader{"pool " + f.Pools[i].Name, f.Pools[i].Spec.Template.Spec.Shared, f.Pools[i].Spec.Template})
	}
	for i := range f.Clusters {
		c := &f.Clusters[i]
		if IsShared(c) || !names(c.Spec.Shared, name) {
			continue
		}
		reads := []any{c.Spec}
		for _, at := range slices.Compact([]string{c.Assigned(), c.Status.DispatchedRevision}) {
			if at == "" {
				continue
			}
			rev := &v1beta1.ClusterBlueprintRevision{}
			if err := cli.Get(ctx, client.ObjectKey{Namespace: namespace, Name: at}, rev); client.IgnoreNotFound(err) != nil {
				return nil, err
			}
			reads = append(reads, rev.Spec.Blueprint.Planes)
		}
		all = append(all, reader{c.Name, c.Spec.Shared, reads})
	}
	var out []string
	for _, r := range all {
		read, err := SharedReads(r.reads)
		if err != nil {
			return nil, err
		}
		for _, as := range slices.Sorted(maps.Keys(r.shared)) {
			if r.shared[as].Name != name {
				continue
			}
			for _, o := range outputs {
				if slices.Contains(read[as], o) || slices.Contains(read[as], "") {
					out = append(out, fmt.Sprintf("%s reads %s", r.name, o))
				}
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// AdmitShared refuses to take a SharedInfrastructure, or an output of it, from those who use it, and one that would use itself.
// was is nil where it is made, and next where it is deleted. Where the one who asks breaks that on purpose, it warns of it
// instead.
func AdmitShared(ctx context.Context, cli client.Reader, was, next *v1beta1.SharedInfrastructure) ([]string, error) {
	is := next
	if is == nil {
		is = was
	}
	fleet, err := Load(ctx, cli, is.Namespace)
	if err != nil {
		return nil, fmt.Errorf("failed to list what may use this: %w", err)
	}
	what, who := "deleting", []string(nil)
	switch {
	case next == nil:
		who = fleet.UsedBy(was.Name)
	default:
		if through := fleet.circle(next.Name, next.Spec.Shared); through != nil {
			return nil, fmt.Errorf("spec.shared: it would use itself: %s", strings.Join(through, " > "))
		}
		if was == nil {
			return nil, nil
		}
		var gone []string
		for _, o := range was.Spec.Plane.Outputs {
			if !slices.ContainsFunc(next.Spec.Plane.Outputs, func(n v1beta1.ClusterPlaneOutput) bool { return n.Name == o.Name }) {
				gone = append(gone, o.Name)
			}
		}
		if len(gone) == 0 {
			return nil, nil
		}
		what = "removing outputs of"
		if who, err = fleet.readsOf(ctx, cli, next.Namespace, next.Name, gone); err != nil {
			return nil, err
		}
	}
	if len(who) == 0 {
		return nil, nil
	}
	said := fmt.Sprintf("%s SharedInfrastructure %s breaks what uses it: %s", what, is.Name, strings.Join(who, ", "))
	if is.Annotations[v1beta1.AnnotationBreakRequirements] == "true" {
		return []string{said}, nil
	}
	return nil, fmt.Errorf("%s. Annotate it with %s: \"true\" to override", said, v1beta1.AnnotationBreakRequirements)
}

// AdmitMove refuses to have a cluster use another SharedInfrastructure than the one it was made with. Where the one who asks
// does that on purpose, it warns of it instead.
func AdmitMove(was, next *v1beta1.SpokeCluster) ([]string, error) {
	var moved []string
	for _, name := range slices.Sorted(maps.Keys(was.Spec.Shared)) {
		if to, ok := next.Spec.Shared[name]; ok && to != was.Spec.Shared[name] {
			moved = append(moved, "shared."+name)
		}
	}
	if len(moved) == 0 {
		return nil, nil
	}
	said := fmt.Sprintf("%s: a cluster stays with the shared infrastructure it was made with. Make a new cluster", strings.Join(moved, ", "))
	if MayBreak(next) {
		return []string{said}, nil
	}
	return nil, fmt.Errorf("%s, or annotate this one with %s: \"true\" to override", said, v1beta1.AnnotationBreakRequirements)
}
