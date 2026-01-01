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

// Package fleet has what a workflow step reads of the Platform's clusters, blueprints, pools and rollouts, and does to them.
package fleet

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	wfcontext "github.com/kubevela/workflow/pkg/context"
	"github.com/kubevela/workflow/pkg/cue/model"
	wferrors "github.com/kubevela/workflow/pkg/errors"
	providertypes "github.com/kubevela/workflow/pkg/providers/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// ProviderName is the name the package is imported by, after "vela/".
const ProviderName = "fleet"

const (
	kindPool              = "ClusterPool"
	kindRollout           = "ClusterRollout"
	kindBlueprint         = "ClusterBlueprint"
	kindBlueprintRevision = "ClusterBlueprintRevision"
)

// maxListed is how many a list may have. A short list would read as the whole of it, so a longer one is refused.
const maxListed = 500

// Named names something of the fleet.
type Named struct {
	Name string `json:"name"`
	// Namespace is the running workflow's own where it is empty.
	Namespace string `json:"namespace,omitempty"`
}

// Listed picks some of the fleet.
type Listed struct {
	Namespace string            `json:"namespace,omitempty"`
	Labels    map[string]string `json:"labels,omitempty"`
}

type outcome = oamprovidertypes.Outcome

func failed(format string, args ...any) outcome {
	return outcome{Failed: true, Message: fmt.Sprintf(format, args...)}
}

// caller is the running step, as KubeVela knows it rather than as it says.
type caller struct {
	client.Client
	do string
	// name and namespace are the running workflow's.
	name, namespace string
	step, session   string
	memory          wfcontext.Context
}

// kept is where the step has the name that it settled on for what it asked, by those words. A call's own field label would
// not do, since calls in a loop share it.
func (c *caller) kept(asked ...string) []string {
	sum := sha256.Sum256([]byte(strings.Join(asked, "\n")))
	return []string{c.session, "fleet", hex.EncodeToString(sum[:8])}
}

// recall is the name that keep kept for the same words at an earlier look of the step, or "".
func (c *caller) recall(asked ...string) string {
	if c.memory == nil || c.session == "" {
		return ""
	}
	return c.memory.GetMutableValue(c.kept(asked...)...)
}

func (c *caller) keep(name string, asked ...string) {
	if c.memory != nil && c.session != "" {
		c.memory.SetMutableValue(name, c.kept(asked...)...)
	}
}

func callerOf(ctx context.Context, params oamprovidertypes.RuntimeParams, do string) *caller {
	c := &caller{Client: params.KubeClient, do: "vela/fleet." + do}
	rt := providertypes.RuntimeParamsFrom(ctx)
	if p := rt.ProcessContext; p != nil {
		c.name, _ = p.GetData(model.ContextName).(string)
		c.namespace, _ = p.GetData(model.ContextNamespace).(string)
		c.step, _ = p.GetData(model.ContextStepName).(string)
		c.session, _ = p.GetData(model.ContextStepSessionID).(string)
	}
	c.memory = rt.WorkflowContext
	return c
}

// in is the namespace a call is for.
func (c *caller) in(given string) (string, error) {
	if given == "" {
		given = c.namespace
	}
	if given == "" {
		return "", fmt.Errorf("%s: namespace is required outside a workflow", c.do)
	}
	return given, nil
}

func target(cli client.Client, kind, namespace, name string) renderscope.Target {
	u := &unstructured.Unstructured{}
	u.SetGroupVersionKind(v1beta1.SchemeGroupVersion.WithKind(kind))
	u.SetNamespace(namespace)
	u.SetName(name)
	if name == "" {
		return renderscope.ListTargetOf(cli, "", u, namespace)
	}
	return renderscope.TargetOf(cli, "", u)
}

// get reads o, and says whether it is there.
func (c *caller) get(ctx context.Context, kind, namespace, name string, o client.Object) (bool, error) {
	if name == "" {
		return false, fmt.Errorf("%s: name is required", c.do)
	}
	if err := renderscope.CheckRead(ctx, target(c, kind, namespace, name)); err != nil {
		return false, err
	}
	err := c.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, o)
	if client.IgnoreNotFound(err) != nil {
		return false, fmt.Errorf("%s: %w", c.do, err)
	}
	return err == nil, nil
}

func (c *caller) list(ctx context.Context, kind, namespace string, labels map[string]string, list client.ObjectList) error {
	if err := renderscope.CheckRead(ctx, target(c, kind, namespace, "")); err != nil {
		return err
	}
	if err := c.List(ctx, list, client.InNamespace(namespace), client.MatchingLabels(labels)); err != nil {
		return fmt.Errorf("%s: %w", c.do, err)
	}
	return nil
}

// may checks that a write has somebody to answer for it. KubeVela itself may change any cluster, so a step that acts as
// nobody else would lend that to whoever wrote its properties.
func (c *caller) may(ctx context.Context, kind, namespace, name string) error {
	if _, ok := auth.NamedUserFrom(ctx); !ok {
		return fmt.Errorf("%s works only where the workflow's steps act as somebody: in an Operation, or with Applications authenticated", c.do)
	}
	return renderscope.CheckWrite(ctx, target(c, kind, namespace, name))
}

func tooMany(do string, n int) error {
	if n > maxListed {
		return fmt.Errorf("%s: there are %d, and at most %d are listed: pick fewer by their labels", do, n, maxListed)
	}
	return nil
}

// returns is what a call returns, unless got ends the step or has it wait. The calls after it do not run then.
func returns[T, U any](params *oamprovidertypes.Params[T], got outcome, out U, err error) (*oamprovidertypes.Returns[U], error) {
	if _, err := oamprovidertypes.Conclude(params, got, err); err != nil {
		return nil, err
	}
	switch {
	case got.Failed:
		return nil, wferrors.GenericActionError(wferrors.ActionTerminate)
	case got.Waiting:
		return nil, wferrors.GenericActionError(wferrors.ActionWait)
	}
	return &oamprovidertypes.Returns[U]{Returns: out}, nil
}

type call[T, U any] func(ctx context.Context, params *oamprovidertypes.Params[T]) (*oamprovidertypes.Returns[U], error)

// provided is fn as the compiler calls it, for definitions installed in vela-system only.
func provided[T, U any](do string, fn call[T, U]) cuexruntime.ProviderFn {
	return oamprovidertypes.GenericProviderFn[T, oamprovidertypes.Returns[U]](func(ctx context.Context, params *oamprovidertypes.Params[T]) (*oamprovidertypes.Returns[U], error) {
		if err := renderscope.RequirePlatform(ctx, "vela/fleet."+do); err != nil {
			return nil, err
		}
		return fn(ctx, params)
	})
}

//go:embed fleet.cue
var template string

// GetTemplate returns the CUE of the package.
func GetTemplate() string { return template }

// GetProviders returns its functions.
func GetProviders() map[string]cuexruntime.ProviderFn {
	return map[string]cuexruntime.ProviderFn{
		"get-cluster":             provided("#GetCluster", GetCluster),
		"list-clusters":           provided("#ListClusters", ListClusters),
		"cluster-data":            provided("#ClusterData", ReadClusterData),
		"get-blueprint":           provided("#GetBlueprint", GetBlueprint),
		"current-rollout":         provided("#CurrentRollout", CurrentRollout),
		"select-clusters":         provided("#SelectClusters", SelectClusters),
		"move-clusters":           provided("#MoveClusters", MoveClusters),
		"wait-clusters":           provided("#WaitClusters", WaitClusters),
		"roll-clusters":           provided("#RollClusters", RollClusters),
		"undo-rollout":            provided("#UndoRollout", UndoRollout),
		"start-rollout":           provided("#StartRollout", StartRollout),
		"get-rollout":             provided("#GetRollout", GetRollout),
		"wait-rollout":            provided("#WaitRollout", WaitRollout),
		"run-rollout":             provided("#RunRollout", RunRollout),
		"get-pool":                provided("#GetPool", GetPool),
		"list-pools":              provided("#ListPools", ListPools),
		"scale-pool":              provided("#ScalePool", ScalePool),
		"replace-member":          provided("#ReplaceMember", ReplaceMember),
		"wait-pool":               provided("#WaitPool", WaitPool),
		"scale-pool-and-wait":     provided("#ScalePoolAndWait", ScalePoolAndWait),
		"replace-member-and-wait": provided("#ReplaceMemberAndWait", ReplaceMemberAndWait),
	}
}
