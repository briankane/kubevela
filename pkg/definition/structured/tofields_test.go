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

package structured

import (
	"encoding/json"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/format"
	"github.com/stretchr/testify/require"
)

// evaluated is src's value as CUE, with its docs, hidden fields and
// definitions, for comparing two sources by what they mean.
func evaluated(t *testing.T, imports []string, src string) string {
	t.Helper()
	head := ""
	for _, p := range imports {
		head += "import \"" + p + "\"\n"
	}
	v := cuecontext.New().CompileString(head + src)
	require.NoError(t, v.Err(), src)
	bs, err := format.Node(v.Syntax(cue.Final(), cue.Hidden(true), cue.Definitions(true), cue.Optional(true), cue.Docs(true)))
	require.NoError(t, err)
	return string(bs)
}

// A CUE file read as fields and written back means what it did.
func TestCUEFieldsRoundTrip(t *testing.T) {
	for name, src := range map[string]string{
		"literals": `a: "x"
b: 1
c: 1.5
d: true
e: null
"cloud-resources": "quoted"
`,
		"parameters with docs": `parameter: {
	// +usage=Number of replicas
	replicas: *1 | int
	//+usage=Deploy to specified clusters.
	clusters?: [...string]
	namespace: *"cert-manager" | string
	mode: "a" | "b"
	req!: string
}
`,
		"conditions and loops": `parameter: {
	name?: string
	list: [...string]
}
parameter: {name: "n", list: ["a", "", "b"]}
output: {
	if parameter.name != _|_ {name: parameter.name}
	if parameter.name != _|_ {other: parameter.name}
	items: [for i, x in parameter.list if x != "" {name: x, index: i}]
	for x in parameter.list {
		"\(x)": true
	}
}
`,
		"helpers, lets and embeds": `import "strings"

_ns: "x"
#Def: {a: string}
let up = strings.ToUpper(_ns)
out: {
	#Def
	a: up
}
spread: {
	{b: 1}
	c: 2
}
`,
		"what has no form": `a: [string]: int
b: [...{x: int}]
c: '\x00bytes'
d: 1Ki
e: {x=y: 1, z: x}
`,
		"attributes": `a: 1 @x(y)
`,
		"multi-line string": `a: """
	line one
	line two
	"""
`,
	} {
		t.Run(name, func(t *testing.T) {
			fields, imports, err := CUEFields(src)
			require.NoError(t, err)
			require.True(t, json.Valid(fields), string(fields))
			back, err := FieldsCUE(fields)
			require.NoError(t, err, string(fields))
			if strings.Contains(src, `import "strings"`) {
				src = strings.Replace(src, `import "strings"`, "", 1)
				require.Equal(t, []string{"strings"}, imports)
			}
			// A doc comment is written back after "// ".
			src = strings.ReplaceAll(src, "//+", "// +")
			require.Equal(t, evaluated(t, imports, src), evaluated(t, imports, back), "fields %s\nback\n%s", fields, back)
		})
	}
}

// Fields keep their order, and a doc comment, a condition and a loop are
// the encoding's own forms rather than CUE text.
func TestCUEFieldsUsesTheEncodingsForms(t *testing.T) {
	fields, _, err := CUEFields(`parameter: {
	// +usage=Name
	name?: string
}
b: 1
a: [for x in parameter.list {x}]
c: {if parameter.name != _|_ {n: parameter.name}}
`)
	require.NoError(t, err)
	require.JSONEq(t, `{
		"parameter": {"$doc name?": "+usage=Name", "name?": {"$cue": "string"}},
		"b": 1,
		"a": [{"$list for x in parameter.list": {"$embed1": {"$cue": "x"}}}],
		"c": {"$if parameter.name != _|_": {"n": {"$cue": "parameter.name"}}}
	}`, string(fields))
	require.Less(t, strings.Index(string(fields), `"b"`), strings.Index(string(fields), `"a"`))
}
