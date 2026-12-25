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

// Package clusterrequires works out what a cluster's blueprint requires of other clusters, and who requires a cluster.
package clusterrequires

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// Fleet is the clusters and the shared infrastructure of one namespace.
type Fleet struct {
	// Clusters are both, shared infrastructure as Shared gives it.
	Clusters []v1beta1.SpokeCluster
	// Pools are the ClusterPools. They require shared infrastructure for the members they are yet to make.
	Pools []v1beta1.ClusterPool
	// Rolling is the running rollout that a cluster is in, or "".
	Rolling func(sc *v1beta1.SpokeCluster) (string, error)
}

// Load reads the fleet of namespace.
func Load(ctx context.Context, cli client.Reader, namespace string) (Fleet, error) {
	all, err := List(ctx, cli, namespace)
	if err != nil {
		return Fleet{}, err
	}
	var pools v1beta1.ClusterPoolList
	if err := cli.List(ctx, &pools, client.InNamespace(namespace)); err != nil {
		return Fleet{}, err
	}
	out := Of(ctx, cli, all)
	out.Pools = pools.Items
	return out, nil
}

// Of is clusters, whose rollouts are read with cli.
func Of(ctx context.Context, cli client.Reader, clusters []v1beta1.SpokeCluster) Fleet {
	return Fleet{Clusters: clusters, Rolling: func(sc *v1beta1.SpokeCluster) (string, error) { return rolling(ctx, cli, sc) }}
}

// rolling is the rollout that is moving clusters and has sc. One that is over does not count, though the rollout that it is
// part of may still keep sc for it.
func rolling(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster) (string, error) {
	in := sc.Status.Rollout
	if in == nil {
		return "", nil
	}
	ro := &v1beta1.ClusterRollout{}
	if err := cli.Get(ctx, client.ObjectKey{Namespace: sc.Namespace, Name: in.Name}, ro); err != nil {
		return "", client.IgnoreNotFound(err)
	}
	if ro.UID != in.UID || ro.DeletionTimestamp != nil || ro.Over() {
		return "", nil
	}
	return in.Name, nil
}

// VersionOf is the version of blueprint that revision is, or "" where it is none of its revisions.
func VersionOf(blueprint, revision string) string {
	version, ok := strings.CutPrefix(revision, blueprint+"-v")
	if !ok {
		return ""
	}
	return version
}

// InRange reports whether revision is one of blueprint at a version in what.
func InRange(blueprint, revision, what string) bool {
	in, err := semver.NewConstraint(what)
	if err != nil {
		return false
	}
	v, err := semver.NewVersion(VersionOf(blueprint, revision))
	return err == nil && in.Check(v)
}

// Reads are the planes read of each requirement, by its name. The plane "" stands for all of them.
type Reads map[string]map[string]bool

// root is what the paths of all requirements start with.
const root = "context.requires"

// Path reports whether path reads requirements.
func Path(path string) bool { return path == root || strings.HasPrefix(path, root+".") }

// Add adds what path reads of all.
func (r Reads) Add(path string, all []v1beta1.ClusterBlueprintRequirement) error {
	requirement, what, err := readOf(path, all)
	if err != nil {
		return err
	}
	if r[requirement] == nil {
		r[requirement] = map[string]bool{}
	}
	r[requirement][what] = true
	return nil
}

// readOf is the requirement that path reads, and which of its planes: "" for all of them, "." for none.
func readOf(path string, all []v1beta1.ClusterBlueprintRequirement) (string, string, error) {
	parts := strings.Split(path, ".")[2:]
	if len(parts) == 0 {
		return "", "", fmt.Errorf("name the requirement")
	}
	i := slices.IndexFunc(all, func(r v1beta1.ClusterBlueprintRequirement) bool { return r.Name == parts[0] })
	switch {
	case i < 0:
		return "", "", fmt.Errorf("the blueprint has no requirement %s", parts[0])
	case len(parts) == 1:
		return parts[0], "", nil
	case all[i].Use == v1beta1.RequireAll:
		return "", "", fmt.Errorf("%s is a list with one entry per cluster, and can only be read whole", parts[0])
	case parts[1] == "cluster" && len(parts) == 2:
		return parts[0], ".", nil
	case parts[1] == "planes" && len(parts) == 2:
		return parts[0], "", nil
	case parts[1] == "planes" && len(parts) <= 4:
		return parts[0], parts[2], nil
	}
	return "", "", fmt.Errorf("a requirement has cluster, and planes.<plane>.<output>")
}

func (r Reads) plane(requirement, plane string) bool {
	return r[requirement][plane] || r[requirement][""]
}

// relies reports whether consumer goes by what entry gave it: it runs on it, or is about to be sent it.
func relies(consumer *v1beta1.SpokeCluster, entry *v1beta1.SpokeClusterRequirement) bool {
	return entry.Met || entry.Revision == consumer.Status.DispatchedRevision
}

// chosen are the clusters that sc relies on for req, with the entry for revision before any other.
func chosen(sc *v1beta1.SpokeCluster, revision string, req v1beta1.ClusterBlueprintRequirement) []v1beta1.SpokeRequiredCluster {
	var out []v1beta1.SpokeRequiredCluster
	for i := range sc.Status.Requirements {
		e := &sc.Status.Requirements[i]
		if e.Name != req.Name || e.Blueprint != req.Blueprint || !relies(sc, e) {
			continue
		}
		if out == nil || e.Revision == revision {
			out = e.Clusters
		}
	}
	return out
}

func follows(sc *v1beta1.SpokeCluster, blueprint string) bool {
	return sc.Spec.BlueprintRef != nil && sc.Spec.BlueprintRef.Name == blueprint
}

// matches are the clusters that req is about, whatever state they are in, by name. One on its way out is not. The message
// says why there can be none.
func (f Fleet) matches(sc *v1beta1.SpokeCluster, req v1beta1.ClusterBlueprintRequirement) ([]*v1beta1.SpokeCluster, string) {
	var with []string
	for _, key := range req.SameLabels {
		value, ok := sc.Labels[key]
		if !ok {
			return nil, "this cluster has no label " + key + ", which both have to share"
		}
		with = append(with, key+"="+value)
	}
	var out []*v1beta1.SpokeCluster
	for i := range f.Clusters {
		c := &f.Clusters[i]
		if c.Name == sc.Name || c.DeletionTimestamp != nil || c.Annotations[v1beta1.AnnotationPoolMemberLeaving] != "" || !follows(c, req.Blueprint) ||
			slices.ContainsFunc(req.SameLabels, func(key string) bool {
				value, ok := c.Labels[key]
				return !ok || value != sc.Labels[key]
			}) {
			continue
		}
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b *v1beta1.SpokeCluster) int { return cmp.Compare(a.Name, b.Name) })
	if len(out) > 0 {
		return out, ""
	}
	why := "nothing follows " + req.Blueprint
	if len(with) > 0 {
		why += " with " + strings.Join(with, ", ")
	}
	return nil, why
}

// problem is why c does not do for req yet, or "".
func (f Fleet) problem(c *v1beta1.SpokeCluster, req v1beta1.ClusterBlueprintRequirement) (string, error) {
	switch at := c.Status.DispatchedRevision; {
	case VersionOf(req.Blueprint, at) == "":
		return c.Name + " is not on " + req.Blueprint + " yet", nil
	case !InRange(req.Blueprint, at, req.Version):
		return fmt.Sprintf("%s is on %s, which is not in %s", c.Name, at, req.Version), nil
	case c.Status.Connection != v1beta1.ConnectionStateConnected:
		return c.Name + " is not connected", nil
	}
	in, err := f.Rolling(c)
	if err != nil {
		return "", err
	}
	if in != "" {
		return c.Name + " is in rollout " + in, nil
	}
	if h := c.Status.Health; h == nil || h.Status != v1beta1.SpokeHealthy {
		why := c.Name + " is not healthy"
		if h != nil && h.Message != "" {
			why += ": " + h.Message
		}
		return why, nil
	}
	return "", nil
}

// Resolve works out what the entries of revision come to for sc. Where sc is on revision already, it keeps the clusters it
// has, and the last of their outputs, whatever state they are in: only one that is there no longer, or on its way out, gives
// way to another that does.
func (f Fleet) Resolve(sc *v1beta1.SpokeCluster, revision string, entries []v1beta1.ClusterBlueprintRequirement, reads Reads) ([]v1beta1.SpokeClusterRequirement, error) {
	out := make([]v1beta1.SpokeClusterRequirement, 0, len(entries))
	for _, req := range entries {
		got, err := f.resolve(sc, revision, req, reads)
		if err != nil {
			return nil, err
		}
		out = append(out, *got)
	}
	return out, nil
}

func (f Fleet) resolve(sc *v1beta1.SpokeCluster, revision string, req v1beta1.ClusterBlueprintRequirement, reads Reads) (*v1beta1.SpokeClusterRequirement, error) {
	req.Use = cmp.Or(req.Use, v1beta1.RequireOne)
	out := &v1beta1.SpokeClusterRequirement{Name: req.Name, Revision: revision, Blueprint: req.Blueprint, Version: req.Version, Use: req.Use}
	matching, why := f.matches(sc, req)
	problems := map[string]string{}
	for _, c := range matching {
		p, err := f.problem(c, req)
		if err != nil {
			return nil, err
		}
		problems[c.Name] = p
	}
	had, running := chosen(sc, revision, req), revision == sc.Status.DispatchedRevision
	has := func(name string) bool {
		return slices.ContainsFunc(had, func(c v1beta1.SpokeRequiredCluster) bool { return c.Name == name })
	}
	take := matching
	stays := slices.DeleteFunc(slices.Clone(matching), func(c *v1beta1.SpokeCluster) bool { return !has(c.Name) })
	good := slices.DeleteFunc(slices.Clone(matching), func(c *v1beta1.SpokeCluster) bool { return problems[c.Name] != "" })
	switch {
	case req.Use == v1beta1.RequireOne && len(stays) == 1:
		take = stays
	case !running || len(had) == 0:
	case req.Use == v1beta1.RequireAll:
		take = slices.DeleteFunc(slices.Clone(matching), func(c *v1beta1.SpokeCluster) bool { return !has(c.Name) && problems[c.Name] != "" })
	case len(matching) != 1 || len(good) != 1:
		take = nil
	}
	if running && len(take) == 0 && len(had) > 0 {
		out.Clusters = had
		out.Message = cmp.Or(why, "none can take the place of "+had[0].Name) + ": what it gave stays"
		return out, nil
	}
	for _, c := range take {
		var was []v1beta1.SpokeRequiredPlane
		if i := slices.IndexFunc(had, func(h v1beta1.SpokeRequiredCluster) bool { return h.Name == c.Name }); running && i >= 0 {
			was = had[i].Planes
		}
		out.Clusters = append(out.Clusters, v1beta1.SpokeRequiredCluster{Name: c.Name, Kind: KindOf(c), Revision: c.Status.DispatchedRevision, Planes: outputs(c, was, req.Name, reads)})
		if p := problems[c.Name]; p != "" {
			why = strings.TrimPrefix(why+"; "+p, "; ")
		}
	}
	if req.Use == v1beta1.RequireOne && len(take) > 1 {
		names := make([]string, 0, len(take))
		for _, c := range take {
			names = append(names, c.Name)
		}
		why = strings.Join(names, ", ") + " all match, and it has to be one"
	}
	out.Met, out.Message = why == "", why
	return out, nil
}

// outputs are those of c's planes that are read, over what they were.
func outputs(c *v1beta1.SpokeCluster, was []v1beta1.SpokeRequiredPlane, requirement string, reads Reads) []v1beta1.SpokeRequiredPlane {
	all := map[string]map[string]string{}
	for _, p := range was {
		all[p.Name] = maps.Clone(p.Outputs)
	}
	for _, p := range c.Status.Planes {
		if len(p.Outputs) == 0 {
			continue
		}
		if all[p.Name] == nil {
			all[p.Name] = map[string]string{}
		}
		maps.Copy(all[p.Name], p.Outputs)
	}
	var out []v1beta1.SpokeRequiredPlane
	for _, name := range slices.Sorted(maps.Keys(all)) {
		if reads.plane(requirement, name) {
			out = append(out, v1beta1.SpokeRequiredPlane{Name: name, Outputs: all[name]})
		}
	}
	return out
}

// Values are what planes read as context.requires.
func Values(entries []v1beta1.SpokeClusterRequirement) map[string]any {
	out := map[string]any{}
	for _, e := range entries {
		all := make([]any, 0, len(e.Clusters))
		for _, c := range e.Clusters {
			planes := map[string]any{}
			for _, p := range c.Planes {
				values := map[string]any{}
				for k, v := range p.Outputs {
					values[k] = v
				}
				planes[p.Name] = values
			}
			all = append(all, map[string]any{"cluster": c.Name, "planes": planes})
		}
		switch {
		case e.Use == v1beta1.RequireAll:
			out[e.Name] = all
		case len(all) == 1:
			out[e.Name] = all[0]
		}
	}
	return out
}

// Unmet says which of entries are not met, or "".
func Unmet(entries []v1beta1.SpokeClusterRequirement) string {
	var out []string
	for _, e := range entries {
		if !e.Met {
			out = append(out, "it requires "+e.Name+": "+e.Message)
		}
	}
	return strings.Join(out, "; ")
}

// Break is a requirement that a change to a cluster would break.
type Break struct {
	// By is the cluster that has the requirement, or the pool, which says that it is one.
	By string
	v1beta1.SpokeClusterRequirement
}

// pools are the pools as clusters that run on what the members they make next require.
func (f Fleet) pools() []v1beta1.SpokeCluster {
	out := make([]v1beta1.SpokeCluster, 0, len(f.Pools))
	for i := range f.Pools {
		as := v1beta1.SpokeCluster{}
		as.Name, as.Status.Requirements = "pool "+f.Pools[i].Name, slices.DeleteFunc(slices.Clone(f.Pools[i].Status.Requirements), func(e v1beta1.SpokeClusterRequirement) bool {
			// It waits for all but one of them to go.
			return e.Use != v1beta1.RequireAll && len(e.Clusters) > 1
		})
		if len(as.Status.Requirements) > 0 {
			as.Status.DispatchedRevision = as.Status.Requirements[0].Revision
		}
		out = append(out, as)
	}
	return out
}

// Broken are the requirements of the other clusters that sc no longer meets once it is on revision of blueprint, or once it
// is detached where blueprint is "". One that it does not meet now is not broken by that.
func (f Fleet) Broken(sc *v1beta1.SpokeCluster, blueprint, revision string) []Break {
	var out []Break
	all := f.Clusters
	if IsShared(sc) {
		// A pool replaces a cluster that goes, or waits for the one that takes its place. Nothing takes the place of a VPC.
		all = slices.Concat(all, f.pools())
	}
	for i := range all {
		by := &all[i]
		if by.Name == sc.Name || by.DeletionTimestamp != nil {
			continue
		}
		for _, e := range by.Status.Requirements {
			if !relies(by, &e) || !slices.ContainsFunc(e.Clusters, func(c v1beta1.SpokeRequiredCluster) bool { return c.Name == sc.Name }) {
				continue
			}
			if blueprint != "" && (InRange(e.Blueprint, revision, e.Version) || !InRange(e.Blueprint, sc.Status.DispatchedRevision, e.Version)) {
				continue
			}
			out = append(out, Break{By: by.Name, SpokeClusterRequirement: e})
		}
	}
	if IsShared(sc) && blueprint == "" {
		out = append(out, f.madeWith(sc, out)...)
	}
	return out
}

// madeWith are the pool members made with sc that are not in known. One has no SpokeCluster while its cluster is being made
// or deleted, and needs sc all the same.
func (f Fleet) madeWith(sc *v1beta1.SpokeCluster, known []Break) []Break {
	var out []Break
	for i := range f.Pools {
		for _, m := range f.Pools[i].Status.Members {
			if !slices.Contains(m.Requires, sc.Name) || slices.ContainsFunc(known, func(b Break) bool { return b.By == m.Name }) {
				continue
			}
			e := v1beta1.SpokeClusterRequirement{}
			if ref := sc.Spec.BlueprintRef; ref != nil {
				e.Blueprint = ref.Name
			}
			out = append(out, Break{By: m.Name, SpokeClusterRequirement: e})
		}
	}
	return out
}

// Needed are the requirements that no other cluster meets in place of sc. A cluster that has others in a use: all lets go of
// sc as soon as that is on its way out.
func (f Fleet) Needed(sc *v1beta1.SpokeCluster) []Break {
	return slices.DeleteFunc(f.Broken(sc, "", ""), func(b Break) bool { return b.Use == v1beta1.RequireAll && len(b.Clusters) > 1 })
}

// Says names those who have the requirements.
func Says(all []Break) string {
	var out []string
	for _, b := range all {
		if s := strings.TrimSpace(fmt.Sprintf("%s requires %s %s", b.By, b.Blueprint, b.Version)); !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return strings.Join(out, ", ")
}

// MayBreak reports whether sc may be detached, or given another blueprint or revision, whoever requires it.
func MayBreak(sc *v1beta1.SpokeCluster) bool {
	return sc.Annotations[v1beta1.AnnotationBreakRequirements] == "true"
}
