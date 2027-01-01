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

package openapigen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"text/template"

	"cuelang.org/go/cue/format"
	"github.com/getkin/kin-openapi/openapi3"
)

// PackageFileName is the file the Package is written to beside the
// definitions, which their tests name.
func PackageFileName(cfg *Config) string {
	return "package-" + strings.ReplaceAll(cfg.Package.Path, "/", "-") + ".yaml"
}

// GenerateTests writes a vela def test file for each resource, keyed by its
// definition name: a #CompositionRun that creates it, reads it clean, finds
// a field drifted where the resource has one to drift, and deletes it,
// answering every call with objects built from the document's schemas.
func GenerateTests(doc *openapi3.T, cfg *Config) (map[string][]byte, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for _, name := range sortedKeys(cfg.Resources) {
		data, err := lifecycleData(doc, cfg, name, cfg.Resources[name])
		if err != nil {
			return nil, fmt.Errorf("resource %s: %w", name, err)
		}
		var buf bytes.Buffer
		if err := testTemplate.Execute(&buf, data); err != nil {
			return nil, err
		}
		src, err := format.Source(buf.Bytes(), format.Simplify())
		if err != nil {
			return nil, fmt.Errorf("resource %s: generated test does not parse: %w\n%s", name, err, buf.String())
		}
		out[name] = src
	}
	return out, nil
}

// lifecycleTest is what a resource's generated test is written from.
type lifecycleTest struct {
	Name, Package string
	// Pending is why the test is parked, for a lifecycle it does not cover.
	Pending string
	// Lookup is set when the create is preceded by a look for the object.
	Lookup                     bool
	Parameter, Config          string
	CreateMethod, DeleteMethod string
	CreateStatus, DeleteStatus int
	Created, Live, Drifted     string
	DriftField, ReadInterval   string
	SecretName, Secret         string
	HasDelete                  bool
	// UpdateMethod is set when the create is followed by an update, to send
	// what the update takes, the read never returns and the create lacks.
	UpdateMethod string
}

func lifecycleData(doc *openapi3.T, cfg *Config, name string, res Resource) (*lifecycleTest, error) {
	d, err := resourceData(doc, cfg, name, res)
	if err != nil {
		return nil, err
	}
	l := &lifecycleTest{Name: name, Package: PackageFileName(cfg), Lookup: len(res.Lookup) > 0, ReadInterval: or(res.ReadInterval, "10m")}
	if d.Async {
		l.Pending = "an asynchronous create is not generated yet"
	}
	create, _ := parseOperation(res.Create)
	read, _ := parseOperation(res.Read)
	del, _ := parseOperation(res.Delete)
	createOp, _ := lookupOperation(doc, create)
	readOp, _ := lookupOperation(doc, read)
	delOp, _ := lookupOperation(doc, del)
	l.CreateMethod, l.DeleteMethod, l.HasDelete = create.Method, del.Method, delOp != nil
	l.CreateStatus, l.DeleteStatus = successStatus(createOp, 201), successStatus(delOp, 204)

	sensitive, err := sensitiveFields(res, createOp, readOp)
	if err != nil {
		return nil, err
	}
	s := sampler{sensitive: sensitive}
	params := map[string]any{"credentials": "api-credentials"}
	for _, p := range create.params() {
		params[p] = "sample-" + p
	}
	var updateBody *openapi3.Schema
	if res.Update != "" {
		update, _ := parseOperation(res.Update)
		if op, err := lookupOperation(doc, update); err == nil {
			updateBody = requestSchema(op)
		}
	}
	for _, body := range []*openapi3.Schema{requestSchema(createOp), updateBody} {
		if body == nil {
			continue
		}
		for _, k := range sortedKeys(body.Properties) {
			if _, set := params[k]; set {
				continue
			}
			if p := body.Properties[k]; p != nil && p.Value != nil && !p.Value.ReadOnly && (isScalar(p.Value) || inList(body.Required, k)) {
				params[k] = s.value(k, p.Value, 0)
			}
		}
	}

	for _, k := range d.UnreadAfterCreate {
		if _, set := params[k]; set {
			update, _ := parseOperation(res.Update)
			l.UpdateMethod = update.Method
		}
	}

	live := s.object("", responseSchema(readOp))
	for k, v := range params {
		if _, ok := live[k]; ok {
			live[k] = v
		}
	}
	if h := res.Health; h != nil && len(h.Healthy) > 0 {
		setPath(live, h.Field, h.Healthy[0])
	}
	created := s.object("", responseSchema(createOp))
	for k, v := range live {
		created[k] = v
	}

	if updateBody != nil {
		for _, k := range sortedKeys(updateBody.Properties) {
			p := updateBody.Properties[k]
			v, set := params[k]
			if !set || p == nil || p.Value == nil || !isScalar(p.Value) {
				continue
			}
			if _, read := live[k]; !read {
				continue
			}
			drifted := map[string]any{}
			for kk, vv := range live {
				drifted[kk] = vv
			}
			drifted[k] = other(p.Value, v)
			l.DriftField, l.Drifted = k, jsonString(drifted)
			break
		}
	}
	if len(d.Secret) > 0 {
		secret := map[string]any{}
		for _, kv := range d.Secret {
			path := strings.TrimPrefix(kv.Value, "state.")
			secret[kv.Key] = getPath(created, strings.ReplaceAll(path, `"`, ""))
		}
		l.SecretName, l.Secret = "test-app-test", jsonString(secret)
	}
	l.Parameter, l.Created, l.Live = jsonString(params), jsonString(created), jsonString(live)
	configKeys := map[string]any{}
	for _, m := range regexp.MustCompile(`\{(\w+)\}`).FindAllStringSubmatch(cfg.Auth.Value, -1) {
		configKeys[m[1]] = "test-" + m[1]
	}
	l.Config = jsonString(configKeys)
	return l, nil
}

var testTemplate = template.Must(template.New("test").Funcs(template.FuncMap{"quote": func(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}}).Parse(`import (
	"encoding/json"
	"vela/test"
)

// Generated by vela def gen-openapi: a create, a clean read{{if .DriftField}}, drift{{end}} and a delete,
// answered with objects built from the document's schemas. Extend it with the cases your API needs.

_created: {{.Created}}
_live: {{.Live}}

{{quote .Name}}: test.#CompositionRun & {
	definition: {{quote .Name}}
	packages: [{{quote .Package}}]
	parameter: {{.Parameter}}
	mocks: "vela/config": "#ReadConfig": {$returns: config: {{.Config}}}
	steps: [{
		mocks: "vela/http": "#Do": [
{{- if .Lookup}}
			{$params: method: "GET", times: 1, $returns: {statusCode: 404, body: ""}},
{{- end}}
			{$params: method: {{quote .CreateMethod}}, $returns: {statusCode: {{.CreateStatus}}, body: json.Marshal(_created)}},
{{- if .UpdateMethod}}
			{$params: method: {{quote .UpdateMethod}}, $returns: {statusCode: 200, body: json.Marshal(_live)}},
{{- end}}
			{$params: method: "GET", $returns: {statusCode: 200, body: json.Marshal(_live)}},
		]
		expect: {
			settled: true
			healthy: true
			records: [{kind: {{quote .Name}}}]
{{- if .Secret}}
			secrets: {{quote .SecretName}}: {{.Secret}}
{{- end}}
		}
	}, {
		command: "plan"
		after:   {{quote .ReadInterval}}
		mocks: "vela/http": "#Do": {$params: method: "GET", $returns: {statusCode: 200, body: json.Marshal(_live)}}
		expect: plan: changes: []
{{- if .DriftField}}
	}, {
		after: {{quote .ReadInterval}}
		mocks: "vela/http": "#Do": {$params: method: "GET", $returns: {statusCode: 200, body: json.Marshal({{.Drifted}})}}
		expect: drift: [{{quote .DriftField}}]
{{- end}}
	}, {
		command: "delete"
		mocks: "vela/http": "#Do": {$params: method: {{quote .DeleteMethod}}, $returns: {statusCode: {{.DeleteStatus}}, body: ""}}
		expect: {
			deleted: true
			secrets: {} @exact()
		}
	}]
}{{if .Pending}} @pending({{.Pending}}){{end}}
`))

// sampler builds sample values from schemas: an example where the document
// gives one, else one of its type, every string distinct so no value is a
// substring of another a Secret holds.
type sampler struct {
	sensitive map[string]bool
}

// object samples a top-level object; nested ones stop at depth 3, so a
// schema that holds itself still has a finite sample.
func (s sampler) object(path string, schema *openapi3.Schema) map[string]any {
	return s.fields(path, schema, 1)
}

func (s sampler) fields(path string, schema *openapi3.Schema, depth int) map[string]any {
	out := map[string]any{}
	if schema == nil {
		return out
	}
	for _, k := range sortedKeys(schema.Properties) {
		if p := schema.Properties[k]; p != nil && p.Value != nil {
			out[k] = s.value(join(path, k), p.Value, depth)
		}
	}
	return out
}

func (s sampler) value(path string, schema *openapi3.Schema, depth int) any {
	if s.sensitive[path] {
		return "s3cret-" + strings.ReplaceAll(path, ".", "-") + "-0001"
	}
	if schema.Example != nil {
		return schema.Example
	}
	if len(schema.Enum) > 0 {
		return schema.Enum[0]
	}
	switch {
	case schema.Type.Is("integer"), schema.Type.Is("number"):
		return 1
	case schema.Type.Is("boolean"):
		return true
	case schema.Type.Is("array"):
		if schema.Items == nil || schema.Items.Value == nil || depth > 3 {
			return []any{}
		}
		return []any{s.value(path, schema.Items.Value, depth+1)}
	case schema.Type.Is("object"):
		if depth > 3 {
			return map[string]any{}
		}
		return s.fields(path, schema, depth+1)
	case schema.Format == "date-time":
		return "2026-01-01T00:00:00Z"
	}
	return "sample-" + strings.ReplaceAll(path, ".", "-")
}

func isScalar(s *openapi3.Schema) bool {
	return !s.Type.Is("array") && !s.Type.Is("object")
}

// other is a value of schema that is not v.
func other(schema *openapi3.Schema, v any) any {
	for _, e := range schema.Enum {
		if fmt.Sprint(e) != fmt.Sprint(v) {
			return e
		}
	}
	switch x := v.(type) {
	case bool:
		return !x
	case int:
		return x + 1
	case float64:
		return x + 1
	}
	return fmt.Sprint(v) + "-changed"
}

func successStatus(op *openapi3.Operation, fallback int) int {
	if op == nil || op.Responses == nil {
		return fallback
	}
	for code := 200; code < 300; code++ {
		if op.Responses.Status(code) != nil {
			return code
		}
	}
	return fallback
}

func setPath(m map[string]any, path string, v any) {
	parts := strings.Split(path, ".")
	for _, p := range parts[:len(parts)-1] {
		next, ok := m[p].(map[string]any)
		if !ok {
			next = map[string]any{}
			m[p] = next
		}
		m = next
	}
	m[parts[len(parts)-1]] = v
}

func getPath(m map[string]any, path string) any {
	var cur any = m
	for _, p := range strings.Split(path, ".") {
		obj, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = obj[p]
	}
	return cur
}

func join(path, k string) string {
	if path == "" {
		return k
	}
	return path + "." + k
}

func inList(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func or(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

func jsonString(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
