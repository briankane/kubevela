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

// Package engine renders Definitions 2.0: a Definition's data, prepared once,
// behind the same AbstractEngine the Application pipeline renders every
// component through.
package engine

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kubevela/workflow/pkg/cue/process"
	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/cue/definition"
	"github.com/oam-dev/kubevela/pkg/cue/definition/health"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/oam/util"
)

// prepared caches each definition's program by the hash of its spec: a
// Definition is prepared once, however many components render it.
var prepared sync.Map

// Program is the CUE a Definition renders with, imports first. It is prepared
// once per spec.
func Program(spec *v2alpha1.DefinitionSpec) (string, error) {
	bs, err := json.Marshal(spec)
	if err != nil {
		return "", err
	}
	key := sha256.Sum256(bs)
	if p, ok := prepared.Load(key); ok {
		return p.(string), nil
	}
	program, err := structured.Program(spec)
	if err != nil {
		return "", err
	}
	if imports := structured.RuntimeImports(spec); len(imports) > 0 {
		program = "import (\n\t\"" + strings.Join(imports, "\"\n\t\"") + "\"\n)\n" + program
	}
	prepared.Store(key, program)
	return program, nil
}

// CompositionJudge judges a composition written as a Definition: its status
// slots read what #read kept, as context.observed and context.outputs. With
// no health slot, a part is healthy once what it observes exists.
func CompositionJudge(spec *v2alpha1.DefinitionSpec) (func(observed, outputs map[string]any) (bool, bool, string, error), error) {
	program, err := Program(spec)
	if err != nil {
		return nil, err
	}
	e := &engine{program: program, slots: spec.Slots, compiler: velacuex.CompositionCompiler.Get()}
	return func(observed, outputs map[string]any) (bool, bool, string, error) {
		if outputs == nil {
			outputs = map[string]any{}
		}
		res, err := e.Status(map[string]interface{}{"observed": observed, "outputs": outputs}, nil)
		if err != nil {
			return false, false, "", err
		}
		healthy := res.Healthy
		if spec.Slots["health"] == "" {
			healthy, _ = observed["exists"].(bool)
		}
		return healthy, false, res.Message, nil
	}, nil
}

// StatusSlots are the slots a status program reads.
var StatusSlots = []string{"health", "message", "details", "kstatus"}

// HealthProgram is spec's prepared program and its status slots, which is
// what a component's health is evaluated from where it is dispatched to.
func HealthProgram(spec *v2alpha1.DefinitionSpec) (program string, slots map[string]string, err error) {
	if program, err = Program(spec); err != nil {
		return "", nil, err
	}
	for _, s := range StatusSlots {
		if path, ok := spec.Slots[s]; ok {
			if slots == nil {
				slots = map[string]string{}
			}
			slots[s] = path
		}
	}
	return program, slots, nil
}

// Status evaluates a HealthProgram's status slots, as the component's engine
// does on the hub.
type Status struct{ e *engine }

// NewStatus is the status of a prepared program.
func NewStatus(program string, slots map[string]string) Status {
	return Status{&engine{program: program, slots: slots, compiler: velacuex.WorkloadCompiler.Get()}}
}

// Evaluate reads the status slots against templateContext and parameter.
func (s Status) Evaluate(templateContext map[string]interface{}, parameter map[string]interface{}) (*health.StatusResult, error) {
	return s.e.Status(templateContext, &health.StatusRequest{Parameter: parameter})
}

// engine renders a Definitions 2.0 definition. Rendering is the legacy
// engine of its role, given the prepared program, so parameters, context, the
// workload, its outputs and patches meet everything else exactly as they always
// have; status is read from the same program, through the slots the schema maps.
type engine struct {
	program string
	slots   map[string]string
	legacy  definition.AbstractEngine
	// compiler evaluates status: the workload compiler, or the composition
	// engine's for a composition.
	compiler *cuex.Compiler
}

// NewComponent returns the engine for a component written as a Definition.
func NewComponent(name, typ string, spec *v2alpha1.DefinitionSpec) (definition.AbstractEngine, error) {
	return newEngine(spec, definition.NewComponentAbstractEngine(name, typ))
}

// NewTrait returns the engine for a trait written as a Definition.
func NewTrait(name, typeLabel string, spec *v2alpha1.DefinitionSpec) (definition.AbstractEngine, error) {
	return newEngine(spec, definition.NewTraitAbstractEngineWithTypeLabel(name, typeLabel))
}

func newEngine(spec *v2alpha1.DefinitionSpec, legacy definition.AbstractEngine) (definition.AbstractEngine, error) {
	program, err := Program(spec)
	if err != nil {
		return nil, err
	}
	return &engine{program: program, slots: spec.Slots, legacy: legacy, compiler: velacuex.WorkloadCompiler.Get()}, nil
}

// Complete renders the definition; the template a caller passes is ignored,
// since the program is prepared from the Definition.
func (c *engine) Complete(ctx process.Context, _ string, params interface{}) error {
	return c.legacy.Complete(ctx, c.program, params)
}

// GetTemplateContext is the legacy engine's.
func (c *engine) GetTemplateContext(ctx process.Context, cli client.Client, accessor util.NamespaceAccessor) (map[string]interface{}, error) {
	return c.legacy.GetTemplateContext(ctx, cli, accessor)
}

// Status evaluates the definition's status slots against the live objects:
// its kstatus block first, whose results the other slots read as
// context.status.kstatus, then health, message and details in one pass.
func (c *engine) Status(templateContext map[string]interface{}, request *health.StatusRequest) (*health.StatusResult, error) {
	res := &health.StatusResult{Healthy: true, Details: map[string]string{}}
	if c.slots["health"] == "" && c.slots["message"] == "" && c.slots["details"] == "" && c.slots["kstatus"] == "" {
		return res, nil
	}
	param := []byte("{}")
	if request != nil && request.Parameter != nil {
		var err error
		if param, err = json.Marshal(request.Parameter); err != nil {
			return res, err
		}
	}
	eval := func() (cue.Value, error) {
		ctxJSON, err := json.Marshal(templateContext)
		if err != nil {
			return cue.Value{}, err
		}
		v, err := c.compiler.CompileStringWithOptions(context.Background(),
			c.program+"\nparameter: "+string(param)+"\ncontext: "+string(ctxJSON)+"\n", cuex.DisableResolveProviderFunctions{})
		if err == nil {
			err = v.Err()
		}
		if err != nil {
			return cue.Value{}, fmt.Errorf("evaluate status: %w", err)
		}
		return structured.Hidden(v, "_def"), nil
	}
	verdict, err := c.kstatus(templateContext, eval)
	if err != nil {
		res.Healthy = false
		res.Message = err.Error()
		return res, err
	}
	def, err := eval()
	if err != nil {
		res.Healthy = false
		return res, err
	}
	slot := func(name string) cue.Value {
		if path, ok := c.slots[name]; ok {
			return def.LookupPath(cue.ParsePath(path))
		}
		return cue.Value{}
	}
	defer func() {
		if verdict != nil {
			res.Healthy = res.Healthy && verdict.Healthy
			if !res.Healthy && res.Message == "" {
				res.Message = verdict.Message
			}
		}
	}()
	var errs []error
	if h := slot("health"); h.Exists() {
		if res.Healthy, err = h.Bool(); err != nil {
			res.Healthy = false
			errs = append(errs, fmt.Errorf("healthy: %w", err))
		}
	}
	if m := slot("message"); m.Exists() {
		if res.Message, err = m.String(); err != nil {
			errs = append(errs, fmt.Errorf("message: %w", err))
		}
	}
	if d := slot("details"); d.Exists() {
		it, err := d.Fields()
		if err != nil {
			errs = append(errs, fmt.Errorf("details: %w", err))
		}
		for it != nil && it.Next() {
			if it.Value().Validate(cue.Concrete(true)) != nil {
				continue
			}
			var x any
			if it.Value().Decode(&x) == nil {
				if s, ok := x.(string); ok {
					res.Details[it.Selector().Unquoted()] = s
				} else {
					bs, _ := json.Marshal(x)
					res.Details[it.Selector().Unquoted()] = string(bs)
				}
			}
		}
	}
	if len(errs) > 0 {
		return res, fmt.Errorf("%v", errs)
	}
	return res, nil
}

// kstatus is the verdict of the definition's kstatus block, nil when it has
// none or the block is not enabled. Its results go into templateContext as
// context.status.kstatus, where the other status slots read them.
func (c *engine) kstatus(templateContext map[string]interface{}, eval func() (cue.Value, error)) (*health.KStatusVerdict, error) {
	path, ok := c.slots["kstatus"]
	if !ok {
		return nil, nil
	}
	def, err := eval()
	if err != nil {
		return nil, err
	}
	block := def.LookupPath(cue.ParsePath(path))
	if !block.Exists() {
		return nil, nil
	}
	raw, err := block.MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", health.KStatusField, err)
	}
	verdict, err := health.JudgeKStatus(templateContext, raw)
	if err != nil || verdict == nil {
		return nil, err
	}
	status, _ := templateContext["status"].(map[string]interface{})
	if status == nil {
		status = map[string]interface{}{}
		templateContext["status"] = status
	}
	status[health.KStatusField] = verdict.Exposed
	return verdict, nil
}
