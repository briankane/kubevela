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
	"fmt"
	"regexp"
	"sort"
	"strings"
	"text/template"

	"cuelang.org/go/cue/format"
	"github.com/getkin/kin-openapi/openapi3"
)

// LoadSpec reads and resolves an OpenAPI 3 document.
func LoadSpec(path string) (*openapi3.T, error) {
	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = false
	doc, err := loader.LoadFromFile(path)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}
	return doc, nil
}

// Generate writes one composition ComponentDefinition per resource in cfg,
// keyed by definition name.
func Generate(doc *openapi3.T, cfg *Config) (map[string][]byte, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	base := cfg.BaseURL
	if base == "" && len(doc.Servers) > 0 {
		base = doc.Servers[0].URL
	}
	if base == "" {
		return nil, fmt.Errorf("no baseURL in the config and no server in the document")
	}
	header := headerFields(cfg)
	out := map[string][]byte{}
	for _, name := range sortedKeys(cfg.Resources) {
		res := cfg.Resources[name]
		data, err := resourceData(doc, name, res)
		if err != nil {
			return nil, fmt.Errorf("resource %s: %w", name, err)
		}
		data.API = cfg.API
		data.BaseURL = base
		data.Header = header
		var buf bytes.Buffer
		if err := definitionTemplate.Execute(&buf, data); err != nil {
			return nil, err
		}
		src, err := format.Source(buf.Bytes(), format.Simplify())
		if err != nil {
			return nil, fmt.Errorf("resource %s: generated CUE does not parse: %w\n%s", name, err, buf.String())
		}
		out[name] = src
	}
	return out, nil
}

type definitionData struct {
	Name, Description, API, Source, BaseURL string

	Header     []string
	Parameters []field

	CreateURL, ReadURL, UpdateURL, DeleteURL string
	CreateMethod, UpdateMethod               string
	CreateOK                                 int

	Lookup []kv
	ID     []kv
	Out    []kv

	CreateBody, UpdateBody []string
}

type kv struct{ Key, Value string }

func resourceData(doc *openapi3.T, name string, res Resource) (*definitionData, error) {
	create, _ := parseOperation(res.Create)
	read, _ := parseOperation(res.Read)
	del, _ := parseOperation(res.Delete)
	createOp, err := lookupOperation(doc, create)
	if err != nil {
		return nil, err
	}
	readOp, err := lookupOperation(doc, read)
	if err != nil {
		return nil, err
	}
	if _, err := lookupOperation(doc, del); err != nil {
		return nil, err
	}
	d := &definitionData{
		Name:         name,
		CreateMethod: create.Method,
		CreateOK:     successStatus(createOp),
	}
	opIDs := []string{createOp.OperationID, readOp.OperationID}

	createBody := requestSchema(createOp)
	var updateBody *openapi3.Schema
	if res.Update != "" {
		update, _ := parseOperation(res.Update)
		updateOp, err := lookupOperation(doc, update)
		if err != nil {
			return nil, err
		}
		updateBody = requestSchema(updateOp)
		d.UpdateMethod = update.Method
		d.UpdateURL = urlOf(update, func(p string) string { return "_id." + label(p) })
		opIDs = append(opIDs, updateOp.OperationID)
	}
	delOp, _ := lookupOperation(doc, del)
	opIDs = append(opIDs, delOp.OperationID)

	// Parameters: the create path's own parameters, the create body, then
	// what only the update body has (set by an update straight after create).
	pathParams := pathParameters(createOp)
	for _, p := range create.params() {
		f := field{name: p, typ: "string"}
		if pp := pathParams[p]; pp != nil {
			f.doc = usage(pp.Description)
		}
		d.Parameters = append(d.Parameters, f)
	}
	taken := map[string]bool{"credentials": true}
	for _, p := range create.params() {
		taken[p] = true
	}
	updatable := map[string]bool{}
	if updateBody != nil {
		for _, f := range fieldsOf(updateBody, 1, nil) {
			updatable[f.name] = true
		}
	}
	if createBody != nil {
		for _, f := range fieldsOf(createBody, 1, taken) {
			if updateBody != nil && !updatable[f.name] {
				f.doc = sentence(f.doc, "Only used when the resource is created.")
			}
			d.Parameters = append(d.Parameters, f)
			d.CreateBody = append(d.CreateBody, f.name)
			taken[f.name] = true
		}
	}
	if updateBody != nil {
		for _, f := range fieldsOf(updateBody, 1, nil) {
			d.UpdateBody = append(d.UpdateBody, f.name)
			if taken[f.name] {
				continue
			}
			f.optional = true
			f.doc = sentence(f.doc, "Set by an update after the resource is created.")
			d.Parameters = append(d.Parameters, f)
			taken[f.name] = true
		}
	}

	params := map[string]bool{}
	for _, f := range d.Parameters {
		params[f.name] = true
	}
	for _, k := range sortedKeys(res.Lookup) {
		v := res.Lookup[k]
		if !params[v] {
			return nil, fmt.Errorf("lookup %s names %s, which is not a parameter", k, v)
		}
		d.Lookup = append(d.Lookup, kv{label(k), "parameter." + label(v)})
	}
	readResponse := responseSchema(readOp)
	for _, k := range sortedKeys(res.ID) {
		v := res.ID[k]
		if name, ok := strings.CutPrefix(v, "parameter."); ok {
			if !params[name] {
				return nil, fmt.Errorf("id %s names %s, which is not a parameter", k, name)
			}
			d.ID = append(d.ID, kv{label(k), "parameter." + label(name)})
			continue
		}
		expr, err := responsePath(readResponse, v)
		if err != nil {
			return nil, fmt.Errorf("id %s: %w", k, err)
		}
		d.ID = append(d.ID, kv{label(k), expr})
	}
	for _, k := range sortedKeys(res.Outputs) {
		expr, err := responsePath(readResponse, res.Outputs[k])
		if err != nil {
			return nil, fmt.Errorf("output %s: %w", k, err)
		}
		d.Out = append(d.Out, kv{label(k), expr})
	}

	d.CreateURL = urlOf(create, func(p string) string { return "parameter." + label(p) })
	d.ReadURL = urlOf(read, func(p string) string { return "_id." + label(p) })
	d.DeleteURL = urlOf(del, func(p string) string { return "_id." + label(p) })

	d.Description = res.Description
	if d.Description == "" {
		d.Description = usage(readOp.Summary)
	}
	d.Source = fmt.Sprintf("%s %s (%s)", doc.Info.Title, doc.Info.Version, strings.Join(opIDs, ", "))
	return d, nil
}

func lookupOperation(doc *openapi3.T, o operation) (*openapi3.Operation, error) {
	item := doc.Paths.Value(o.Path)
	if item == nil {
		return nil, fmt.Errorf("no path %s in the document", o.Path)
	}
	op := item.GetOperation(o.Method)
	if op == nil {
		return nil, fmt.Errorf("no %s on %s in the document", o.Method, o.Path)
	}
	return op, nil
}

func jsonSchema(content openapi3.Content) *openapi3.Schema {
	for _, mime := range []string{"application/json", "application/merge-patch+json"} {
		if mt := content.Get(mime); mt != nil && mt.Schema != nil {
			return mt.Schema.Value
		}
	}
	return nil
}

func requestSchema(op *openapi3.Operation) *openapi3.Schema {
	if op.RequestBody == nil || op.RequestBody.Value == nil {
		return nil
	}
	return jsonSchema(op.RequestBody.Value.Content)
}

func responseSchema(op *openapi3.Operation) *openapi3.Schema {
	if op.Responses == nil {
		return nil
	}
	for code := 200; code < 300; code++ {
		if r := op.Responses.Status(code); r != nil && r.Value != nil {
			return jsonSchema(r.Value.Content)
		}
	}
	return nil
}

func successStatus(op *openapi3.Operation) int {
	if op.Responses != nil {
		for code := 200; code < 300; code++ {
			if op.Responses.Status(code) != nil {
				return code
			}
		}
	}
	return 200
}

func pathParameters(op *openapi3.Operation) map[string]*openapi3.Parameter {
	out := map[string]*openapi3.Parameter{}
	for _, p := range op.Parameters {
		if p != nil && p.Value != nil && p.Value.In == openapi3.ParameterInPath {
			out[p.Value.Name] = p.Value
		}
	}
	return out
}

// responsePath checks a dotted path against the response schema and writes
// it as a CUE reference into _state.
func responsePath(s *openapi3.Schema, path string) (string, error) {
	parts := strings.Split(path, ".")
	ref := "_state"
	for i, p := range parts {
		if s != nil {
			prop, ok := s.Properties[p]
			if !ok && len(s.AllOf) == 0 {
				return "", fmt.Errorf("%s is not in the response (at %s)", path, strings.Join(parts[:i+1], "."))
			}
			if prop != nil {
				s = prop.Value
			} else {
				s = nil
			}
		}
		ref += "." + label(p)
	}
	return ref, nil
}

var cueInterpolationSafe = regexp.MustCompile(`[\\"]`)

// urlOf writes an operation's path as a CUE string with its parameters
// interpolated, each path-escaped.
func urlOf(o operation, value func(string) string) string {
	var b strings.Builder
	b.WriteString(`"\(_api.base)`)
	rest := o.Path
	for {
		loc := pathParam.FindStringSubmatchIndex(rest)
		if loc == nil {
			b.WriteString(cueInterpolationSafe.ReplaceAllString(rest, `\$0`))
			break
		}
		b.WriteString(cueInterpolationSafe.ReplaceAllString(rest[:loc[0]], `\$0`))
		b.WriteString(`\(net.PathEscape(` + value(rest[loc[2]:loc[3]]) + `))`)
		rest = rest[loc[1]:]
	}
	b.WriteString(`"`)
	return b.String()
}

var credentialKey = regexp.MustCompile(`\{([A-Za-z0-9_-]+)\}`)

// headerFields are the request headers as CUE fields, the credential read
// from the Config through _api._cred.
func headerFields(cfg *Config) []string {
	h := cfg.Auth.Header
	if h == "" {
		h = "Authorization"
	}
	value := quote(cfg.Auth.Value)
	value = credentialKey.ReplaceAllStringFunc(value, func(m string) string {
		key := m[1 : len(m)-1]
		return `\(_cred.$returns.config[` + quote(key) + `])`
	})
	headers := map[string]string{"Content-Type": quote("application/json")}
	for k, v := range cfg.Headers {
		headers[k] = quote(v)
	}
	headers[h] = value
	keys := make([]string, 0, len(headers))
	for k := range headers {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, label(k)+": "+headers[k])
	}
	return out
}

var definitionTemplate = template.Must(template.New("definition").Funcs(template.FuncMap{
	"quote": quote,
	"label": label,
	"write": func(f field) string {
		var b strings.Builder
		f.write(&b)
		return b.String()
	},
}).Parse(`import (
	"encoding/json"
	"net"
	"vela/composition"
	"vela/config"
	"vela/http"
)

{{quote .Name}}: {
	type:        "component"
	description: {{quote .Description}}
	annotations: {
		"composition.oam.dev/api":            {{quote .API}}
		"composition.oam.dev/generated-from": {{quote .Source}}
	}
	attributes: workload: type: "autodetects.core.oam.dev"
}

template: {
	parameter: {
		// +usage=Name of the Config in this namespace holding the API credential, and optionally a baseURL
		credentials: string
{{range .Parameters}}{{write .}}{{end}}	}

	_api: {
		_cred: config.#ReadConfig & {$params: {name: parameter.credentials, namespace: context.namespace}}
		// A baseURL in the Config points the definition at another server, such
		// as a self-hosted install of the same API.
		base: *{{quote .BaseURL}} | string
		if _cred.$returns.config.baseURL != _|_ {
			base: _cred.$returns.config.baseURL
		}
		header: {
{{range .Header}}			{{.}}
{{end}}		}
	}

	_kind: {{quote .Name}}
	_recorded: [for r in context.records if r.kind == _kind {r.id}]
{{if .Lookup}}	_lookup: {
{{range .Lookup}}		{{.Key}}: {{.Value}}
{{end}}	}
	_id: [for i in _recorded {i}, _lookup][0]
	_known: true
{{else}}	// The server assigns the identity, so only a record finds the resource.
	_id: [for i in _recorded {i}, {...}][0]
	_known: len(_recorded) > 0
{{end}}
	_createBody: {
{{range .CreateBody}}		if parameter.{{label .}} != _|_ { {{label .}}: parameter.{{label .}} }
{{end}}	}
{{if .UpdateMethod}}
	_desired: {
{{range .UpdateBody}}		if parameter.{{label .}} != _|_ { {{label .}}: parameter.{{label .}} }
{{end}}	}
{{end}}
	_get: {
		url: {{.ReadURL}}
		request: header: _api.header
	}

	// Each call is a field that is always there, holding the call only when it
	// should run, so the fields after it can refer to it either way.

	// #apply converges the resource: find it, create it when missing, then
	// update what differs from the parameters.
	#apply: {
		current: {if _known {http.#Get & {$params: _get}}}
		_status: [if _known {current.$returns.statusCode}, 404][0]
		created: {if _status == 404 {http.#Do & {$params: {
			method: {{quote .CreateMethod}}
			url:    {{.CreateURL}}
			request: {header: _api.header, body: json.Marshal(_createBody)}
		}}}}
		_ok: [if _status == 404 {created.$returns.statusCode == {{.CreateOK}}}, _status == 200][0]
		_live: [
			if _ok if _status == 404 {json.Unmarshal(created.$returns.body)},
			if _ok if _status == 200 {json.Unmarshal(current.$returns.body)},
			{},
		][0]
{{if .UpdateMethod}}		diff: {if _ok {composition.#Diff & {$params: {desired: _desired, live: _live}}}}
		_changed: [if _ok {len(diff.$returns.fields) > 0}, false][0]
		updated: {if _changed {http.#Do & {$params: {
			method: {{quote .UpdateMethod}}
			url:    {{.UpdateURL}}
			request: {header: _api.header, body: json.Marshal(_desired)}
		}}}}
		_updatedOK: [if _changed {updated.$returns.statusCode < 300}, true][0]
		_state: [if _changed if _updatedOK {json.Unmarshal(updated.$returns.body)}, _live][0]
{{else}}		_changed:   false
		_updatedOK: true
		_state:     _live
{{end}}
		outputs: {if _ok {
{{range .Out}}			if {{.Value}} != _|_ { {{.Key}}: {{.Value}} }
{{end}}		}}
		record: {if _ok if _updatedOK {composition.#Record & {$params: {
			kind: _kind
			id: {
{{range .ID}}				{{.Key}}: {{.Value}}
{{end}}			}
			fields: outputs
		}}}}
		errs: [
			if _status != 200 && _status != 404 {"GET \(_get.url) returned \(_status)"},
			if _status == 404 if !_ok {"{{.CreateMethod}} \(created.$params.url) returned \(created.$returns.statusCode): \(created.$returns.body)"},
{{if .UpdateMethod}}			if !_updatedOK {"{{.UpdateMethod}} \(updated.$params.url) returned \(updated.$returns.statusCode): \(updated.$returns.body)"},
{{end}}		]
	}

	// #read observes only: whether the resource exists and which parameters
	// it no longer matches.
	#read: {
		current: {if _known {http.#Get & {$params: _get}}}
		exists: [if _known {current.$returns.statusCode == 200}, false][0]
{{if .UpdateMethod}}		diff: {if exists {composition.#Diff & {$params: {desired: _desired, live: json.Unmarshal(current.$returns.body)}}}}
		drift: [if exists {diff.$returns.fields}, []][0]
{{end}}	}

	// #delete removes what was recorded; something never recorded is not ours.
	#delete: {
		removed: {if len(_recorded) > 0 {http.#Delete & {$params: {
			url: {{.DeleteURL}}
			request: header: _api.header
		}}}}
		errs: [
			if len(_recorded) > 0 if removed.$returns.statusCode >= 300 && removed.$returns.statusCode != 404 {"DELETE \(removed.$params.url) returned \(removed.$returns.statusCode)"},
		]
	}
}
`))
