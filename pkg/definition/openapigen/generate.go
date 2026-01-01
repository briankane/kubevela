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
	"slices"
	"strings"
	"text/template"
	"time"

	"cuelang.org/go/cue/format"
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/oam-dev/kubevela/pkg/definition/cachekey"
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

// Generate writes one composition ComponentDefinition per resource in cfg and
// one SourceDefinition per source, keyed by definition name. Each calls the functions of the Package
// GeneratePackage writes.
func Generate(doc *openapi3.T, cfg *Config) (map[string][]byte, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	if baseURL(doc, cfg) == "" {
		return nil, fmt.Errorf("no baseURL in the config and no server in the document")
	}
	auth := authHeader(cfg, "config")
	out := map[string][]byte{}
	for _, name := range sortedKeys(cfg.Resources) {
		data, err := resourceData(doc, cfg, name, cfg.Resources[name])
		if err != nil {
			return nil, fmt.Errorf("resource %s: %w", name, err)
		}
		data.API = cfg.API
		data.Auth = auth
		data.Scheme = cfg.Auth.Scheme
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
	if len(cfg.Sources) > 0 {
		rules, err := cachekey.LoadRules()
		if err != nil {
			return nil, err
		}
		for _, name := range sortedKeys(cfg.Sources) {
			if _, taken := out[name]; taken {
				return nil, fmt.Errorf("source %s: a resource has that name", name)
			}
			src, err := generateSource(doc, cfg, name, cfg.Sources[name], rules)
			if err != nil {
				return nil, fmt.Errorf("source %s: %w", name, err)
			}
			out[name] = src
		}
	}
	return out, nil
}

type definitionData struct {
	Name, Description, API, Source string
	ImportPath, Pkg                string
	Auth                           kv
	// Scheme is set when the provider applies the credentials.
	Scheme string

	Parameters []field

	Get, Create, Update, Remove string

	Lookup []kv
	ID     []kv
	// LiveID is ID read from live, which an update straight after the
	// create addresses the new object by.
	LiveID  []kv
	Out     []kv
	ReadOut []kv

	// UpdateBody are the update's fields the read returns, compared with
	// live; Unread the rest, sent without comparing, and UnreadAfterCreate
	// those of them the create does not carry.
	CreateBody, UpdateBody    []string
	Unread, UnreadAfterCreate []string

	// Secret are the sensitive fields, keyed by their Secret key, as paths
	// into state; ReadSecret the same into live.
	Secret, ReadSecret []kv

	// IdempotencyHeader carries context.createKey with the create.
	IdempotencyHeader string
	// Async is set when the create may answer 202: PollDone, PollFailed and
	// PollResult are CUE in terms of polled.
	Async, AsyncStatus               bool
	PollDone, PollFailed, PollResult string
	// MayRepeat is set when a repeated create would make a second object.
	MayRepeat bool
	// Sets are the desired lists the document says hold unique items, so
	// their order means nothing.
	Sets string

	// HealthField is the CUE path into live of the field health reads.
	HealthField     string
	Healthy, Failed string
	ReadInterval    string
	DeletePolicy    *DeletePolicy
}

type kv struct{ Key, Value string }

func resourceData(doc *openapi3.T, cfg *Config, name string, res Resource) (*definitionData, error) {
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
	delOp, err := lookupOperation(doc, del)
	if err != nil {
		return nil, err
	}
	pkg := cfg.Package.cuePackage()
	d := &definitionData{Name: name, ImportPath: cfg.Package.Path, Pkg: pkg}
	byID := func(p string) string { return "_id." + label(p) }
	d.Get = call(pkg, read, readOp, byID, "")
	d.Remove = call(pkg, del, delOp, byID, "")
	d.Create = call(pkg, create, createOp, func(p string) string { return "parameter." + label(p) }, "_createBody")
	opIDs := []string{createOp.OperationID, readOp.OperationID}

	createBody := requestSchema(createOp)
	var updateBody *openapi3.Schema
	var update operation
	var updateOp *openapi3.Operation
	byTarget := func(p string) string { return "_target." + label(p) }
	if res.Update != "" {
		update, _ = parseOperation(res.Update)
		updateOp, err = lookupOperation(doc, update)
		if err != nil {
			return nil, err
		}
		updateBody = requestSchema(updateOp)
		d.Update = call(pkg, update, updateOp, byTarget, "_desired")
		opIDs = append(opIDs, updateOp.OperationID)
	}
	opIDs = append(opIDs, delOp.OperationID)

	// Parameters: the create path's own parameters, the create body, then
	// what only the update body has (set by an update straight after create).
	pathParams := pathParameters(createOp)
	for _, p := range create.params() {
		f := field{name: p, typ: pathParamType(pathParams[p])}
		if pp := pathParams[p]; pp != nil {
			f.doc = usage(pp.Description)
		}
		d.Parameters = append(d.Parameters, f)
	}
	sensitive, err := sensitiveFields(res, createOp, readOp)
	if err != nil {
		return nil, err
	}
	taken := map[string]bool{"credentials": true, "baseURL": cfg.Auth.Scheme != "", "secretName": len(sensitive) > 0}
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
	readFields := map[string]bool{}
	if rs := responseSchema(readOp); rs != nil {
		for k := range rs.Properties {
			readFields[k] = true
		}
	}
	created := map[string]bool{}
	for _, f := range d.CreateBody {
		created[f] = true
	}
	if updateBody != nil {
		for _, f := range fieldsOf(updateBody, 1, nil) {
			switch {
			// A read with no declared fields may return any of them.
			case len(readFields) == 0 || readFields[f.name]:
				d.UpdateBody = append(d.UpdateBody, f.name)
			default:
				d.Unread = append(d.Unread, f.name)
				if !created[f.name] {
					d.UnreadAfterCreate = append(d.UnreadAfterCreate, f.name)
				}
			}
			if taken[f.name] {
				continue
			}
			f.optional = true
			f.doc = sentence(f.doc, "Set by an update after the resource is created.")
			d.Parameters = append(d.Parameters, f)
			taken[f.name] = true
		}
		if len(d.Unread) > 0 {
			d.Update = call(pkg, update, updateOp, byTarget, "_updateBody")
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
	for _, id := range d.ID {
		if rest, ok := strings.CutPrefix(id.Value, "state"); ok {
			id.Value = "live" + rest
		}
		d.LiveID = append(d.LiveID, id)
	}
	for _, k := range sortedKeys(res.ID) {
		if sensitive[res.ID[k]] {
			return nil, fmt.Errorf("id %s names %s, which is sensitive: it would be kept in the record", k, res.ID[k])
		}
	}
	for _, k := range sortedKeys(res.Outputs) {
		if sensitive[res.Outputs[k]] {
			return nil, fmt.Errorf("output %s names %s, which is sensitive: it goes to the Secret, and secretName is the output naming it", k, res.Outputs[k])
		}
		if k == "secretName" && len(sensitive) > 0 {
			return nil, fmt.Errorf("output secretName is taken: it names the Secret the sensitive fields go to")
		}
		expr, err := responsePath(readResponse, res.Outputs[k])
		if err != nil {
			return nil, fmt.Errorf("output %s: %w", k, err)
		}
		d.Out = append(d.Out, kv{label(k), expr})
		d.ReadOut = append(d.ReadOut, kv{label(k), "live" + strings.TrimPrefix(expr, "state")})
	}

	keys := map[string]string{}
	for _, path := range sortedKeys(sensitive) {
		key := path[strings.LastIndex(path, ".")+1:]
		if other, ok := keys[key]; ok {
			return nil, fmt.Errorf("sensitive %s and %s would share the Secret key %s", other, path, key)
		}
		keys[key] = path
		ref := "state"
		for _, part := range strings.Split(path, ".") {
			ref += "." + label(part)
		}
		d.Secret = append(d.Secret, kv{key, ref})
		d.ReadSecret = append(d.ReadSecret, kv{key, "live" + strings.TrimPrefix(ref, "state")})
	}

	var sets []string
	for _, body := range []*openapi3.Schema{updateBody, createBody} {
		if body == nil {
			continue
		}
		for _, name := range sortedKeys(body.Properties) {
			prop := body.Properties[name]
			if prop != nil && prop.Value != nil && prop.Value.Type.Is("array") && prop.Value.UniqueItems && !slices.Contains(sets, name) {
				sets = append(sets, name)
			}
		}
	}
	if len(sets) > 0 {
		d.Sets = cueList(sets)
	}
	d.IdempotencyHeader = res.IdempotencyKey
	if d.IdempotencyHeader == "" {
		d.IdempotencyHeader = idempotencyHeader(createOp)
	}
	d.MayRepeat = len(res.Lookup) == 0 && d.IdempotencyHeader == ""
	if err := asyncData(d, res, createOp); err != nil {
		return nil, err
	}

	if h := res.Health; h != nil {
		expr, err := responsePath(readResponse, h.Field)
		if err != nil {
			return nil, fmt.Errorf("health: %w", err)
		}
		d.HealthField = "live" + strings.TrimPrefix(expr, "state")
		d.Healthy, d.Failed = cueList(h.Healthy), cueList(h.Failed)
	}
	d.ReadInterval = res.ReadInterval
	if p := res.OnDeleteFailure; p != nil {
		if _, err := time.ParseDuration(p.Timeout); err != nil {
			return nil, fmt.Errorf("onDeleteFailure.timeout: %w", err)
		}
		if p.OnTimeout != "orphan" {
			return nil, fmt.Errorf("onDeleteFailure.onTimeout must be orphan, not %q", p.OnTimeout)
		}
		d.DeletePolicy = p
	}
	d.Description = res.Description
	if d.Description == "" {
		d.Description = usage(readOp.Summary)
	}
	d.Source = fmt.Sprintf("%s %s (%s)", doc.Info.Title, doc.Info.Version, strings.Join(opIDs, ", "))
	return d, nil
}

// idempotencyHeader is the create's header parameter taking an idempotency
// key, empty when it has none.
func idempotencyHeader(op *openapi3.Operation) string {
	for _, p := range op.Parameters {
		if p == nil || p.Value == nil || p.Value.In != openapi3.ParameterInHeader {
			continue
		}
		switch strings.ToLower(p.Value.Name) {
		case "idempotency-key", "x-idempotency-key":
			return p.Value.Name
		}
	}
	return ""
}

// asyncData sets how the operation a create answered 202 started is read.
func asyncData(d *definitionData, res Resource, createOp *openapi3.Operation) error {
	accepts := createOp.Responses != nil && createOp.Responses.Status(202) != nil
	if res.Async != nil && !accepts {
		return fmt.Errorf("async is set, and the create has no 202 response")
	}
	if !accepts {
		return nil
	}
	d.Async, d.PollDone, d.PollFailed, d.PollResult = true, "true", "false", "polled"
	a := res.Async
	if a == nil {
		return nil
	}
	if st := a.Status; st != nil {
		if st.Field == "" || len(st.Healthy) == 0 {
			return fmt.Errorf("async.status needs a field and at least one done value")
		}
		d.AsyncStatus = true
		// Each guarded by a comprehension: && does not stop CUE reading a
		// field a running operation does not have yet.
		ref := "polled" + dotted(st.Field)
		d.PollDone = fmt.Sprintf("[if %s != _|_ {list.Contains(%s, %s)}, false][0]", ref, cueList(st.Healthy), ref)
		if len(st.Failed) > 0 {
			d.PollFailed = fmt.Sprintf("[if %s != _|_ {list.Contains(%s, %s)}, false][0]", ref, cueList(st.Failed), ref)
		}
	}
	if a.Result != "" {
		ref := "polled" + dotted(a.Result)
		d.PollResult = fmt.Sprintf("[if %s != _|_ {%s}, {}][0]", ref, ref)
	}
	return nil
}

// dotted is a dotted path as CUE selectors, each label quoted where needed.
func dotted(path string) string {
	var b strings.Builder
	for _, part := range strings.Split(path, ".") {
		b.WriteString("." + label(part))
	}
	return b.String()
}

// Warnings are what generation cannot guard against, one line each.
func Warnings(doc *openapi3.T, cfg *Config) []string {
	var out []string
	for _, name := range sortedKeys(cfg.Resources) {
		d, err := resourceData(doc, cfg, name, cfg.Resources[name])
		if err != nil || !d.MayRepeat {
			continue
		}
		out = append(out, fmt.Sprintf("%s: the server assigns its identity and its create takes no idempotency key, "+
			"so a create sent again after a lost answer makes a second one; set idempotencyKey if the API takes one", name))
	}
	return out
}

// sensitiveFields are the response paths whose values go to a Secret: those
// the config lists, which must be in the create or read response, and the
// top-level fields either marks format: password.
func sensitiveFields(res Resource, createOp, readOp *openapi3.Operation) (map[string]bool, error) {
	out := map[string]bool{}
	schemas := []*openapi3.Schema{responseSchema(createOp), responseSchema(readOp)}
	for _, s := range schemas {
		if s == nil {
			continue
		}
		for name, prop := range s.Properties {
			if prop != nil && prop.Value != nil && prop.Value.Format == "password" {
				out[name] = true
			}
		}
	}
	for _, path := range res.Sensitive {
		found := false
		for _, s := range schemas {
			if _, err := responsePath(s, path); err == nil && s != nil {
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("sensitive %s is in neither the create nor the read response", path)
		}
		out[path] = true
	}
	return out, nil
}

// call writes a call of the package's function for an operation, its path
// parameters filled by value and its body, if any, from body.
func call(pkg string, o operation, op *openapi3.Operation, value func(string) string, body string) string {
	var b strings.Builder
	b.WriteString(pkg + "." + functionName(o, op) + " & {client: _client")
	if params := o.params(); len(params) > 0 {
		parts := make([]string, 0, len(params))
		for _, p := range params {
			parts = append(parts, label(p)+": "+value(p))
		}
		b.WriteString(", path: {" + strings.Join(parts, ", ") + "}")
	}
	if body != "" {
		b.WriteString(", body: " + body)
	}
	b.WriteString("}")
	return b.String()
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
// it as a CUE reference into state.
func responsePath(s *openapi3.Schema, path string) (string, error) {
	parts := strings.Split(path, ".")
	ref := "state"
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

func cueList(vals []string) string {
	q := make([]string, 0, len(vals))
	for _, v := range vals {
		q = append(q, quote(v))
	}
	return "[" + strings.Join(q, ", ") + "]"
}

var cueInterpolationSafe = regexp.MustCompile(`[\\"]`)

var credentialKey = regexp.MustCompile(`\{([A-Za-z0-9_-]+)\}`)

// authHeader is the credential header as a CUE field, its value read from
// the Config through _cred, whose returns hold the Config's values under
// field: config for vela/config's #ReadConfig, properties for
// vela/velaconfig's #Read.
func authHeader(cfg *Config, field string) kv {
	h := cfg.Auth.Header
	if h == "" {
		h = "Authorization"
	}
	value := credentialKey.ReplaceAllStringFunc(quote(cfg.Auth.Value), func(m string) string {
		return `\(_cred.$returns.` + field + `[` + quote(m[1:len(m)-1]) + `])`
	})
	return kv{label(h), value}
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
{{- if .Async}}
{{- if .AsyncStatus}}
	"list"
{{- end}}
	"regexp"
{{- end}}
{{- if or .Secret .Async}}
	"strings"
{{- end}}
	"vela/composition"
{{- if not .Scheme}}
	"vela/config"
{{- end}}
	{{.Pkg}} {{quote .ImportPath}}
)

{{quote .Name}}: {
	type:        "component"
	description: {{quote .Description}}
	annotations: {
		"composition.oam.dev/api":            {{quote .API}}
		"composition.oam.dev/generated-from": {{quote .Source}}
{{- if .MayRepeat}}
		// The server assigns the identity and the create takes no idempotency key.
		"composition.oam.dev/create-may-repeat": "true"
{{- end}}
	}
	attributes: {
		type: "composition"
		workload: type: "autodetects.core.oam.dev"
		// Judged from what #read last kept, never by calling out.
		status: {
			healthPolicy: #"""
{{- if .HealthField}}
				_health: *context.observed.keep.health | ""
				isHealth: context.observed.exists && len([for s in {{.Healthy}} if s == _health {s}]) > 0
				failed: len([for s in {{.Failed}} if s == _health {s}]) > 0
{{- else}}
				isHealth: context.observed.exists
				failed: false
{{- end}}
				"""#
			customStatus: #"""
				message: [
					if !context.observed.exists {"Not found"},
					if len(context.observed.drift) == 1 {"1 field drifted"},
					if len(context.observed.drift) > 1 {"\(len(context.observed.drift)) fields drifted"},
{{- if .HealthField}}
					if context.observed.keep.health != _|_ {"\(context.observed.keep.health)"},
{{- end}}
					"Ready",
				][0]
				"""#
		}
	}
}

template: {
	parameter: {
{{- if .Scheme}}
		// +usage=Name of the {{.Scheme}} Config in this namespace holding the API credentials
		credentials: string
		// +usage=Where the API is served, when not at the document's server, such as a self-hosted install: the whole server address, with the API's path (such as https://git.example.com/api/v1)
		baseURL?: string
{{- else}}
		// +usage=Name of the Config in this namespace holding the API credential, and optionally a baseURL: the whole server address, with the API's path (such as https://git.example.com/api/v1)
		credentials: string
{{- end}}
{{- if .Secret}}
		// +usage=Name of the Secret the sensitive fields ({{range $i, $s := .Secret}}{{if $i}}, {{end}}{{$s.Key}}{{end}}) are written to; <app>-<component> by default
		secretName?: string
{{- end}}
{{range .Parameters}}{{write .}}{{end}}	}
{{- if .Secret}}

	// Sensitive fields go to this Secret, never to outputs or the record.
	_secretName: [
		if parameter.secretName != _|_ {parameter.secretName},
		strings.Replace("\(context.appName)-\(context.path)", "/", "-", -1),
	][0]
{{- end}}
{{if .Scheme}}
	// The http provider applies the Config's credentials, so they never enter CUE.
	_client: {{.Pkg}}.#Client & {
		credentials: parameter.credentials
		if parameter.baseURL != _|_ {
			base: parameter.baseURL
		}
	}
{{else}}
	_cred: config.#ReadConfig & {$params: {name: parameter.credentials, namespace: context.appNamespace}}
	_client: {{.Pkg}}.#Client & {
		header: {{.Auth.Key}}: {{.Auth.Value}}
		// A baseURL in the Config points at another server, such as a
		// self-hosted install of the same API.
		if _cred.$returns.config.baseURL != _|_ {
			base: _cred.$returns.config.baseURL
		}
	}
{{end}}
	_recorded: [for r in context.records if r.kind == {{quote .Name}} {r.id}]
{{if .Lookup}}	// Found through its record once it has one, by name before.
	_lookup: {
{{range .Lookup}}		{{.Key}}: {{.Value}}
{{end}}	}
	_id: [for i in _recorded {i}, _lookup][0]
	_known: true
{{else}}	// The server assigns the identity, so only a record finds it.
	_id: [for i in _recorded {i}, {...}][0]
	_known: len(_recorded) > 0
{{end}}
	_createBody: {
{{range .CreateBody}}		if parameter.{{label .}} != _|_ { {{label .}}: parameter.{{label .}} }
{{end}}	}
	_desired: {
{{range .UpdateBody}}		if parameter.{{label .}} != _|_ { {{label .}}: parameter.{{label .}} }
{{end}}	}
{{- if .Unread}}
	// The update takes these and the read never returns them, so they are
	// sent when they change, never compared.
	_unread: {
{{range .Unread}}		if parameter.{{label .}} != _|_ { {{label .}}: parameter.{{label .}} }
{{end}}	}
	_updateBody: _desired & _unread
	_sent: [for r in context.records if r.kind == {{quote .Name}} if r.sent != _|_ {r.sent}, ""][0]
{{- end}}

{{- if .Async}}
	// A create answered 202 left its operation's Location as a record.
	_operation: [for r in context.records if r.kind == "{{.Name}}/operation" {r.id.url}, ""][0]
	_operationURL: [
		if strings.HasPrefix(_operation, "http") {_operation},
		regexp.Find(#"^https?://[^/]+"#, _client.base) + _operation,
	][0]
{{- end}}

	#apply: composition.#Resource & {
		kind:    {{quote .Name}}
		known:   _known
		desired: _desired
		// Under a drift policy that only observes, nothing is created or updated.
		changes: !context.observeOnly
{{- if .Sets}}
		sets: {{.Sets}}
{{- end}}
{{- if .Unread}}
		unread: _unread
		sent:   _sent
{{- if .UnreadAfterCreate}}
		followCreate: len([{{range $i, $f := .UnreadAfterCreate}}{{if $i}}, {{end}}if parameter.{{label $f}} != _|_ {true}{{end}}]) > 0
{{- end}}
{{- end}}
		#get:    {{.Get}}
		#create: {{.Create}}{{if .IdempotencyHeader}} & {$params: request: header: {{quote .IdempotencyHeader}}: context.createKey}{{end}}
{{- if .Async}}
		operation: _operation
		#poll:     {{.Pkg}}.#Call & {client: _client, $params: {method: "GET", url: _operationURL}}
		polled:     _
		pollDone:   {{.PollDone}}
		pollFailed: {{.PollFailed}}
		pollResult: {{.PollResult}}
{{- end}}
{{if .Update}}		// An update addresses the object by its record, or before it has
		// one by what the server returned for it.
		live: _
		_target: [for i in _recorded {i}, {
{{range .LiveID}}			{{.Key}}: {{.Value}}
{{end}}		}][0]
		#update: {{.Update}}
{{else}}		hasUpdate: false
{{end}}
		state: _
		id: {
{{range .ID}}			{{.Key}}: {{.Value}}
{{end}}		}
		outputs: {
{{range .Out}}			if {{.Value}} != _|_ { {{.Key}}: {{.Value}} }
{{end}}{{if .Secret}}			secretName: _secretName
{{end}}		}
{{- if .Secret}}
		secret: {
			name: _secretName
			data: {
{{range .Secret}}				if {{.Value}} != _|_ { {{quote .Key}}: "\({{.Value}})" }
{{end}}			}
		}
{{- end}}
	}

	#read: composition.#Observe & {
		known:   _known
		desired: _desired
{{- if .Sets}}
		sets: {{.Sets}}
{{- end}}
		#get:    {{.Get}}
{{- if .ReadInterval}}
		interval: {{quote .ReadInterval}}
{{- end}}
		live: _
{{- if .HealthField}}
		keep: {if {{.HealthField}} != _|_ {health: {{.HealthField}}}}
{{- end}}
		outputs: {
{{range .ReadOut}}			if {{.Value}} != _|_ { {{.Key}}: {{.Value}} }
{{end}}{{if .Secret}}			secretName: _secretName
{{end}}		}
{{- if .Secret}}
		secret: {
			name: _secretName
			data: {
{{range .ReadSecret}}				if {{.Value}} != _|_ { {{quote .Key}}: "\({{.Value}})" }
{{end}}			}
		}
{{- end}}
	}

	#delete: composition.#Remove & {
		recorded: len(_recorded) > 0
		#remove:  {{.Remove}}
{{- if .DeletePolicy}}
		timeout:   {{quote .DeletePolicy.Timeout}}
		onTimeout: {{quote .DeletePolicy.OnTimeout}}
{{- end}}
	}
}
`))
