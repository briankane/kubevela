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

package apptrigger

import (
	"context"
	_ "embed" // for the package's CUE
	"encoding/json"
	"fmt"

	"github.com/kubevela/kube-trigger/pkg/engine"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/kubevela/pkg/cue/cuex/providers/base64"
	cueext "github.com/kubevela/pkg/cue/cuex/providers/cue"
	"github.com/kubevela/pkg/cue/cuex/providers/kube"
	cuexutil "github.com/kubevela/pkg/cue/cuex/providers/util"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/kubevela/pkg/multicluster"
	velaruntime "github.com/kubevela/pkg/util/runtime"
	"github.com/kubevela/pkg/util/singleton"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
	"sigs.k8s.io/controller-runtime/pkg/client"

	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/guardedhttp"
)

// actionFieldOwner owns what an action applies.
const actionFieldOwner = "vela-trigger"

// maxActionList is the most objects one #List returns.
const maxActionList = 1000

// ActionPackages are the packages an action's template can import. Adding one
// widens what every ActionDefinition can do for an Application.
func ActionPackages() []cuexruntime.Package {
	return []cuexruntime.Package{
		actionKubePackage,
		actionApplicationPackage,
		actionNotifyPackage,
		guardedhttp.Package,
		base64.Package,
		cueext.Package,
		cuexutil.Package,
	}
}

// ActionCompiler is the compiler an action's template runs with: the
// built-in packages above, and the Packages in vela-system as the workflow
// compiler loads them. A Package's provider is called by vela-core, so the
// Application's identity and namespace hold for vela/kube calls only.
var ActionCompiler = singleton.NewSingleton[*cuex.Compiler](func() *cuex.Compiler {
	return newActionCompiler(nil)
})

// newActionCompiler builds ActionCompiler; dyn lists the Packages, nil for
// the process's client.
func newActionCompiler(dyn dynamic.Interface) *cuex.Compiler {
	compiler := cuex.NewCompilerWithInternalPackages(ActionPackages()...)
	velacuex.LoadExternalPackages(compiler, "trigger action compiler", dyn)
	return compiler
}

//go:embed action_kube.cue
var actionKubeTemplate string

var actionKubePackage = velaruntime.Must(cuexruntime.NewInternalPackage(kube.ProviderName, actionKubeTemplate,
	map[string]cuexruntime.ProviderFn{
		"apply": cuexruntime.GenericProviderFn[kube.ResourceParams, kube.ResourceReturns](actionApply),
		"get":   cuexruntime.GenericProviderFn[kube.ResourceParams, kube.ResourceReturns](actionGet),
		"list":  cuexruntime.GenericProviderFn[kube.ListParams, kube.ListReturns](actionList),
		"patch": cuexruntime.GenericProviderFn[kube.PatchParams, kube.ResourceReturns](actionPatch),
	}))

// actionScope is what a running action's vela/kube calls are held to, and
// the Application its vela/application calls act on.
type actionScope struct {
	client    client.Client
	namespace string
	owner     engine.Owner
	ops       *Operations
	// timestamp is the firing event's.
	timestamp string
}

type actionScopeKey struct{}

func withActionScope(ctx context.Context, s actionScope) context.Context {
	return context.WithValue(ctx, actionScopeKey{}, s)
}

// scoped returns the client a call on obj goes through, having set obj's
// namespace to the Application's, or refuses the call.
func scoped(ctx context.Context, cluster string, obj *unstructured.Unstructured) (client.Client, error) {
	s, ok := ctx.Value(actionScopeKey{}).(actionScope)
	if !ok {
		return nil, fmt.Errorf("vela/kube runs in a trigger's action only")
	}
	if obj == nil {
		return nil, fmt.Errorf("name the resource")
	}
	if !multicluster.IsLocal(cluster) {
		return nil, fmt.Errorf("a trigger's action reaches the hub only, not cluster %s", cluster)
	}
	namespaced, err := s.client.IsObjectNamespaced(obj)
	if err != nil {
		return nil, err
	}
	if !namespaced {
		return nil, fmt.Errorf("a trigger's action reaches the Application's own namespace only, and %s is cluster-scoped", obj.GetKind())
	}
	switch obj.GetNamespace() {
	case "":
		obj.SetNamespace(s.namespace)
	case s.namespace:
	default:
		return nil, fmt.Errorf("a trigger's action reaches the Application's own namespace (%s) only, not %s", s.namespace, obj.GetNamespace())
	}
	return s.client, nil
}

func actionApply(ctx context.Context, p *kube.ResourceParams) (*kube.ResourceReturns, error) {
	obj := p.Params.Resource
	cli, err := scoped(ctx, p.Params.Cluster, obj)
	if err != nil {
		return nil, err
	}
	if err := cli.Apply(ctx, client.ApplyConfigurationFromUnstructured(obj), client.FieldOwner(actionFieldOwner), client.ForceOwnership); err != nil {
		return nil, err
	}
	return &kube.ResourceReturns{Returns: obj}, nil
}

func actionGet(ctx context.Context, p *kube.ResourceParams) (*kube.ResourceReturns, error) {
	obj := p.Params.Resource
	cli, err := scoped(ctx, p.Params.Cluster, obj)
	if err != nil {
		return nil, err
	}
	if err := cli.Get(ctx, client.ObjectKeyFromObject(obj), obj); err != nil {
		return nil, err
	}
	return &kube.ResourceReturns{Returns: obj}, nil
}

func actionList(ctx context.Context, p *kube.ListParams) (*kube.ListReturns, error) {
	obj := p.Params.Resource
	if f := p.Params.Filter; f != nil && obj != nil {
		obj.SetNamespace(f.Namespace)
	}
	cli, err := scoped(ctx, p.Params.Cluster, obj)
	if err != nil {
		return nil, err
	}
	opts := []client.ListOption{client.InNamespace(obj.GetNamespace()), client.Limit(maxActionList)}
	if f := p.Params.Filter; f != nil && len(f.MatchingLabels) > 0 {
		opts = append(opts, client.MatchingLabels(f.MatchingLabels))
	}
	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(obj.GroupVersionKind())
	if err := cli.List(ctx, list, opts...); err != nil {
		return nil, err
	}
	if list.GetContinue() != "" {
		return nil, fmt.Errorf("more than %d %s objects: narrow it with matchingLabels", maxActionList, obj.GetKind())
	}
	return &kube.ListReturns{Returns: list}, nil
}

func actionPatch(ctx context.Context, p *kube.PatchParams) (*kube.ResourceReturns, error) {
	obj := p.Params.Resource
	cli, err := scoped(ctx, p.Params.Cluster, obj)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(p.Params.Patch.Data)
	if err != nil {
		return nil, err
	}
	typ := types.MergePatchType
	switch p.Params.Patch.Type {
	case "strategic":
		typ = types.StrategicMergePatchType
	case "json":
		typ = types.JSONPatchType
	}
	if err := cli.Patch(ctx, obj, client.RawPatch(typ, data)); err != nil {
		return nil, err
	}
	return &kube.ResourceReturns{Returns: obj}, nil
}
