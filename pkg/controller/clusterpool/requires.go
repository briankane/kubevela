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

package clusterpool

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/api/equality"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/controller/clusterblueprint"
	"github.com/oam-dev/kubevela/pkg/definition/celexpr"
	"github.com/oam-dev/kubevela/pkg/definition/propexpr"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

// given is what a member made now gets of what the template's blueprint requires.
type given struct {
	// values are what the template reads as context.requires.
	values map[string]any
	// mark tells what the template reads of values from other values, and is "" where it reads none.
	mark string
	// shared names the shared infrastructure among what is required.
	shared []string
	// held says why no member can be made.
	held string
}

// readPaths are the paths of requirements that the template of pool reads, and which of them it can't do without.
func readPaths(pool *v1beta1.ClusterPool) (out []string, needs map[string]bool, err error) {
	raw, err := json.Marshal(parts{pool.Spec.Template.Components, pool.Spec.Template.Spec})
	if err != nil {
		return nil, nil, err
	}
	plan, err := celexpr.Vela.PlanJSON(raw)
	if err != nil {
		return nil, nil, err
	}
	needs = map[string]bool{}
	for _, read := range plan.Reads(propexpr.ContextIdent) {
		path := strings.Join(append([]string{read.Root}, read.Path...), ".")
		if !clusterrequires.Path(path) {
			continue
		}
		if !slices.Contains(out, path) {
			out = append(out, path)
		}
		needs[path] = needs[path] || !read.Defaulted
	}
	slices.Sort(out)
	return out, needs, nil
}

// requirements works out what the blueprint of new members requires, for a cluster with the template's labels, and records
// it. It is recorded before a member is made of it: from then on nobody takes it away, and whoever was about to is seen by
// looking once more.
func (r *Reconciler) requirements(ctx context.Context, pool *v1beta1.ClusterPool) (given, error) {
	ref := pool.Spec.Template.Spec.BlueprintRef
	if ref == nil {
		pool.Status.Requirements = nil
	}
	paths, needs, err := readPaths(pool)
	if err != nil {
		return given{held: "the template: " + err.Error()}, nil //nolint:nilerr // it is the template's to fix
	}
	if ref == nil {
		if len(paths) > 0 {
			return given{held: "the template reads $(" + paths[0] + "), and has no blueprintRef"}, nil
		}
		return given{}, nil
	}
	follows := v1beta1.BlueprintReference{}
	if err := evaluate(*ref, reads(pool, given{}, "", nil), &follows); err != nil {
		if len(paths) > 0 {
			return given{held: "the template: blueprintRef has to be the same for every member: " + err.Error()}, nil
		}
		pool.Status.Requirements = nil
		return given{}, nil
	}
	for looked := false; ; looked = true {
		fleet, err := clusterrequires.Load(ctx, r.APIReader, pool.Namespace)
		if err != nil {
			return given{}, err
		}
		next := &v1beta1.SpokeCluster{}
		next.Namespace, next.Labels, next.Status.Requirements = pool.Namespace, pool.Spec.Template.Labels, pool.Status.Requirements
		is, err := clusterblueprint.RequiredBy(ctx, r.Client, fleet, next, follows, paths)
		switch {
		case err != nil:
			return given{}, err
		case !is.Found && len(paths) == 0:
			return given{}, nil
		case is.Problem != "":
			return given{held: is.Problem}, nil
		}
		changed := !equality.Semantic.DeepEqual(pool.Status.Requirements, is.All)
		was := pool.DeepCopy()
		pool.Status.Requirements = is.All
		if held := clusterrequires.Unmet(is.All); held != "" {
			return given{held: held}, nil
		}
		if !changed || looked {
			return gives(is.All, paths, needs)
		}
		if err := r.Status().Patch(ctx, pool, client.MergeFromWithOptions(was, client.MergeFromWithOptimisticLock{})); err != nil {
			return given{}, err
		}
	}
}

// gives is what a member gets of all, which are met.
func gives(all []v1beta1.SpokeClusterRequirement, paths []string, needs map[string]bool) (given, error) {
	out := given{values: clusterrequires.Values(all)}
	for _, e := range all {
		for _, c := range e.Clusters {
			if c.Kind == v1beta1.SharedInfrastructureKind && !slices.Contains(out.shared, c.Name) {
				out.shared = append(out.shared, c.Name)
			}
		}
	}
	slices.Sort(out.shared)
	if len(paths) == 0 {
		return out, nil
	}
	read := map[string]any{}
	for _, path := range paths {
		var at any = out.values
		for _, key := range strings.Split(path, ".")[2:] {
			in, _ := at.(map[string]any)
			at = in[key]
		}
		if at == nil && needs[path] {
			return given{held: "$(" + path + ") has no value yet"}, nil
		}
		read[path] = at
	}
	raw, err := json.Marshal(read)
	if err != nil {
		return given{}, fmt.Errorf("what the template reads: %w", err)
	}
	sum := sha256.Sum256(raw)
	out.mark = hex.EncodeToString(sum[:8])
	return out, nil
}
