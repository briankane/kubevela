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

package application

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	cuexregistry "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/registry"
	"github.com/oam-dev/kubevela/pkg/registry"

	"github.com/crossplane/crossplane-runtime/v2/pkg/event"
	"github.com/kubevela/kube-trigger/pkg/engine"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/apptemplate"
	"github.com/oam-dev/kubevela/pkg/apptrigger"
	"github.com/oam-dev/kubevela/pkg/crate"
	crateservice "github.com/oam-dev/kubevela/pkg/crate/service"
	"github.com/oam-dev/kubevela/pkg/registry/component"
	"github.com/oam-dev/kubevela/pkg/sources"
)

// NewTriggerOperator makes the operator that runs triggers' workflow actions
// (suspend, resume, terminate, restart-step, rollback). It is set by the
// binary, since the operator, pkg/workflow/operation, imports this package.
// Unset, those actions fail when they fire.
var NewTriggerOperator func(client.Client) apptrigger.WorkflowOperator

// statusFlushInterval batches the status writes the engine asks for, so a
// trigger firing often writes an Application's status at most this often.
const statusFlushInterval = time.Second

// appTriggers runs Applications' spec.triggers in kube-trigger's engine,
// which shares one watch per kind across every Application this controller
// reconciles. Under sharding each shard runs its own Applications' triggers.
type appTriggers struct {
	engine   *engine.Engine
	settings apptrigger.Settings
	cli      client.Client
	reader   client.Reader
	mapper   meta.RESTMapper
	operator apptrigger.WorkflowOperator
	// direct reads and writes past the cache, as the user a request's context
	// carries.
	direct client.Client
	// recorder reports each firing as an event on its Application.
	recorder event.Recorder

	mu      sync.Mutex
	pending map[types.NamespacedName]bool
	// resolved is what each Application's trigger properties last resolved to,
	// for the triggers whose properties hold expressions.
	resolved map[types.NamespacedName]apptrigger.Resolutions
}

func newAppTriggers(mgr ctrl.Manager, recorder event.Recorder) (*appTriggers, error) {
	cli, err := dynamic.NewForConfig(mgr.GetConfig())
	if err != nil {
		return nil, err
	}
	mapper := mgr.GetRESTMapper()
	t := &appTriggers{settings: apptrigger.DefaultSettings(), cli: mgr.GetClient(), reader: mgr.GetAPIReader(), mapper: mgr.GetRESTMapper(),
		recorder: recorder,
		pending:  map[types.NamespacedName]bool{},
		resolved: map[types.NamespacedName]apptrigger.Resolutions{}}
	if NewTriggerOperator != nil {
		t.operator = NewTriggerOperator(mgr.GetClient())
	}
	// Uncached: the manager's cache would watch every ConfigMap and Secret to
	// read the few a registry is stored in, once per poll.
	direct, err := client.New(mgr.GetConfig(), client.Options{Scheme: mgr.GetScheme(), Mapper: mapper})
	if err != nil {
		return nil, err
	}
	t.direct = direct
	t.settings.Sources = apptrigger.DefinitionSources{Client: direct}
	registry.RegisterAs[cuexregistry.Lister](apptrigger.RegistryLister{
		Registries: func(ctx context.Context, name string) (component.Registry, error) {
			return crate.ResolveRegistry(ctx, crate.NewStore(direct), name)
		},
		Crates: crateservice.NewService(crate.NewStore(direct)).ListVersions,
	})
	t.engine, err = engine.New(engine.Options{
		Clients:  func(context.Context, string) (dynamic.Interface, meta.RESTMapper, error) { return cli, mapper, nil },
		OnChange: t.markPending,
		OnFiring: t.firing,
	})
	if err != nil {
		return nil, err
	}
	if err := mgr.Add(t.engine); err != nil {
		return nil, err
	}
	return t, mgr.Add(t)
}

func (t *appTriggers) newAction(a v1beta1.ApplicationTriggerAction) (engine.Action, error) {
	return apptrigger.NewDefinitionAction(t.direct, &apptrigger.Operations{Reader: t.reader, Client: t.cli, Operator: t.operator}, a)
}

// firing reports one of a trigger's firings as an event on its Application.
func (t *appTriggers) firing(o engine.Owner, name string, f engine.Firing) {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: o.Namespace, Name: o.Name, UID: o.UID}}
	switch f.Result {
	case engine.ResultSucceeded:
		t.recorder.Event(app, event.Normal("TriggerFired", fmt.Sprintf("trigger %s fired", name)))
	case engine.ResultFailed:
		t.recorder.Event(app, event.Warning("TriggerFailed", fmt.Errorf("trigger %s: %s", name, f.Error)))
	default:
		t.recorder.Event(app, event.Normal("TriggerDropped", fmt.Sprintf("trigger %s dropped an event: %s", name, f.Error)))
	}
}

// syncWritten is sync for app as it is stored, and returns the `triggers`
// scope of its renders, nil where it has none. A template that cannot be
// rendered leaves what runs running; the reconcile goes on to say why.
func (t *appTriggers) syncWritten(ctx context.Context, app *v1beta1.Application) map[string]interface{} {
	made, err := t.expanded(ctx, app)
	if err != nil {
		klog.V(2).Infof("the triggers of Application %s/%s stay as they are, as its template cannot be rendered: %v", app.Namespace, app.Name, err)
		return nil
	}
	t.sync(made)
	app.Status.Triggers = made.Status.Triggers
	if len(made.Spec.Triggers) == 0 {
		return nil
	}
	return apptrigger.Scope(made)
}

// expanded is app with the triggers its template makes: app itself where it
// is made from none.
func (t *appTriggers) expanded(ctx context.Context, app *v1beta1.Application) (*v1beta1.Application, error) {
	if app.Spec.Template == nil {
		return app, nil
	}
	made := app.DeepCopy()
	return made, apptemplate.Expand(ctx, t.cli, made)
}

// sync hands app's triggers to the engine and sets their status on app. A
// changed status is also queued for the status writer, since not every
// reconcile writes status.
func (t *appTriggers) sync(app *v1beta1.Application) {
	s, err := t.settingsFor(context.Background(), app)
	if err != nil {
		// What runs keeps running until the kinds can be read.
		klog.Errorf("cannot read the trigger kinds for Application %s/%s: %v", app.Namespace, app.Name, err)
		return
	}
	b := apptrigger.Build(context.Background(), app, s, t.newAction, t.resolutions(app))
	owner := apptrigger.Owner(app)
	if err := t.engine.Sync(owner, b.Triggers); err != nil {
		klog.Errorf("cannot run the triggers of Application %s/%s: %v", app.Namespace, app.Name, err)
	}
	status := apptrigger.Status(app, t.engine.Status(owner), b)
	if !equality.Semantic.DeepEqual(app.Status.Triggers, status) {
		app.Status.Triggers = status
		t.markPending(owner)
	}
}

func (t *appTriggers) remove(key types.NamespacedName) {
	t.engine.Remove(apptrigger.OwnerFor(key, ""))
	t.mu.Lock()
	delete(t.resolved, key)
	t.mu.Unlock()
}

// settingsFor are the settings app's triggers run under: the kinds its
// namespace may watch.
func (t *appTriggers) settingsFor(ctx context.Context, app *v1beta1.Application) (apptrigger.Settings, error) {
	s := t.settings
	if t.cli == nil {
		return s, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	kinds, err := apptrigger.KindsIn(ctx, t.cli, t.mapper, app.Namespace)
	if err != nil {
		return s, err
	}
	s.Kinds = kinds
	return s, nil
}

// resolutions are app's trigger resolutions: one for each trigger whose
// properties hold an expression, waiting until resolve has answered them.
func (t *appTriggers) resolutions(app *v1beta1.Application) apptrigger.Resolutions {
	if !sources.ExpressionsEnabledFor(app.GetAnnotations()) {
		return nil
	}
	t.mu.Lock()
	have := t.resolved[types.NamespacedName{Namespace: app.Namespace, Name: app.Name}]
	t.mu.Unlock()
	out := apptrigger.Resolutions{}
	for _, at := range app.Spec.Triggers {
		if !sources.HoldsExpression(at.Source.Properties) {
			continue
		}
		if res, ok := have[at.Name]; ok {
			out[at.Name] = res
			continue
		}
		out[at.Name] = apptrigger.Resolution{Waiting: "waiting for its properties to resolve"}
	}
	return out
}

// resolve answers the expressions in app's trigger properties from af's
// sources and app's context, then syncs the triggers again if any changed. A
// trigger whose properties cannot resolve yet waits, saying why.
func (t *appTriggers) resolve(ctx context.Context, app *v1beta1.Application, af *appfile.Appfile) {
	if t.resolveProperties(ctx, app, af) {
		t.sync(app)
	}
}

// resolveProperties records what app's trigger properties resolve to, and
// reports whether that changed.
func (t *appTriggers) resolveProperties(ctx context.Context, app *v1beta1.Application, af *appfile.Appfile) bool {
	if !sources.ExpressionsEnabledFor(app.GetAnnotations()) {
		return false
	}
	refused := apptrigger.RefusedSourceReads(app, sources.RootReads)
	key := types.NamespacedName{Namespace: app.Namespace, Name: app.Name}
	t.mu.Lock()
	had := t.resolved[key]
	t.mu.Unlock()
	out := apptrigger.Resolutions{}
	for _, at := range app.Spec.Triggers {
		if !sources.HoldsExpression(at.Source.Properties) {
			continue
		}
		res := resolveTrigger(ctx, af, at, refused[at.Name])
		// A source that fails for a while leaves a running trigger as it was,
		// so it keeps what it found and fires on the next change.
		if prev, ok := had[at.Name]; ok && res.Waiting != "" && refused[at.Name] == "" &&
			prev.Properties != nil && bytes.Equal(prev.For, res.For) {
			klog.V(2).Infof("trigger %s of Application %s keeps its last properties: %s", at.Name, key, res.Waiting)
			res = prev
		}
		out[at.Name] = res
	}
	t.mu.Lock()
	changed := !equality.Semantic.DeepEqual(t.resolved[key], out)
	if len(out) == 0 {
		delete(t.resolved, key)
	} else {
		t.resolved[key] = out
	}
	t.mu.Unlock()
	return changed
}

func resolveTrigger(ctx context.Context, af *appfile.Appfile, at v1beta1.ApplicationTrigger, refused string) apptrigger.Resolution {
	res := apptrigger.Resolution{For: at.Source.Properties.Raw}
	if refused != "" {
		res.Waiting = refused
		return res
	}
	var props interface{}
	if err := json.Unmarshal(at.Source.Properties.Raw, &props); err != nil {
		res.Waiting = err.Error()
		return res
	}
	data := appfile.GenerateContextDataFromAppFile(af, "")
	data.Ctx = ctx
	resolved, err := sources.ResolveSourceExpressions(appfile.NewBasicContext(data, nil), props, sources.SurfaceTrigger)
	if err != nil {
		res.Waiting = "waiting for its properties to resolve: " + err.Error()
		return res
	}
	raw, err := json.Marshal(resolved)
	if err != nil {
		res.Waiting = err.Error()
		return res
	}
	res.Properties = &runtime.RawExtension{Raw: raw}
	return res
}

func (t *appTriggers) markPending(o engine.Owner) {
	if o.Kind != apptrigger.OwnerKind {
		return
	}
	t.mu.Lock()
	t.pending[types.NamespacedName{Namespace: o.Namespace, Name: o.Name}] = true
	t.mu.Unlock()
}

// Start writes the status of each Application whose triggers changed, until
// ctx ends. It is a controller-runtime Runnable.
func (t *appTriggers) Start(ctx context.Context) error {
	tick := time.NewTicker(statusFlushInterval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
			t.mu.Lock()
			keys := t.pending
			t.pending = map[types.NamespacedName]bool{}
			t.mu.Unlock()
			for key := range keys {
				if err := t.writeStatus(ctx, key); err != nil {
					klog.Errorf("cannot write the trigger status of Application %s: %v", key, err)
				}
			}
		}
	}
}

// NeedLeaderElection writes status on the leader only, beside the engine.
func (t *appTriggers) NeedLeaderElection() bool { return true }

// writeStatus patches status.triggers alone, leaving the rest of the status
// to the reconcile.
func (t *appTriggers) writeStatus(ctx context.Context, key types.NamespacedName) error {
	app := &v1beta1.Application{}
	if err := t.cli.Get(ctx, key, app); err != nil {
		return client.IgnoreNotFound(err)
	}
	app, err := t.expanded(ctx, app)
	if err != nil {
		return nil //nolint:nilerr // the reconcile reports it, and the triggers' status is written once it renders
	}
	s, err := t.settingsFor(ctx, app)
	if err != nil {
		return err
	}
	b := apptrigger.Build(ctx, app, s, t.newAction, t.resolutions(app))
	status := apptrigger.Status(app, t.engine.Status(apptrigger.Owner(app)), b)
	if equality.Semantic.DeepEqual(app.Status.Triggers, status) {
		return nil
	}
	patch, err := json.Marshal(map[string]interface{}{"status": map[string]interface{}{"triggers": status}})
	if err != nil {
		return err
	}
	return t.cli.Status().Patch(ctx, app, client.RawPatch(types.MergePatchType, patch))
}
