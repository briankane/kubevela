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
	"cmp"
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
		return nil, parameterError(err, schema, values)
	}
	params := map[string]interface{}{}
	if err := resolved.Decode(&params); err != nil {
		return nil, parameterError(err, schema, values)
	}
	return params, nil
}

// StepContext is what a step of a template with spec reads as context in an expression, its operationParams typed as spec
// declares them, and migration or removal there in a hook of that change only.
func StepContext(spec *v2alpha1.OperationTemplateSpec) propexpr.ContextSchema {
	var offers propexpr.ContextSchema
	switch Scope(&spec.Attach) {
	case v2alpha1.OperationAttachScopeComponent:
		offers = propexpr.OperationComponentContext
	case v2alpha1.OperationAttachScopeApplication:
		offers = propexpr.OperationApplicationContext
		if spec.Attach.Removal() {
			// It reads the same once the Application is gone, so of that only its name.
			offers = propexpr.OperationClusterContext.WithField(velaprocess.ContextAppName, cuecontext.New().CompileString("string"))
		}
	case v2alpha1.OperationAttachScopeCluster:
		offers = propexpr.OperationClusterContext.WithField(velaprocess.ContextSpokeCluster, cuecontext.New().CompileString(SpokeClusterContextSchema))
	case v2alpha1.OperationAttachScopeNone, v2alpha1.OperationAttachScopeTenant, v2alpha1.OperationAttachScopeProject, v2alpha1.OperationAttachScopeAddon:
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
	if spec.Attach.Migration() != nil {
		offers = offers.WithField(velaprocess.ContextMigration, cuecontext.New().CompileString("close({from: string, to: string, part: string})"))
	}
	if spec.Attach.Removal() {
		offers = offers.WithField(velaprocess.ContextRemoval, cuecontext.New().CompileString(RemovalContextSchema(Scope(&spec.Attach))))
	}
	if spec.Attach.Upgrade() != nil {
		offers = offers.WithField(velaprocess.ContextUpgrade, cuecontext.New().CompileString(UpgradeContextSchema(Scope(&spec.Attach))))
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
func parameterError(err error, schema cue.Value, given map[string]interface{}) error {
	var msgs []string
	pathOf := func(e cueerrors.Error) []string {
		path := e.Path()
		if len(path) > 0 && path[0] == closedParameter {
			path = path[1:]
		}
		return path
	}
	choices := map[string]bool{}
	for _, e := range cueerrors.Errors(err) {
		if format, _ := e.Msg(); strings.Contains(format, "empty disjunction") {
			choices[strings.Join(pathOf(e), ".")] = true
		}
	}
	for _, e := range cueerrors.Errors(err) {
		path := pathOf(e)
		format, args := e.Msg()
		msg := fmt.Sprintf(format, args...)
		if choices[strings.Join(path, ".")] {
			msg = cmp.Or(notOneOf(schema, given, path), msg)
		}
		if len(path) > 0 {
			msg = strings.Join(path, ".") + ": " + msg
		}
		if !slices.Contains(msgs, msg) {
			msgs = append(msgs, msg)
		}
	}
	return errors.New(strings.Join(msgs, "; "))
}

// notOneOf is what is wrong with the value given at path, for a parameter that takes one of several things, or "". CUE
// says so once for each of them.
func notOneOf(schema cue.Value, given map[string]interface{}, path []string) string {
	var value interface{} = given
	selectors := make([]cue.Selector, len(path))
	for i, name := range path {
		in, ok := value.(map[string]interface{})
		if !ok || in[name] == nil {
			return ""
		}
		value, selectors[i] = in[name], cue.Str(name)
	}
	takes := schema.LookupPath(cue.MakePath(selectors...))
	if takes.IncompleteKind()&(cue.StructKind|cue.ListKind) != 0 {
		return ""
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%s is not allowed: it takes %v", raw, takes)
}
