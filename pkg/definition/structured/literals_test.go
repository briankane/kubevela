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
	"testing"

	"github.com/stretchr/testify/require"
)

// A TypeScript import is for a name the code calls, not one a comment, a
// string or a method call spells.
func TestTSImportsReadCodeOnly(t *testing.T) {
	src := "// or none at all. Then call(it) or not(it).\n" +
		"const a = \"or(x)\"; /* all( */ x.all(y); `cue(${z})`; 'eq(\\'b'\n" +
		"decl({ x: not(q) });\n"
	require.Equal(t, []string{"context", "decl", "not", "paramRefs"}, tsImports(nil, src))
}

// A number reads the same whichever language published it.
func TestNumberTextIsOneSpelling(t *testing.T) {
	for in, want := range map[string]string{
		"1e-07": "1e-7", "1.0e-7": "1e-7", "0.0000001": "1e-7", "1E+21": "1e21",
		"2.5": "2.5", "2.0": "2", "123456789.5": "123456789.5", "-3.5e-12": "-3.5e-12",
		"9007199254740993": "9007199254740993", "-42": "-42",
	} {
		require.Equal(t, want, numberText(in), in)
	}
}

// A literal in code is the number it was: TypeScript and Kotlin cannot write
// every integer as its digits.
func TestNumberLiteralsKeepTheirValue(t *testing.T) {
	require.Equal(t, "9007199254740991", jsNumber("9007199254740991"))
	require.Equal(t, "9007199254740993n", jsNumber("9007199254740993"))
	require.Equal(t, "-9223372036854775808n", jsNumber("-9223372036854775808"))
	require.Equal(t, "0.5", jsNumber("0.5"))
	require.Equal(t, "2147483647", ktNumber("2147483647"))
	require.Equal(t, "2147483648L", ktNumber("2147483648"))
	require.Equal(t, "Long.MIN_VALUE", ktNumber("-9223372036854775808"))
}

// true, false and null are literals bare, so as labels they are quoted.
func TestLabelQuotesLiteralNames(t *testing.T) {
	for in, want := range map[string]string{"true": `"true"`, "false": `"false"`, "null": `"null"`, "in": "in", "let": "let", "max-replicas": `"max-replicas"`} {
		require.Equal(t, want, label(in), in)
	}
}
