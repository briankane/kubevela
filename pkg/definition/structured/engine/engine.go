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
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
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
	if len(spec.Imports) > 0 {
		program = "import (\n\t\"" + strings.Join(spec.Imports, "\"\n\t\"") + "\"\n)\n" + program
	}
	prepared.Store(key, program)
	return program, nil
}

// component renders a Definitions 2.0 component. Rendering is the legacy
// component engine's, given the prepared program, so parameters, context, the
// workload and its outputs reach traits exactly as they always have; status
// is read from the same program.
type component struct {
	program string
	status  []string
	legacy  definition.AbstractEngine
}

// NewComponent returns the engine for a component written as a Definition.
func NewComponent(name, typ string, spec *v2alpha1.DefinitionSpec) (definition.AbstractEngine, error) {
	program, err := Program(spec)
	if err != nil {
		return nil, err
	}
	return &component{program: program, status: spec.Status, legacy: definition.NewComponentAbstractEngine(name, typ)}, nil
}

// Complete renders the component; the template a caller passes is ignored,
// since the program is prepared from the Definition.
func (c *component) Complete(ctx process.Context, _ string, params interface{}) error {
	return c.legacy.Complete(ctx, c.program, params)
}

// GetTemplateContext is the legacy engine's.
func (c *component) GetTemplateContext(ctx process.Context, cli client.Client, accessor util.NamespaceAccessor) (map[string]interface{}, error) {
	return c.legacy.GetTemplateContext(ctx, cli, accessor)
}

// Status evaluates the definition's status block once, against the live
// objects, rather than a separate program per status field.
func (c *component) Status(templateContext map[string]interface{}, request *health.StatusRequest) (*health.StatusResult, error) {
	res := &health.StatusResult{Healthy: true, Details: map[string]string{}}
	if len(c.status) == 0 {
		return res, nil
	}
	ctxJSON, err := json.Marshal(templateContext)
	if err != nil {
		return res, err
	}
	param := []byte("{}")
	if request != nil && request.Parameter != nil {
		if param, err = json.Marshal(request.Parameter); err != nil {
			return res, err
		}
	}
	v, err := velacuex.WorkloadCompiler.Get().CompileStringWithOptions(context.Background(),
		c.program+"\nparameter: "+string(param)+"\ncontext: "+string(ctxJSON)+"\n", cuex.DisableResolveProviderFunctions{})
	if err != nil {
		return res, fmt.Errorf("evaluate status: %w", err)
	}
	status := v.LookupPath(cue.MakePath(cue.Hid("_def", "_"), cue.Str("status")))
	var errs []error
	if h := status.LookupPath(cue.ParsePath("healthy")); h.Exists() {
		if res.Healthy, err = h.Bool(); err != nil {
			res.Healthy = false
			errs = append(errs, fmt.Errorf("healthy: %w", err))
		}
	}
	if m := status.LookupPath(cue.ParsePath("message")); m.Exists() {
		if res.Message, err = m.String(); err != nil {
			errs = append(errs, fmt.Errorf("message: %w", err))
		}
	}
	if d := status.LookupPath(cue.ParsePath("details")); d.Exists() {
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
