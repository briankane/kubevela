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
	"maps"
	"slices"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/util/intstr"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/placeagain"
)

// templateOf tells the template of pool from others. A changed namePrefix makes no other template of it: it is for new
// members only.
func templateOf(pool *v1beta1.ClusterPool) (string, error) {
	t := pool.Spec.Template
	t.NamePrefix = ""
	return hashOf(t)
}

func hashOf(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	// Once more, for the order of what is kept as raw JSON.
	var is any
	if err := json.Unmarshal(raw, &is); err != nil {
		return "", err
	}
	if raw, err = json.Marshal(is); err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:8]), nil
}

// placementOf names the placement labels sc may have: those it was given, and those of the template now.
func placementOf(pool *v1beta1.ClusterPool, sc *v1beta1.SpokeCluster) []string {
	keys := slices.Collect(maps.Keys(pool.Spec.Template.PlacementLabels))
	if given := sc.Annotations[annotationPlacement]; given != "" {
		keys = append(keys, strings.Split(given, ",")...)
	}
	return keys
}

// stay is those of members that are not on their way out.
func stay(members []*member) []*member {
	return slices.DeleteFunc(slices.Clone(members), func(m *member) bool { return m.phase == v1beta1.PoolMemberLeaving })
}

// bounds are how many clusters there may be past size, and how many fewer may be available.
func bounds(u *v1beta1.ClusterPoolUpdateStrategy, size int) (surge, unavailable int, err error) {
	surge = 1
	if u != nil && u.MaxSurge != nil {
		if surge, err = intstr.GetScaledValueFromIntOrPercent(u.MaxSurge, size, true); err != nil {
			return 0, 0, fmt.Errorf("updateStrategy.maxSurge: %w", err)
		}
	}
	if u != nil && u.MaxUnavailable != nil {
		if unavailable, err = intstr.GetScaledValueFromIntOrPercent(u.MaxUnavailable, size, false); err != nil {
			return 0, 0, fmt.Errorf("updateStrategy.maxUnavailable: %w", err)
		}
	}
	surge, unavailable = max(surge, 0), max(unavailable, 0)
	if surge == 0 && unavailable == 0 {
		unavailable = 1
	}
	return surge, unavailable, nil
}

// update is what comes of a look at a pool with outdated members.
type update struct {
	// add is how many members to make, or to have go where it is less than 0.
	add int
	// says is what it waits for.
	says []string
}

// replace has outdated members go as far as the pool's updateStrategy allows, and says how many to make for them.
func (r *Reconciler) replace(ctx context.Context, pool *v1beta1.ClusterPool, members []*member, size int) (update, error) {
	staying := stay(members)
	short := size - len(staying)
	if u := pool.Spec.UpdateStrategy; u != nil && u.Type == v1beta1.PoolOnDelete {
		return update{add: short}, nil
	}
	surge, unavailable, err := bounds(pool.Spec.UpdateStrategy, size)
	if err != nil {
		return update{add: max(short, 0)}, err
	}
	// One that has its replacement goes before one that waits for it, unless data keeps it.
	var replaced, kept, up, down []*member
	var says []string
	available, current := 0, 0
	for _, m := range staying {
		is := m.phase == v1beta1.PoolMemberReady
		switch {
		case !m.goes():
			current++
			var why string
			if is, why, err = r.available(ctx, m); err != nil {
				return update{add: max(short, 0)}, err
			}
			if !is {
				says = append(says, m.name+": "+why)
			}
		case is && slices.ContainsFunc(staying, func(o *member) bool { return o.spoke.Annotations[v1beta1.AnnotationPoolMemberReplaces] == m.name }):
			if len(r.kept(ctx, pool, m.spoke)) > 0 {
				kept = append(kept, m)
			} else {
				replaced = append(replaced, m)
			}
		case is:
			up = append(up, m)
		default:
			down = append(down, m)
		}
		if is {
			available++
		}
	}
	old := len(replaced) + len(kept) + len(up)
	if old+len(down) == 0 {
		// The last of them are on their way out.
		return update{add: min(short, max(size+surge-len(members), 0))}, nil
	}
	// One that is not available goes first, since nothing is lost by it, though not before there is one for it.
	floor := size - unavailable
	notYet := current - (available - old)
	for _, from := range []struct {
		members []*member
		most    int
	}{{down, len(staying) - floor - notYet}, {append(replaced, kept...), available - floor}, {up, available - floor - len(replaced)}} {
		if from.most <= 0 {
			continue
		}
		picked, held, err := r.pick(ctx, pool, from.members, len(stay(members)), min(from.most, len(from.members)), false)
		if err != nil {
			return update{says: says}, err
		}
		says = append(says, held...)
		for _, m := range picked {
			if _, err := r.leave(ctx, pool, m); err != nil {
				return update{says: says}, fmt.Errorf("%s: %w", m.name, err)
			}
		}
	}
	if len(says) > 0 {
		says = []string{"updating to the new template: " + strings.Join(says, "; ")}
	}
	return update{add: max(min(size-current, size+surge-len(members)), 0), says: says}, nil
}

// projectsFollow is how long projects have to take in a cluster that was opened to Applications.
const projectsFollow = 15 * time.Second

// available says whether m may take the place of another: it is ready, and the Applications that select it have been healthy
// on it.
func (r *Reconciler) available(ctx context.Context, m *member) (bool, string, error) {
	if m.phase != v1beta1.PoolMemberReady {
		return false, m.message, nil
	}
	if m.spoke.Annotations[annotationAvailable] != "" {
		return true, "", nil
	}
	opened, err := time.Parse(time.RFC3339, m.spoke.Annotations[annotationOpened])
	if err != nil {
		return false, "", fmt.Errorf("when %s was opened to Applications: %w", m.name, err)
	}
	record, err := placeagain.Record(ctx, r.Client, m.name)
	if err != nil || record == nil {
		return false, "waiting to be registered with cluster-gateway", err
	}
	var apps v1beta1.ApplicationList
	if err := r.List(ctx, &apps); err != nil {
		return false, "", err
	}
	var waits []string
	for i := range apps.Items {
		app := &apps.Items[i]
		if app.DeletionTimestamp != nil || !placeagain.Selects(ctx, r.Client, app, record) {
			if app.DeletionTimestamp == nil && placeagain.AsksProject(app) && time.Since(opened) < projectsFollow {
				waits = append(waits, "Application "+app.Namespace+"/"+app.Name+" may be scheduled yet, once its project has the cluster")
			}
			continue
		}
		if why := healthyOn(app, m.name, opened); why != "" {
			waits = append(waits, "Application "+app.Namespace+"/"+app.Name+" "+why)
		}
	}
	if len(waits) > 0 {
		slices.Sort(waits)
		// A run from the second in which m was opened may not have found it.
		return false, strings.Join(waits, ", "), placeagain.Run(ctx, r.Client, opened, func(app *v1beta1.Application) bool {
			return placeagain.Selects(ctx, r.Client, app, record) && !on(app, m.name)
		})
	}
	_, err = r.stamp(ctx, m, annotationAvailable)
	return err == nil, "", err
}

// on says whether app reports a component on cluster.
func on(app *v1beta1.Application, cluster string) bool {
	return slices.ContainsFunc(app.Status.Services, func(s common.ApplicationComponentStatus) bool { return s.Cluster == cluster })
}

// healthyOn is why app cannot be said to be healthy on cluster, which it could be placed on since at.
func healthyOn(app *v1beta1.Application, cluster string, at time.Time) string {
	run := app.Status.Workflow
	if run == nil || !run.Finished || !placeagain.StartedSince(run, at) && !on(app, cluster) {
		return "is not scheduled yet"
	}
	if run.Phase == workflowv1alpha1.WorkflowStateFailed || run.Phase == workflowv1alpha1.WorkflowStateTerminated {
		return "did not finish its workflow: " + string(run.Phase)
	}
	for _, s := range app.Status.Services {
		if s.Cluster == cluster && !s.Healthy {
			return strings.TrimSuffix("is not healthy: component "+s.Name+": "+s.Message, ": ")
		}
	}
	return ""
}

// replaced says whether a rollout wants a new member for sc.
func replaced(sc *v1beta1.SpokeCluster) bool {
	return sc.Status.Rollout != nil && sc.Status.Rollout.Replace
}

// replacements records the members that a rollout wants a new one for, and forgets those that have it, or that are to stay after
// all. It outlives a member that goes before there is one for it.
func replacements(pool *v1beta1.ClusterPool, members []*member) {
	all := pool.Status.Replacing
	for _, m := range members {
		if !replaced(m.spoke) {
			all = slices.DeleteFunc(all, func(p v1beta1.ClusterPoolReplacement) bool { return p.Name == m.name })
			continue
		}
		next := v1beta1.ClusterPoolReplacement{Name: m.name, Revision: m.spoke.Status.Rollout.To}
		if m.spoke.Status.Rollout.PutBack {
			next.Revision = m.spoke.Status.Rollout.From
		}
		if i := slices.IndexFunc(all, func(p v1beta1.ClusterPoolReplacement) bool { return p.Name == m.name }); i >= 0 {
			all[i] = next
		} else {
			all = append(all, next)
		}
	}
	for _, m := range members {
		if of := m.spoke.Annotations[v1beta1.AnnotationPoolMemberReplaces]; of != "" && !m.leaving() {
			all = slices.DeleteFunc(all, func(p v1beta1.ClusterPoolReplacement) bool { return p.Name == of })
		}
	}
	pool.Status.Replacing = all
}
