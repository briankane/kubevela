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

package celexpr

import (
	"testing"

	"github.com/oam-dev/kubevela/pkg/definition/propexpr"
)

// A field a schema writes as `null | T` reads as T: a generated source marks a
// response field nullable, and an expression reading it must still feed a T
// parameter.
func TestNullableFieldReadsAsItsType(t *testing.T) {
	env, err := EnvForContext(map[string]string{
		"db": `{host?: null | string, port?: null | int, tags?: null | [...string], meta?: null | {zone: string}, either?: int | string}`,
	}, propexpr.ContextSchema{})
	if err != nil {
		t.Fatal(err)
	}
	for expr, want := range map[string]string{
		`source.db.host`: "string",
		`has(source.db.host) ? source.db.host : "none"`: "string",
		`source.db.port`:      "int",
		`source.db.tags`:      "list(string)",
		`source.db.meta.zone`: "string",
		`source.db.either`:    "dyn",
	} {
		got, err := Vela.OutputType(env, expr)
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		if got.String() != want {
			t.Errorf("%s types as %s, want %s", expr, got, want)
		}
	}
}
