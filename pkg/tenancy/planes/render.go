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

// Package planes renders what a TenantPlane sets up in one place and judges its health (KEP-2.36, Blueprints). Nothing
// here is stored as an Application: the Tenant applies and tracks what comes out.
package planes

import (
	"context"
	"errors"
	"fmt"

	"cuelang.org/go/cue"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	pkgmulticluster "github.com/kubevela/pkg/multicluster"
	"github.com/kubevela/workflow/pkg/cue/model/sets"
	"github.com/kubevela/workflow/pkg/cue/process"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	"github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
)

// Place is where a plane is set up, and whose it is there.
type Place struct {
	Cluster   string
	Namespace string
	// Elsewhere lets an object that names a namespace go there. Without it everything goes to Namespace.
	Elsewhere bool
	Info      tenancyctx.Info
}

func (p Place) String() string { return p.Cluster + "/" + p.Namespace }

// Component is one component as rendered for a place.
type Component struct {
	Name      string
	DependsOn []string
	// Objects are its workload, unless a trait manages that, then its traits'.
	Objects []*unstructured.Unstructured

	comp  *appfile.Component
	place Place
}

// rendererLabels name an Application on what the renderer makes, where there is none and the owner is the Tenant, and the
// definition it came from, which a Tenant's people may be let read an object without being told of.
var rendererLabels = []string{oam.LabelAppName, oam.LabelAppNamespace, oam.LabelAppRevision, oam.LabelAppRevisionHash, oam.WorkloadTypeLabel, oam.TraitTypeLabel}

// Render renders components, their expressions already resolved, for place. ctx carries the identity of home, the
// namespace the plane lives in.
func Render(ctx context.Context, cli client.Client, home, plane string, place Place, components []common.ApplicationComponent) ([]Component, error) {
	ctx = util.SetNamespaceInCtx(tenancyctx.With(ctx, place.Info), home)
	ctx = renderscope.WithPlacements(renderscope.WithAppNamespace(ctx, home), map[string][]string{place.Cluster: {place.Namespace}})
	ctx = pkgmulticluster.WithCluster(ctx, pkgmulticluster.Local)
	// The renderer's input is an Application. This one is never stored.
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: home, Name: plane}, Spec: v1beta1.ApplicationSpec{Components: components}}
	af, err := appfile.NewApplicationParser(cli).GenerateAppFileFromApp(ctx, app)
	if err != nil {
		return nil, err
	}
	version := multicluster.GetVersionInfoFromObject(ctx, cli, place.Cluster)
	out := make([]Component, 0, len(af.ParsedComponents))
	for i, comp := range af.ParsedComponents {
		var data velaprocess.ContextData
		manifest, err := af.GenerateComponentManifest(comp, func(d *velaprocess.ContextData) {
			d.Ctx = ctx
			d.Namespace, d.Cluster, d.ClusterVersion = place.Namespace, place.Cluster, version
			data = *d
		})
		if err != nil {
			return nil, fmt.Errorf("component %s: %w", comp.Name, err)
		}
		af.Namespace = place.Namespace // where an object that names none goes
		err = af.SetOAMContract(manifest)
		af.Namespace = home
		if err != nil {
			return nil, fmt.Errorf("component %s: %w", comp.Name, err)
		}
		if err := settle(comp, data); err != nil {
			return nil, fmt.Errorf("component %s: %w", comp.Name, err)
		}
		rendered := Component{Name: comp.Name, DependsOn: components[i].DependsOn, comp: comp, place: place}
		for _, t := range comp.Traits {
			comp.SkipApplyWorkload = comp.SkipApplyWorkload || t.FullTemplate.TraitDefinition.Spec.ManageWorkload
		}
		objects := manifest.ComponentOutputsAndTraits
		if !comp.SkipApplyWorkload && manifest.ComponentOutput != nil {
			objects = append([]*unstructured.Unstructured{manifest.ComponentOutput}, objects...)
		}
		for _, o := range objects {
			oam.SetClusterIfEmpty(o, place.Cluster)
			if !place.Elsewhere && (o.GetKind() != "Namespace" || o.GetAPIVersion() != "v1") {
				o.SetNamespace(place.Namespace)
			}
			util.RemoveLabels(o, rendererLabels)
			rendered.Objects = append(rendered.Objects, o)
		}
		out = append(out, rendered)
	}
	return out, nil
}

// settle keeps of comp's render only what its health is judged by. Whoever renders holds the component for as long as it is
// set up, and the CUE it was made with is many times the size of what came out.
func settle(comp *appfile.Component, data velaprocess.ContextData) error {
	base, others := comp.Ctx.Output()
	data.Ctx = context.Background()
	kept := appfile.NewBasicContext(data, nil)
	kept.PushData(velaprocess.ContextComponentName, comp.Name)
	kept.PushData(velaprocess.ContextComponentType, comp.Type)
	if base != nil {
		o, err := base.Unstructured()
		if err != nil {
			return err
		}
		if err := kept.SetBase(output{object: o}); err != nil {
			return err
		}
	}
	for _, a := range others {
		o, err := a.Ins.Unstructured()
		if err != nil {
			return err
		}
		if err := kept.AppendAuxiliaries(process.Auxiliary{Ins: output{object: o}, Type: a.Type, Name: a.Name}); err != nil {
			return err
		}
	}
	comp.Ctx = kept
	return nil
}

// output is a rendered object with nothing of the CUE it came from.
type output struct{ object *unstructured.Unstructured }

var errSettled = errors.New("the CUE this was rendered with is not kept")

// Unstructured implements model.Instance.
func (o output) Unstructured() (*unstructured.Unstructured, error) { return o.object.DeepCopy(), nil }

// IsBase implements model.Instance.
func (o output) IsBase() bool { return true }

// Value implements model.Instance.
func (o output) Value() cue.Value { return cue.Value{} }

// String implements model.Instance.
func (o output) String() (string, error) { return "", errSettled }

// Compile implements model.Instance.
func (o output) Compile() ([]byte, error) { return nil, errSettled }

// Unify implements model.Instance.
func (o output) Unify(cue.Value, ...sets.UnifyOption) error { return errSettled }

// Health judges the component from what is running, as its definitions do. The message says what it waits for.
func (c Component) Health(ctx context.Context, cli client.Client) (bool, string, error) {
	ctx = pkgmulticluster.WithCluster(ctx, c.place.Cluster)
	forced := c.place.Namespace
	if c.place.Elsewhere {
		forced = ""
	}
	accessor := util.NewApplicationResourceNamespaceAccessor(c.place.Namespace, forced)
	c.comp.Ctx.SetCtx(ctx)
	message := ""
	if !c.comp.SkipApplyWorkload {
		values, err := c.comp.GetTemplateContext(c.comp.Ctx, cli, accessor)
		if err != nil {
			return false, "", err
		}
		res, err := c.comp.EvalStatus(values)
		if err != nil || res == nil || !res.Healthy {
			if res != nil {
				message = res.Message
			}
			return false, message, err
		}
		message = res.Message
	}
	for _, t := range c.comp.Traits {
		values, err := t.GetTemplateContext(c.comp.Ctx, cli, accessor)
		if err != nil {
			return false, "", fmt.Errorf("trait %s: %w", t.Name, err)
		}
		res, err := t.EvalStatus(values)
		if err != nil {
			return false, "", fmt.Errorf("trait %s: %w", t.Name, err)
		}
		if res != nil && !res.Healthy {
			return false, res.Message, nil
		}
	}
	return true, message, nil
}
