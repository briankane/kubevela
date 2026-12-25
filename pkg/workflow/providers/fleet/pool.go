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
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterpool"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// Pool is a ClusterPool.
type Pool struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	// Autoscaling says whether load decides Replicas.
	Autoscaling bool `json:"autoscaling"`
	// Replicas is how many members there should be, Current how many there are but for those leaving, and Ready how many of them are.
	Replicas int32 `json:"replicas"`
	Current  int32 `json:"current"`
	Ready    int32 `json:"ready"`
	// Settled says that all of them are there and ready.
	Settled bool         `json:"settled"`
	Message string       `json:"message"`
	Members []PoolMember `json:"members"`
}

// PoolMember is one cluster of a pool.
type PoolMember struct {
	Name    string `json:"name"`
	Index   *int32 `json:"index,omitempty"`
	Phase   string `json:"phase"`
	Message string `json:"message"`
}

// FoundPool is what #GetPool, #WaitPool and #ScalePoolAndWait return.
type FoundPool struct {
	Pool
	Found bool `json:"found"`
}

// Pools is what #ListPools returns.
type Pools struct {
	Pools []Pool `json:"pools"`
}

func poolOf(p *v1beta1.ClusterPool) Pool {
	out := Pool{Name: p.Name, Namespace: p.Namespace, Autoscaling: p.Spec.Autoscaling != nil, Replicas: p.Status.DesiredReplicas,
		Current: p.Status.Replicas, Ready: p.Status.ReadyReplicas, Message: p.Status.Message, Members: []PoolMember{}}
	if p.Spec.Replicas != nil {
		out.Replicas = *p.Spec.Replicas
	}
	kept := p.Spec.UpdateStrategy != nil && p.Spec.UpdateStrategy.Type == v1beta1.PoolOnDelete
	out.Settled = p.Status.ObservedGeneration == p.Generation && out.Current == out.Replicas && out.Ready == out.Replicas && (kept || p.Status.OutdatedReplicas == 0)
	for _, m := range p.Status.Members {
		out.Members = append(out.Members, PoolMember{Name: m.Name, Index: m.Index, Phase: string(m.Phase), Message: m.Message})
	}
	return out
}

func (c *caller) pool(ctx context.Context, what Named) (*v1beta1.ClusterPool, bool, error) {
	ns, err := c.in(what.Namespace)
	if err != nil {
		return nil, false, err
	}
	p := &v1beta1.ClusterPool{}
	found, err := c.get(ctx, kindPool, ns, what.Name, p)
	p.Name, p.Namespace = what.Name, ns
	return p, found, err
}

// GetPool reads one pool.
func GetPool(ctx context.Context, params *oamprovidertypes.Params[Named]) (*oamprovidertypes.Returns[FoundPool], error) {
	p, found, err := callerOf(ctx, params.RuntimeParams, "#GetPool").pool(ctx, params.Params)
	if err != nil {
		return nil, err
	}
	return &oamprovidertypes.Returns[FoundPool]{Returns: readPool(p, found)}, nil
}

// ListPools reads the pools of a namespace, by name.
func ListPools(ctx context.Context, params *oamprovidertypes.Params[Listed]) (*oamprovidertypes.Returns[Pools], error) {
	c := callerOf(ctx, params.RuntimeParams, "#ListPools")
	ns, err := c.in(params.Params.Namespace)
	if err != nil {
		return nil, err
	}
	var list v1beta1.ClusterPoolList
	if err := c.list(ctx, kindPool, ns, params.Params.Labels, &list); err != nil {
		return nil, err
	}
	if err := tooMany(c.do, len(list.Items)); err != nil {
		return nil, err
	}
	out := Pools{Pools: make([]Pool, 0, len(list.Items))}
	for i := range list.Items {
		out.Pools = append(out.Pools, poolOf(&list.Items[i]))
	}
	slices.SortFunc(out.Pools, func(a, b Pool) int { return strings.Compare(a.Name, b.Name) })
	return &oamprovidertypes.Returns[Pools]{Returns: out}, nil
}

// ScaleVars are the parameters of #ScalePool and #ScalePoolAndWait.
type ScaleVars struct {
	Named
	Replicas int32 `json:"replicas"`
}

// scale has the pool of v be of its size.
func (c *caller) scale(ctx context.Context, v ScaleVars) (*v1beta1.ClusterPool, bool, outcome, error) {
	p, found, err := c.pool(ctx, v.Named)
	switch {
	case err != nil:
		return p, found, outcome{}, err
	case !found:
		return p, found, missing(p), nil
	case p.Spec.Autoscaling != nil:
		return p, found, failed("ClusterPool %s is sized by its load: change spec.autoscaling instead", p.Name), nil
	case p.Spec.Replicas != nil && *p.Spec.Replicas == v.Replicas:
		return p, found, outcome{Message: fmt.Sprintf("ClusterPool %s is to have %d members", p.Name, v.Replicas)}, nil
	}
	if err := c.may(ctx, kindPool, p.Namespace, p.Name); err != nil {
		return p, found, outcome{}, err
	}
	was := p.DeepCopy()
	p.Spec.Replicas = &v.Replicas
	// Refused where the pool was changed since it was read, such as to be sized by load.
	if err := c.Patch(ctx, p, client.MergeFromWithOptions(was, client.MergeFromWithOptimisticLock{})); err != nil {
		return p, found, outcome{}, fmt.Errorf("%s: %w", c.do, err)
	}
	return p, found, outcome{Message: fmt.Sprintf("ClusterPool %s is to have %d members", p.Name, v.Replicas)}, nil
}

func missing(p *v1beta1.ClusterPool) outcome {
	return failed("there is no ClusterPool %s in %s", p.Name, p.Namespace)
}

func readPool(p *v1beta1.ClusterPool, found bool) FoundPool {
	return FoundPool{Pool: poolOf(p), Found: found}
}

// ScalePool changes how many members a pool has.
func ScalePool(ctx context.Context, params *oamprovidertypes.Params[ScaleVars]) (*oamprovidertypes.Returns[FoundPool], error) {
	p, found, got, err := callerOf(ctx, params.RuntimeParams, "#ScalePool").scale(ctx, params.Params)
	if err != nil {
		return nil, err
	}
	return returns(params, got, readPool(p, found), nil)
}

// size is what the pool makes of a step that waits for all its members.
func (p FoundPool) size() outcome {
	says := fmt.Sprintf("ClusterPool %s has %d of %d members ready", p.Name, p.Ready, p.Replicas)
	if p.Message != "" {
		says += ": " + p.Message
	}
	return outcome{Waiting: !p.Settled, Message: says}
}

// WaitPool has the step wait until a pool has the members it should.
func WaitPool(ctx context.Context, params *oamprovidertypes.Params[Named]) (*oamprovidertypes.Returns[FoundPool], error) {
	p, found, err := callerOf(ctx, params.RuntimeParams, "#WaitPool").pool(ctx, params.Params)
	if err != nil {
		return nil, err
	}
	out := readPool(p, found)
	if !found {
		return returns(params, missing(p), out, nil)
	}
	return returns(params, out.size(), out, nil)
}

// ScalePoolAndWait is ScalePool, then WaitPool.
func ScalePoolAndWait(ctx context.Context, params *oamprovidertypes.Params[ScaleVars]) (*oamprovidertypes.Returns[FoundPool], error) {
	p, found, got, err := callerOf(ctx, params.RuntimeParams, "#ScalePoolAndWait").scale(ctx, params.Params)
	if err != nil {
		return nil, err
	}
	out := readPool(p, found)
	if !got.Failed {
		got = out.size()
	}
	return returns(params, got, out, nil)
}

// ReplaceVars are the parameters of #ReplaceMember and #ReplaceMemberAndWait.
type ReplaceVars struct {
	Named
	// Member is one by its name, or else Index is one by its number.
	Member string `json:"member,omitempty"`
	Index  *int32 `json:"index,omitempty"`
}

// Replaced is what #ReplaceMember and #ReplaceMemberAndWait return.
type Replaced struct {
	FoundPool
	// Member is the one that goes.
	Member string `json:"member"`
	// Gone says that nothing is left of it.
	Gone bool `json:"gone"`
}

type member struct {
	app   *v1beta1.Application
	spoke *v1beta1.SpokeCluster
}

// members are those of p that anything is left of.
func (c *caller) members(ctx context.Context, p *v1beta1.ClusterPool) (map[string]member, error) {
	of := map[string]string{v1beta1.LabelClusterPool: p.Name}
	var apps v1beta1.ApplicationList
	var spokes v1beta1.SpokeClusterList
	if err := c.list(ctx, v1beta1.ApplicationKind, p.Namespace, of, &apps); err != nil {
		return nil, err
	}
	if err := c.list(ctx, v1beta1.SpokeClusterKind, p.Namespace, of, &spokes); err != nil {
		return nil, err
	}
	out := map[string]member{}
	// The label alone could be put on anything.
	for i := range apps.Items {
		if a := &apps.Items[i]; metav1.IsControlledBy(a, p) {
			out[a.Name] = member{app: a}
		}
	}
	for i := range spokes.Items {
		if s := &spokes.Items[i]; metav1.IsControlledBy(s, p) {
			out[s.Name] = member{app: out[s.Name].app, spoke: s}
		}
	}
	return out, nil
}

func (m member) index() *int32 {
	if m.app != nil {
		if i := clusterpool.Index(m.app); i != nil {
			return i
		}
	}
	if m.spoke != nil {
		return clusterpool.Index(m.spoke)
	}
	return nil
}

// replace marks a member of v's pool to go, once: later looks of the step go by the name that was recorded, since the member
// that takes the place of one is given its number.
func (c *caller) replace(ctx context.Context, v ReplaceVars) (Replaced, outcome, error) {
	p, found, err := c.pool(ctx, v.Named)
	out := Replaced{FoundPool: readPool(p, found), Member: v.Member}
	switch {
	case err != nil:
		return out, outcome{}, err
	case !found:
		return out, missing(p), nil
	case (v.Member == "") == (v.Index == nil):
		return out, failed("give member or index, and not both"), nil
	}
	asked := []string{kindPool, p.Namespace, p.Name, v.Member}
	if v.Index != nil {
		asked = append(asked, strconv.Itoa(int(*v.Index)))
	}
	kept := c.recall(asked...)
	members, err := c.members(ctx, p)
	if err != nil {
		return out, outcome{}, err
	}
	if kept != "" {
		out.Member = kept
	} else if v.Index != nil {
		for name, m := range members {
			if i := m.index(); i != nil && *i == *v.Index {
				out.Member = name
			}
		}
		if out.Member == "" {
			return out, failed("ClusterPool %s has no member %d", p.Name, *v.Index), nil
		}
	}
	m, there := members[out.Member]
	switch {
	case !there && kept == "":
		return out, failed("ClusterPool %s has no member %s", p.Name, out.Member), nil
	case !there:
		out.Gone = true
		return out, outcome{Message: out.Member + " is gone"}, nil
	}
	if !clusterpool.Leaving(m.app, m.spoke) {
		kind := v1beta1.SpokeClusterKind
		if m.spoke == nil {
			kind = v1beta1.ApplicationKind
		}
		if err := c.may(ctx, kind, p.Namespace, out.Member); err != nil {
			return out, outcome{}, err
		}
		if err := clusterpool.Leave(ctx, c.Client, m.app, m.spoke); err != nil {
			return out, outcome{}, fmt.Errorf("%s: %w", c.do, err)
		}
	}
	c.keep(out.Member, asked...)
	return out, outcome{Message: out.Member + " is leaving"}, nil
}

// ReplaceMember has one member of a pool go, and another take its place.
func ReplaceMember(ctx context.Context, params *oamprovidertypes.Params[ReplaceVars]) (*oamprovidertypes.Returns[Replaced], error) {
	out, got, err := callerOf(ctx, params.RuntimeParams, "#ReplaceMember").replace(ctx, params.Params)
	return returns(params, got, out, err)
}

// ReplaceMemberAndWait is ReplaceMember, and then a wait until the member is gone and the pool has its size again.
func ReplaceMemberAndWait(ctx context.Context, params *oamprovidertypes.Params[ReplaceVars]) (*oamprovidertypes.Returns[Replaced], error) {
	out, got, err := callerOf(ctx, params.RuntimeParams, "#ReplaceMemberAndWait").replace(ctx, params.Params)
	if err != nil || got.Failed {
		return returns(params, got, out, err)
	}
	size := out.size()
	// The pool's status may be from before the member was picked.
	counted := slices.ContainsFunc(out.Members, func(m PoolMember) bool { return m.Name == out.Member })
	got.Message += "; " + size.Message
	got.Waiting = !out.Gone || counted || size.Waiting
	return returns(params, got, out, nil)
}
