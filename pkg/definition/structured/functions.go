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
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"cuelang.org/go/cue/cuecontext"
)

// Function is a function a CueX package serves: what a call passes and
// what its server replies with, each declared as a definition's params are.
type Function struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Params      json.RawMessage `json:"params,omitempty"`
	Returns     json.RawMessage `json:"returns,omitempty"`
}

// functionName is a function's name: the last segment of the URL its
// server answers on, and so a CUE identifier too.
var functionName = regexp.MustCompile(`^[a-z][A-Za-z0-9]*$`)

// FunctionsCUE is the CUE of a package of functions served by provider, the
// name of the Package that serves them: a definition per function, #Name
// for a function name, whose $params a call fills and whose $returns the
// server's reply fills. The package clause is pkg.
func FunctionsCUE(pkg, provider string, fns []Function) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "package %s\n", pkg)
	seen := map[string]bool{}
	for _, fn := range fns {
		if !functionName.MatchString(fn.Name) {
			return "", fmt.Errorf("function %q: a name is a lower-case letter, then letters and digits", fn.Name)
		}
		def := "#" + upperFirst(fn.Name)
		if seen[def] {
			return "", fmt.Errorf("function %q: declared twice", fn.Name)
		}
		seen[def] = true
		params, err := functionFields(fn.Params)
		if err != nil {
			return "", fmt.Errorf("function %s: params: %w", fn.Name, err)
		}
		returns, err := functionFields(fn.Returns)
		if err != nil {
			return "", fmt.Errorf("function %s: returns: %w", fn.Name, err)
		}
		b.WriteString("\n")
		if fn.Description != "" {
			for _, line := range strings.Split(fn.Description, "\n") {
				fmt.Fprintf(&b, "// %s\n", line)
			}
		}
		fmt.Fprintf(&b, "%s: {\n\t#do:       %s\n\t#provider: %s\n", def, strconv.Quote(fn.Name), strconv.Quote(provider))
		fmt.Fprintf(&b, "\t$params: {%s}\n", params)
		// The server's reply is an object: the external provider refuses
		// anything else, so a function with no returns still replies with one.
		if returns == "" {
			returns = "\n\t\t...\n\t"
		}
		fmt.Fprintf(&b, "\t$returns: {%s}\n}\n", returns)
	}
	src := b.String()
	if err := cuecontext.New().CompileString(src).Validate(); err != nil {
		return "", fmt.Errorf("package %s: %w", pkg, err)
	}
	return src, nil
}

// functionFields are params declared as a definition's are, as the fields of
// a struct: a default, a required field, or an optional one, each with its
// description as +usage.
func functionFields(raw json.RawMessage) (string, error) {
	if len(raw) == 0 || string(raw) == "null" || string(raw) == "{}" {
		return "", nil
	}
	text, err := FieldsCUE(raw)
	if err != nil {
		return "", err
	}
	v := cuecontext.New().CompileString("{\n" + text + "\n}")
	if v.Err() != nil {
		return "", v.Err()
	}
	params, err := readParams(v)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("\n")
	for _, p := range params {
		if p.Removed != "" {
			continue
		}
		label := p.Name
		if !cueIdent.MatchString(label) {
			label = strconv.Quote(label)
		}
		if p.Description != "" {
			fmt.Fprintf(&b, "\t\t// +usage=%s\n", p.Description)
		}
		switch {
		case p.Default != "":
			fmt.Fprintf(&b, "\t\t%s: *%s | %s\n", label, p.Default, p.Type)
		case p.Required:
			fmt.Fprintf(&b, "\t\t%s: %s\n", label, p.Type)
		default:
			fmt.Fprintf(&b, "\t\t%s?: %s\n", label, p.Type)
		}
	}
	b.WriteString("\t")
	return b.String(), nil
}

// cueIdent is a label CUE takes unquoted.
var cueIdent = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
