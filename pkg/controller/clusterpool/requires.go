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
	"github.com/oam-dev/kubevela/pkg/oam/poolops"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// given is what a member made now gets of what the template's blueprint requires.
type given struct {
	// values are what the template reads as context.requires.
	values map[string]any
	// mark tells what the template reads of values from other values, and is "" where it reads none.
	mark string
	// held says why no member can be made.
	held string
}

// readPaths are the paths of requirements that a member of pool is made with, and which of them it can't do without.
func readPaths(pool *v1beta1.ClusterPool) (out []string, needs map[string]bool, err error) {
	needs = map[string]bool{}
	raw, err := json.Marshal(pool.Spec.Template.Spec)
	if err != nil {
		return nil, nil, err
	}
	plan, err := celexpr.Vela.PlanJSON(raw)
	if err != nil {
		return nil, nil, err
	}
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

// given works out what a member made now gets, and whether one can be made.
func (r *Reconciler) given(ctx context.Context, pool *v1beta1.ClusterPool) (given, error) {
	paths, needs, err := readPaths(pool)
	if err != nil {
		return given{held: "the template: " + err.Error()}, nil //nolint:nilerr // it is the template's to fix
	}
	all, held, err := r.requirements(ctx, pool, paths)
	if err != nil {
		return given{}, err
	}
	why, err := r.shared(ctx, pool)
	if err != nil {
		return given{}, err
	}
	if why != "" {
		held = strings.TrimPrefix(held+"; "+why, "; ")
	}
	if held != "" {
		return given{held: held}, nil
	}
	return gives(all, paths, needs)
}

// shared says why no member can be made with what the members of pool share, or "".
func (r *Reconciler) shared(ctx context.Context, pool *v1beta1.ClusterPool) (string, error) {
	t := pool.Spec.Template
	read, err := clusterrequires.SharedReads(t.Spec)
	if err != nil {
		return "", err
	}
	if why := clusterrequires.Missing(read, t.Spec.Shared); why != "" {
		return "the template: " + why, nil
	}
	if len(t.Spec.Shared) == 0 {
		return "", nil
	}
	fleet, err := clusterrequires.Load(ctx, r.APIReader, pool.Namespace)
	if err != nil {
		return "", err
	}
	return clusterrequires.Unready(fleet.Uses(t.Spec.Shared, nil), false), nil
}

// requirements works out what the blueprint of new members requires, for a cluster with the template's labels, and records
// it. held says why no member can be made with it. It is recorded before a member is made of it: from then on nobody takes it
// away, and whoever was about to is seen by looking once more.
func (r *Reconciler) requirements(ctx context.Context, pool *v1beta1.ClusterPool, paths []string) (all []v1beta1.SpokeClusterRequirement, held string, err error) {
	ref := pool.Spec.Template.Spec.BlueprintRef
	if ref == nil {
		pool.Status.Requirements = nil
		if len(paths) > 0 {
			return nil, "the template reads $(" + paths[0] + "), and has no blueprintRef", nil
		}
		return nil, "", nil
	}
	follows := v1beta1.BlueprintReference{}
	if err := poolops.Evaluate(*ref, reads(pool, given{}, "", nil), &follows); err != nil {
		if len(paths) > 0 {
			return nil, "the template: blueprintRef has to be the same for every member: " + err.Error(), nil
		}
		pool.Status.Requirements = nil
		return nil, "", nil
	}
	for looked := false; ; looked = true {
		fleet, err := clusterrequires.Load(ctx, r.APIReader, pool.Namespace)
		if err != nil {
			return nil, "", err
		}
		next := &v1beta1.SpokeCluster{}
		next.Namespace, next.Labels, next.Status.Requirements = pool.Namespace, pool.Spec.Template.Labels, pool.Status.Requirements
		next.Spec.Shared = pool.Spec.Template.Spec.Shared
		is, err := clusterblueprint.RequiredBy(ctx, r.Client, fleet, next, follows, paths)
		switch {
		case err != nil:
			return nil, "", err
		case !is.Found && len(paths) == 0:
			return nil, "", nil
		case is.Problem != "":
			return nil, is.Problem, nil
		}
		changed := !equality.Semantic.DeepEqual(pool.Status.Requirements, is.All)
		was := pool.DeepCopy()
		pool.Status.Requirements = is.All
		if held := clusterrequires.Unmet(is.All); held != "" {
			return nil, held, nil
		}
		if !changed || looked {
			return is.All, "", nil
		}
		if err := r.Status().Patch(ctx, pool, client.MergeFromWithOptions(was, client.MergeFromWithOptimisticLock{})); err != nil {
			return nil, "", err
		}
	}
}

// gives is what a member gets of all, which are met.
func gives(all []v1beta1.SpokeClusterRequirement, paths []string, needs map[string]bool) (given, error) {
	out := given{values: map[string]any{"requires": clusterrequires.Values(all)}}
	if len(paths) == 0 {
		return out, nil
	}
	read := map[string]any{}
	for _, path := range paths {
		var at any = out.values
		for _, key := range strings.Split(path, ".")[1:] {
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

// owns are the paths that a member works out for itself, and follows as they change.
var owns = []string{"context.shared.", "context.planes."}

func own(path string) bool {
	return slices.ContainsFunc(owns, func(of string) bool { return strings.HasPrefix(path, of) })
}

// evaluateButOwn works out the expressions in what is given, over context, into out. Those of the member's own stay as they are
// written.
func evaluateButOwn(given any, over map[string]any, out any) error {
	raw, err := json.Marshal(given)
	if err != nil {
		return err
	}
	var is any
	if err := json.Unmarshal(raw, &is); err != nil {
		return err
	}
	kept := map[string]string{}
	is, err = leaves(is, func(s string) (string, error) {
		if !slices.ContainsFunc(owns, func(of string) bool { return strings.Contains(s, of) }) {
			return s, nil
		}
		paths, err := tenancy.Expressions(s)
		if err != nil || !slices.ContainsFunc(paths, own) {
			return s, err
		}
		for _, path := range paths {
			if !own(path) && path != "context.cluster.name" && !strings.HasPrefix(path, "context.cluster.labels.") {
				return "", fmt.Errorf("%s: with context.shared or context.planes, only the name and labels of the cluster can be read, not %s", s, path)
			}
		}
		as := fmt.Sprintf("\x00own:%d", len(kept))
		kept[as] = s
		return as, nil
	})
	if err != nil {
		return err
	}
	var worked any
	if err := poolops.Evaluate(is, over, &worked); err != nil {
		return err
	}
	if worked, err = leaves(worked, func(s string) (string, error) {
		if as, ok := kept[s]; ok {
			return as, nil
		}
		return s, nil
	}); err != nil {
		return err
	}
	if raw, err = json.Marshal(worked); err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

// leaves is v with change made to each string in it.
func leaves(v any, change func(s string) (string, error)) (any, error) {
	var err error
	switch is := v.(type) {
	case string:
		return change(is)
	case []any:
		for i := range is {
			if is[i], err = leaves(is[i], change); err != nil {
				return nil, err
			}
		}
	case map[string]any:
		for k := range is {
			if is[k], err = leaves(is[k], change); err != nil {
				return nil, err
			}
		}
	}
	return v, nil
}
