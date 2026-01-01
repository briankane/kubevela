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

package views

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/validation/field"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access/calls"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/appfile/dryrun"
	"github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/application"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/guardedhttp"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/velaconfig"
	velaconfigreader "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/velaconfig/reader"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
	appwebhook "github.com/oam-dev/kubevela/pkg/webhook/core.oam.dev/v1beta1/application"
)

// Renderer renders Applications as their project, with the controller's rendering code.
type Renderer struct {
	Client client.Client
	Config *rest.Config
}

var renderResource = schema.GroupResource{Group: views.GroupName, Resource: "renders"}

// Render renders r's Application in ns: admitted as the controller's webhook would admit it, then rendered with
// the project's context and its definitions' homes making the calls, and no call that writes.
func (rr *Renderer) Render(ctx context.Context, ns string, r *views.Render) (*views.Render, error) {
	app := &v1beta1.Application{}
	if len(r.Spec.Raw) == 0 {
		return nil, apierrors.NewBadRequest("spec is the spec of the Application to render")
	}
	if err := json.Unmarshal(r.Spec.Raw, &app.Spec); err != nil {
		return nil, apierrors.NewBadRequest("spec is not an Application's spec: " + err.Error())
	}
	app.Namespace, app.Name = ns, r.Name
	app.Labels, app.Annotations = r.Labels, r.Annotations
	if app.Name == "" {
		app.Name = "render"
	}
	h := &appwebhook.ValidatingHandler{Client: rr.Client, APIReader: rr.Client, Live: rr.Client}
	app, errs := h.ExpandTemplate(hub(ctx), app)
	if len(errs) > 0 {
		if slices.ContainsFunc(errs, func(e *field.Error) bool { return e.Type != field.ErrorTypeForbidden }) {
			return nil, apierrors.NewBadRequest("render: " + errs.ToAggregate().Error())
		}
		return nil, apierrors.NewForbidden(renderResource, app.Name, errs.ToAggregate())
	}
	as := h.ValidateAccess(hub(ctx), app)
	if len(as.Errs) > 0 {
		return nil, apierrors.NewForbidden(renderResource, app.Name, as.Errs.ToAggregate())
	}
	// A Config is read for the project, held to what is shared with it: a read for nobody is the hub's own.
	rctx := velaconfig.WithConsumerNamespace(renderscope.WithAppNamespace(hub(ctx), ns), ns)
	if m, err := tenancy.Lookup(rctx, rr.Client, ns); err == nil && m.IsProject() {
		rctx = tenancyctx.With(rctx, m.Info())
	}
	rctx = calls.ReadOnly(rctx)
	comps, policies, err := dryrun.NewDryRunOption(as.Client(), rr.Config, nil, false).ExecuteDryRun(rctx, app)
	if err != nil {
		if strings.Contains(err.Error(), "may not") || strings.Contains(err.Error(), "writes nothing") {
			return nil, apierrors.NewForbidden(renderResource, app.Name, err)
		}
		return nil, apierrors.NewBadRequest("render: " + err.Error())
	}
	out := r.DeepCopyObject().(*views.Render)
	out.Namespace = ns
	out.Name = app.Name
	out.APIVersion, out.Kind = views.SchemeGroupVersion.String(), "Render"
	out.Status = views.RenderStatus{Warnings: as.Warnings}
	add := func(component, from string, u *unstructured.Unstructured) {
		if u != nil {
			out.Status.Objects = append(out.Status.Objects, views.RenderedObject{Component: component, From: from, Object: runtime.RawExtension{Object: u}})
		}
	}
	for _, c := range comps {
		add(c.Name, "output", c.ComponentOutput)
		for _, o := range c.ComponentOutputsAndTraits {
			add(c.Name, "outputs or trait", o)
		}
	}
	for _, p := range policies {
		add("", "policy", p)
	}
	if out.Status.Compositions, err = rr.compositions(rctx, as.Client(), app); err != nil {
		return nil, err
	}
	return out, nil
}

// planTimeout is how long the APIs a render's compositions read may take between them, within an API request's own.
const planTimeout = 30 * time.Second

// compositions is what app's compositions would do, none when it has and had none. cli reads what the project is told
// of; the ResourceTrackers, and the Configs its calls name, are read as the hub, as on a reconcile.
func (rr *Renderer) compositions(ctx context.Context, cli client.Client, app *v1beta1.Application) ([]views.CompositionPlan, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableCompositions) {
		dctx := oamutil.SetNamespaceInCtx(ctx, app.Namespace)
		for _, c := range app.Spec.Components {
			tmpl, err := appfile.LoadTemplate(dctx, cli, c.Type, types.TypeComponentDefinition, app.Annotations)
			if err == nil && tmpl.CapabilityCategory == types.CompositionCategory {
				return nil, apierrors.NewBadRequest("render: component " + c.Name + ": compositions need the EnableCompositions feature gate")
			}
		}
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, planTimeout)
	defer cancel()
	// A plan holds its writes back itself, and needs calls a read-only render refuses: vela/http's one function both reads and writes.
	ctx = guardedhttp.WithCredentialResolver(calls.Planning(ctx), velaconfigreader.Credentials{Client: rr.Client})
	plans, err := application.PlanApplication(ctx, cli, app, nil, application.PlanOptions{Trackers: rr.Client})
	if err != nil {
		return nil, apierrors.NewBadRequest("render: " + err.Error())
	}
	out := make([]views.CompositionPlan, 0, len(plans))
	for _, p := range plans {
		v := views.CompositionPlan{Component: p.Component, Cluster: p.Cluster, Waiting: p.Plan.Waiting, Errors: p.Plan.Errors}
		for _, c := range p.Plan.Changes {
			change := views.PlannedChange{Path: c.Path, Cluster: c.Cluster, Type: c.Type, Action: c.Action, Fields: c.Fields}
			for _, call := range c.Calls {
				change.Calls = append(change.Calls, views.PlannedCall{Method: call.Method, URL: call.URL})
			}
			v.Changes = append(v.Changes, change)
		}
		for _, m := range p.Plan.Migrations {
			v.Migrations = append(v.Migrations, views.PlannedMigration(m))
		}
		for _, r := range p.Plan.Removals {
			v.Removals = append(v.Removals, views.PlannedRemoval(r))
		}
		out = append(out, v)
	}
	return out, nil
}
