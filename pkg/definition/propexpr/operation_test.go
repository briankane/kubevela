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

package propexpr

import (
	"testing"

	"cuelang.org/go/cue"
	"github.com/stretchr/testify/require"
)

func TestAnOperationStepReadsWhatItsScopeHas(t *testing.T) {
	for field, on := range map[string][3]bool{
		// Component, Application, None.
		"operationName":   {true, true, true},
		"operationParams": {true, true, true},
		"operationScope":  {true, true, true},
		"startTime":       {true, true, true},
		"cluster":         {true, true, true},
		"namespace":       {true, true, true},
		"appName":         {true, true, false},
		"appLabels":       {true, true, false},
		"componentName":   {true, false, false},
		"componentParams": {true, false, false},
		"output":          {true, false, false},
		"outputs":         {true, false, false},
		"status":          {true, false, false},
		"custom":          {false, false, false},
		"workflowName":    {false, false, false},
	} {
		for i, surface := range []ContextSchema{OperationComponentContext, OperationApplicationContext, OperationClusterContext} {
			require.Equal(t, on[i], surface.Offers(field), "%s in %s", field, surface.Surface)
		}
	}
	require.False(t, WorkflowStepContext.Offers("operationParams"), "an Application's step has no Operation")
	require.False(t, ComponentContext.Offers("output"), "a component's output is not there when its properties are read")
}

func TestOperationParamsHaveTheShapeTheTemplateDeclares(t *testing.T) {
	params := newContext().CompileString(`{to: string, days: *1 | int, note?: string}`)
	typed := OperationApplicationContext.WithField("operationParams", params)

	v, ok := typed.FieldValue("operationParams")
	require.True(t, ok)
	days := v.LookupPath(cue.ParsePath("days"))
	require.Equal(t, cue.IntKind, days.IncompleteKind())

	untouched, _ := OperationApplicationContext.FieldValue("operationParams")
	require.False(t, untouched.LookupPath(cue.ParsePath("days")).Exists(), "the shared surface was changed")
	require.Equal(t, OperationApplicationContext.ReadableFields(), typed.ReadableFields())
	require.NotEqual(t, OperationApplicationContext.ID(), typed.ID(), "two templates would share an environment")
	other := OperationApplicationContext.WithField("operationParams", newContext().CompileString(`{to: int}`))
	require.NotEqual(t, other.ID(), typed.ID())
	require.Contains(t, typed.WithField("migration", params).ReadableFields(), "migration", "a field the registry does not have")
}
