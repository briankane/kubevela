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

package cuetest

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"cuelang.org/go/cue"
	"github.com/kubevela/kube-trigger/pkg/engine"
	rwtypes "github.com/kubevela/kube-trigger/pkg/source/builtin/k8sresourcewatcher/types"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	k8sschema "k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/apptrigger"
)

// TriggerInput is what a #Trigger case runs: one trigger of an Application
// over one event.
type TriggerInput struct {
	App     *v1beta1.Application
	Trigger string
	// Properties replace the trigger's source properties.
	Properties map[string]any
	// Kinds a resource-watcher may watch; nil is apptrigger's default.
	Kinds          []k8sschema.GroupVersionKind
	KeepSecretData bool
	Event          engine.Input
}

func triggerCase(file, name string, v cue.Value, fileAttrs []cue.Attribute) (*Case, error) {
	in := &TriggerInput{App: &v1beta1.Application{}}
	ref, _ := v.LookupPath(cue.ParsePath("application")).String()
	inline := v.LookupPath(cue.ParsePath("app"))
	switch {
	case ref != "" && inline.Exists():
		return nil, fmt.Errorf("give application or app, not both")
	case ref != "":
		//nolint:gosec // the Application file is the one the test file names
		if !filepath.IsAbs(ref) {
			ref = filepath.Join(filepath.Dir(file), ref)
		}
		raw, err := os.ReadFile(ref)
		if err != nil {
			return nil, fmt.Errorf("application: %w", err)
		}
		if err := yaml.UnmarshalStrict(raw, in.App); err != nil {
			return nil, fmt.Errorf("application %s: %w", ref, err)
		}
	case inline.Exists():
		raw, err := inline.MarshalJSON()
		if err != nil {
			return nil, fmt.Errorf("app: %w", err)
		}
		if err := yaml.UnmarshalStrict(raw, in.App); err != nil {
			return nil, fmt.Errorf("app: %w", err)
		}
	default:
		return nil, fmt.Errorf("give the Application: application, its file, or app, inline")
	}
	var err error
	if in.Trigger, err = v.LookupPath(cue.ParsePath("trigger")).String(); err != nil {
		return nil, fmt.Errorf("trigger: %w", err)
	}
	if !hasTrigger(in.App, in.Trigger) {
		return nil, fmt.Errorf("trigger: Application %s has no trigger %q", in.App.Name, in.Trigger)
	}
	if p := v.LookupPath(cue.ParsePath("properties")); p.Exists() {
		if err := p.Decode(&in.Properties); err != nil {
			return nil, fmt.Errorf("properties: %w", err)
		}
	}
	if k := v.LookupPath(cue.ParsePath("kinds")); k.Exists() {
		var kinds []string
		if err := k.Decode(&kinds); err != nil {
			return nil, fmt.Errorf("kinds: %w", err)
		}
		for _, s := range kinds {
			i := strings.LastIndex(s, "/")
			if i <= 0 {
				return nil, fmt.Errorf("kinds: %q is not <apiVersion>/<kind>", s)
			}
			in.Kinds = append(in.Kinds, k8sschema.FromAPIVersionAndKind(s[:i], s[i+1:]))
		}
	}
	if k := v.LookupPath(cue.ParsePath("keepSecretData")); k.Exists() {
		if err := k.Decode(&in.KeepSecretData); err != nil {
			return nil, fmt.Errorf("keepSecretData: %w", err)
		}
	}
	if in.Event, err = triggerEvent(v.LookupPath(cue.ParsePath("event"))); err != nil {
		return nil, fmt.Errorf("event: %w", err)
	}
	in.Event.KeepSecretData = in.KeepSecretData
	c := &Case{
		Name:    name,
		Test:    TestTrigger,
		File:    file,
		Line:    v.Pos().Line(),
		Subject: Subject{Kind: KindTrigger, Name: in.App.Name + "/" + in.Trigger},
		Expect:  v.LookupPath(cue.ParsePath("expect")),
		Trigger: in,
	}
	caseAttrs := append(v.Attributes(cue.FieldAttr), v.Attributes(cue.DeclAttr)...)
	if c.Labels, err = caseLabels(c, labelArgs(fileAttrs), labelArgs(caseAttrs)); err != nil {
		return nil, err
	}
	c.Pending, c.PendingReason = pending(caseAttrs, fileAttrs)
	if err := checkErrorCategories(c.Expect.LookupPath(cue.ParsePath("error"))); err != nil {
		return nil, err
	}
	if err := checkReferencedAttributes(c.Expect); err != nil {
		return nil, err
	}
	return c, nil
}

func hasTrigger(app *v1beta1.Application, name string) bool {
	for _, t := range app.Spec.Triggers {
		if t.Name == name {
			return true
		}
	}
	return false
}

// triggerEvent reads a case's event, which the schema holds to one kind.
func triggerEvent(v cue.Value) (engine.Input, error) {
	var ev struct {
		Create, Delete map[string]any
		Update         *struct{ Old, New map[string]any }
		Poll           *struct{ Previous, Current map[string]any }
		Application    *struct {
			Event string
			Data  any
		}
		Schedule bool
	}
	if err := v.Validate(cue.Concrete(true)); err != nil {
		return engine.Input{}, err
	}
	if err := v.Decode(&ev); err != nil {
		return engine.Input{}, err
	}
	switch {
	case ev.Create != nil:
		return engine.Input{Resource: &engine.ResourceInput{Type: rwtypes.EventTypeCreate, New: ev.Create}}, nil
	case ev.Delete != nil:
		return engine.Input{Resource: &engine.ResourceInput{Type: rwtypes.EventTypeDelete, Old: ev.Delete}}, nil
	case ev.Update != nil:
		return engine.Input{Resource: &engine.ResourceInput{Type: rwtypes.EventTypeUpdate, Old: ev.Update.Old, New: ev.Update.New}}, nil
	case ev.Poll != nil:
		return engine.Input{Poll: &engine.PollInput{Previous: ev.Poll.Previous, Current: ev.Poll.Current}}, nil
	case ev.Application != nil:
		return engine.Input{Owner: &engine.OwnerInput{Event: ev.Application.Event, Data: ev.Application.Data}}, nil
	case ev.Schedule:
		return engine.Input{Schedule: true}, nil
	}
	return engine.Input{}, fmt.Errorf("give one of create, delete, update, poll, application or schedule")
}

// FireTrigger runs in's trigger over its event: admitted as the webhook would
// admit it, then evaluated by the engine, then its action previewed.
func FireTrigger(in TriggerInput) (map[string]any, error) {
	app := in.App.DeepCopy()
	idx := -1
	for i := range app.Spec.Triggers {
		if app.Spec.Triggers[i].Name == in.Trigger {
			idx = i
		}
	}
	if idx < 0 {
		return nil, fmt.Errorf("the Application %s has no trigger %q", app.Name, in.Trigger)
	}
	at := &app.Spec.Triggers[idx]
	if in.Properties != nil {
		raw, err := json.Marshal(in.Properties)
		if err != nil {
			return nil, err
		}
		at.Source.Properties = &runtime.RawExtension{Raw: raw}
	}
	suspended := at.Suspend
	at.Suspend = false
	s := apptrigger.DefaultSettings()
	if in.Kinds != nil {
		s.Kinds = in.Kinds
	}
	s.Sources = eventSources{in.Event}
	b := apptrigger.Build(context.Background(), app, s, func(a v1beta1.ApplicationTriggerAction) (engine.Action, error) {
		return engine.ActionFunc(nil), nil
	}, nil)
	if err, refused := b.Refused[idx]; refused {
		return nil, err
	}
	var t *engine.Trigger
	for i := range b.Triggers {
		if b.Triggers[i].Name == in.Trigger {
			t = &b.Triggers[i]
		}
	}
	if t == nil {
		return nil, fmt.Errorf("trigger %q was not built", in.Trigger)
	}
	if in.Event.Poll != nil && in.Event.Poll.Current != nil {
		in.Event.Poll = withRegistry(in.Event.Poll, at.Source.Properties)
	}
	ctx := context.Background()
	ev, err := engine.Evaluate(ctx, *t, in.Event)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"fires": ev.Fires && !suspended}
	switch {
	case suspended:
		out["skipped"] = "the trigger is suspended"
	case ev.Skipped != "":
		out["skipped"] = ev.Skipped
	}
	if ev.Context != nil {
		c, err := plain(ev.Context)
		if err != nil {
			return nil, err
		}
		out["context"] = c
	}
	if p := in.Event.Poll; p != nil {
		reads := map[string]any{}
		for k, v := range apptrigger.Reads(p.Current) {
			reads[k] = v
		}
		out["reads"] = reads
	}
	if out["fires"] == true {
		preview, err := apptrigger.Preview(ctx, app, at.Action,
			engine.Event{Owner: apptrigger.Owner(app), Trigger: at.Name, Context: ev.Context})
		if err != nil {
			return out, fmt.Errorf("action: %w", err)
		}
		out["action"] = preview
	}
	return out, nil
}

// withRegistry adds the registry a poll source names to what it found, as a
// real poll does.
func withRegistry(p *engine.PollInput, props *runtime.RawExtension) *engine.PollInput {
	var src struct {
		Registry string `json:"registry"`
	}
	if props == nil || json.Unmarshal(props.Raw, &src) != nil || src.Registry == "" {
		return p
	}
	cp := *p
	add := func(m map[string]any) map[string]any {
		if m == nil {
			return nil
		}
		out := make(map[string]any, len(m)+1)
		for k, v := range m {
			out[k] = v
		}
		if _, ok := out["registry"]; !ok {
			out["registry"] = src.Registry
		}
		return out
	}
	cp.Previous, cp.Current = add(p.Previous), add(p.Current)
	return &cp
}

// plain turns the engine's context, which holds typed values, into JSON data.
func plain(v any) (any, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out any
	return out, json.Unmarshal(raw, &out)
}

// eventSources declares a TriggerDefinition's source from the event a case
// gives: test.#Trigger checks an Application's trigger, not the CUE of its
// source's definition, which never runs here.
type eventSources struct{ in engine.Input }

func (e eventSources) Source(_ context.Context, app *v1beta1.Application, typ string, _ *runtime.RawExtension) (engine.Source, engine.Shaper, error) {
	switch {
	case e.in.Poll != nil:
		return engine.Source{Poll: &engine.PollSource{Kind: typ, Target: unpolled{}}}, nil, nil
	case e.in.Resource != nil:
		obj := e.in.Resource.New
		if obj == nil {
			obj = e.in.Resource.Old
		}
		u := unstructured.Unstructured{Object: obj}
		return engine.Source{Resource: &engine.ResourceSource{APIVersion: u.GetAPIVersion(), Kind: u.GetKind(),
			Namespace: app.Namespace}}, nil, nil
	case e.in.Schedule:
		return engine.Source{Schedule: &engine.ScheduleSource{Schedule: "@every 1h"}}, nil, nil
	}
	return engine.Source{}, nil, fmt.Errorf("a %s source is a TriggerDefinition: give a poll, resource or schedule event", typ)
}

func (eventSources) Schema(context.Context, string) ([]string, bool, error) { return nil, false, nil }

// unpolled is a poll target that is never polled: the case gives the result.
type unpolled struct{}

func (unpolled) Key() string { return "" }

func (unpolled) Poll(context.Context) (engine.PollResult, error) {
	return engine.PollResult{}, fmt.Errorf("not polled in a test")
}
