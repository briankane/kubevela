/*
 Copyright 2026. The KubeVela Authors.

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

package operation

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	cueerrors "cuelang.org/go/cue/errors"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
	"github.com/oam-dev/kubevela/pkg/definition/propexpr"
)

// closedParameter is the definition the parameter block is read through: CUE closes a definition, so a key the
// block does not declare is an error.
const closedParameter = "#operationParameter"

// CheckParameters says why declared is not a parameter schema an Operation's values can be checked against, or
// returns nil.
func CheckParameters(declared *v2alpha1.OperationTemplateParameters) error {
	if declared == nil {
		return nil
	}
	_, err := parameterSchema(declared)
	return err
}

// ResolveParameters fits an Operation's values to the schema its template declares and fills in the defaults. A
// value of the wrong type, a required one left out and a key the schema does not declare are errors.
func ResolveParameters(declared *v2alpha1.OperationTemplateParameters, given *runtime.RawExtension) (map[string]interface{}, error) {
	values := map[string]interface{}{}
	if given != nil && len(given.Raw) > 0 {
		if err := json.Unmarshal(given.Raw, &values); err != nil {
			return nil, fmt.Errorf("parameters are not an object: %w", err)
		}
	}
	if declared == nil {
		if len(values) > 0 {
			return nil, fmt.Errorf("the template takes no parameters, but was given %s", strings.Join(slices.Sorted(maps.Keys(values)), ", "))
		}
		return nil, nil
	}
	schema, err := parameterSchema(declared)
	if err != nil {
		return nil, err
	}
	resolved := schema
	if len(values) > 0 {
		resolved = schema.Unify(schema.Context().CompileBytes(given.Raw))
	}
	if err := resolved.Validate(cue.Concrete(true)); err != nil {
		return nil, parameterError(err)
	}
	params := map[string]interface{}{}
	if err := resolved.Decode(&params); err != nil {
		return nil, parameterError(err)
	}
	return params, nil
}

// StepContext is what a step of a template with spec reads as context in an expression, its operationParams typed as spec
// declares them, and migration there in a migration only.
func StepContext(spec *v2alpha1.OperationTemplateSpec) propexpr.ContextSchema {
	var offers propexpr.ContextSchema
	switch Scope(&spec.Attach) {
	case v2alpha1.OperationAttachScopeComponent:
		offers = propexpr.OperationComponentContext
	case v2alpha1.OperationAttachScopeApplication:
		offers = propexpr.OperationApplicationContext
	case v2alpha1.OperationAttachScopeNone:
		offers = propexpr.OperationClusterContext
	}
	schema := cuecontext.New().CompileString("close({})")
	if spec.Parameters != nil {
		declared, err := parameterSchema(spec.Parameters)
		if err != nil {
			// CheckParameters says why.
			return offers
		}
		schema = declared
	}
	offers = offers.WithField(velaprocess.ContextOperationParams, schema)
	if spec.Attach.Migration != nil {
		offers = offers.WithField(velaprocess.ContextMigration, cuecontext.New().CompileString("close({from: string, to: string})"))
	}
	return offers
}

// parameterSchema compiles with a bare CUE context: a schema imports nothing from the cluster.
func parameterSchema(declared *v2alpha1.OperationTemplateParameters) (cue.Value, error) {
	ctx := cuecontext.New()
	v := ctx.CompileString(declared.CUE)
	if err := v.Err(); err != nil {
		return v, fmt.Errorf("parameters.cue does not compile: %w", err)
	}
	parameter := v.LookupPath(cue.ParsePath(velaprocess.ParameterFieldName))
	if !parameter.Exists() {
		return v, errors.New("parameters.cue declares no parameter block")
	}
	if parameter.IncompleteKind() != cue.StructKind {
		return v, errors.New("parameters.cue must declare parameter as a struct")
	}
	v = ctx.CompileString(declared.CUE + "\n" + closedParameter + ": " + velaprocess.ParameterFieldName + "\n")
	return v.LookupPath(cue.ParsePath(closedParameter)), v.Err()
}

// parameterError names each parameter at fault as the person wrote it.
func parameterError(err error) error {
	var msgs []string
	for _, e := range cueerrors.Errors(err) {
		path := e.Path()
		if len(path) > 0 && path[0] == closedParameter {
			path = path[1:]
		}
		format, args := e.Msg()
		msg := fmt.Sprintf(format, args...)
		if len(path) > 0 {
			msg = strings.Join(path, ".") + ": " + msg
		}
		if !slices.Contains(msgs, msg) {
			msgs = append(msgs, msg)
		}
	}
	return errors.New(strings.Join(msgs, "; "))
}
