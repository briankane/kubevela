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
	"fmt"
	"maps"
	"strings"

	"cuelang.org/go/cue"
	"github.com/kubevela/kube-trigger/pkg/definition"
	"github.com/kubevela/kube-trigger/pkg/engine"
	"github.com/kubevela/kube-trigger/pkg/expression"
	"github.com/kubevela/pkg/cue/cuex"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	utiljson "k8s.io/apimachinery/pkg/util/json"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/sources"
)

// DefinitionNamespace is where the ActionDefinitions an Application may name
// are installed.
const DefinitionNamespace = definition.Namespace

// DefinitionAction runs an ActionDefinition for an Application. The
// definition and the Application are read as each event fires, so a changed
// template or author applies from the next one.
type DefinitionAction struct {
	// client reads the definition as the controller, and does what the template
	// asks as the Application's identity. It must not be a cached one: a cache
	// answers with the controller's rights.
	client     client.Client
	ops        *Operations
	typ        string
	properties *expression.Properties
}

var _ engine.Action = &DefinitionAction{}

// NewDefinitionAction plans a's properties, which may read the event with $( ).
// ops is what its vela/application calls act with; nil refuses them.
func NewDefinitionAction(cli client.Client, ops *Operations, a v1beta1.ApplicationTriggerAction) (*DefinitionAction, error) {
	props, err := expression.NewProperties(a.Properties)
	if err != nil {
		return nil, fmt.Errorf("properties: %w", err)
	}
	return &DefinitionAction{client: cli, ops: ops, typ: a.Type, properties: props}, nil
}

// Run renders the properties for ev, checks them against the template's
// parameter, and runs the template as the Application.
func (a *DefinitionAction) Run(ctx context.Context, ev engine.Event) error {
	app := &v1beta1.Application{}
	if err := a.client.Get(ctx, types.NamespacedName{Namespace: ev.Owner.Namespace, Name: ev.Owner.Name}, app); err != nil {
		return err
	}
	if ev.Owner.UID != "" && app.UID != ev.Owner.UID {
		return fmt.Errorf("the Application was deleted and made again since the trigger was synced")
	}
	template, err := LoadAction(ctx, a.client, a.typ)
	if err != nil {
		return err
	}
	props, err := a.properties.Eval(ctx, ev.Context)
	if err != nil {
		return fmt.Errorf("properties: %w", err)
	}
	event := maps.Clone(ev.Context)
	if event == nil {
		event = map[string]interface{}{}
	}
	event["appName"], event["namespace"] = app.Name, app.Namespace
	// Declared, so both are filled into the built value rather than exported to
	// CUE text and parsed back.
	template += "\nparameter: _\ncontext: _\n"
	opts := []cuex.CompileOption{cuex.WithData("parameter", props), cuex.WithData("context", event)}
	if err := checkParameter(ctx, template, opts...); err != nil {
		return err
	}

	stamp, _ := ev.Context["timestamp"].(string)
	auth.DropUnboundIdentity(app)
	ctx = withActionScope(auth.ContextWithUserInfo(ctx, app), actionScope{client: a.client, namespace: app.Namespace, owner: ev.Owner, ops: a.ops,
		timestamp: stamp})
	v, err := ActionCompiler.Get().CompileStringWithOptions(ctx, template, opts...)
	if err != nil {
		return err
	}
	return v.Err()
}

// LoadAction reads the template of the action called name: a Definition of
// it first, then its ActionDefinition.
func LoadAction(ctx context.Context, cli client.Reader, name string) (string, error) {
	if program, ok, err := v2Template(ctx, cli, name, "action"); ok || err != nil {
		return program, err
	}
	template, err := definition.LoadAction(ctx, cli, name)
	if meta.IsNoMatchError(err) {
		return "", fmt.Errorf("the ActionDefinition CRD is not installed")
	}
	return template, err
}

// CheckDefinition refuses an action whose ActionDefinition is not installed,
// or whose properties its parameter does not take. Properties that read the
// event are checked as it fires.
func CheckDefinition(ctx context.Context, cli client.Reader, a v1beta1.ApplicationTriggerAction, path *field.Path) *field.Error {
	template, err := LoadAction(ctx, cli, a.Type)
	if err != nil {
		return field.Invalid(path.Child("type"), a.Type, err.Error())
	}
	if sources.HoldsExpression(a.Properties) {
		return nil
	}
	props := a.Properties
	if props == nil {
		props = &runtime.RawExtension{Raw: []byte("{}")}
	}
	// The event is not known yet, so context is left open.
	if err := checkParameter(ctx, template+"\nparameter: _\ncontext: _\n", cuex.WithData("parameter", props)); err != nil {
		return field.Invalid(path.Child("properties"), string(props.Raw), err.Error())
	}
	return nil
}

func checkParameter(ctx context.Context, template string, opts ...cuex.CompileOption) error {
	v, err := ActionCompiler.Get().CompileStringWithOptions(ctx, template, append(opts, cuex.DisableResolveProviderFunctions{})...)
	if err != nil {
		return err
	}
	parameter := v.LookupPath(cue.ParsePath("parameter"))
	if !parameter.Exists() {
		return nil
	}
	return parameter.Validate(cue.Final(), cue.Concrete(true))
}

func checkDefinitionAction(a v1beta1.ApplicationTriggerAction, path *field.Path) *field.Error {
	if msgs := validation.IsDNS1123Subdomain(a.Type); len(msgs) > 0 {
		return field.Invalid(path.Child("type"), a.Type, strings.Join(msgs, "; "))
	}
	if _, err := decodeProperties(a.Properties); err != nil {
		return field.Invalid(path.Child("properties"), string(a.Properties.Raw), "must be an object")
	}
	if _, err := expression.NewProperties(a.Properties); err != nil {
		return field.Invalid(path.Child("properties"), string(a.Properties.Raw), err.Error())
	}
	return nil
}

func renderProperties(ctx context.Context, raw *runtime.RawExtension, ev engine.Event) (map[string]interface{}, error) {
	props, err := expression.NewProperties(raw)
	if err != nil {
		return nil, fmt.Errorf("properties: %w", err)
	}
	rendered, err := props.Eval(ctx, ev.Context)
	if err != nil {
		return nil, fmt.Errorf("properties: %w", err)
	}
	return decodeProperties(rendered)
}

func decodeProperties(raw *runtime.RawExtension) (map[string]interface{}, error) {
	if raw == nil || len(raw.Raw) == 0 {
		return nil, nil
	}
	out := map[string]interface{}{}
	// Whole numbers stay int64, so an int parameter takes them.
	return out, utiljson.Unmarshal(raw.Raw, &out)
}
