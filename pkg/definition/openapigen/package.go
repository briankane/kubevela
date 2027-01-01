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
	"path"
	"regexp"
	"sort"
	"strings"
	"text/template"
	"unicode"

	"cuelang.org/go/cue/format"
	"github.com/getkin/kin-openapi/openapi3"
	"sigs.k8s.io/yaml"
)

// Package names the cuex Package generated from the document.
type Package struct {
	// Path is the import path, such as github/repos.
	Path string `json:"path"`
	// Name is the Package object's name; Path with / as - by default.
	Name string `json:"name,omitempty"`
	// Tags adds every operation with one of these tags, beyond those the
	// resources use.
	Tags []string `json:"tags,omitempty"`
}

func (p Package) name() string {
	if p.Name != "" {
		return p.Name
	}
	return strings.ReplaceAll(p.Path, "/", "-")
}

// cuePackage is the CUE package name, the path's last element as an identifier.
func (p Package) cuePackage() string {
	return identifierOf(path.Base(p.Path))
}

func identifierOf(s string) string {
	s = nonIdentifier.ReplaceAllString(s, "_")
	if s == "" || !unicode.IsLetter(rune(s[0])) {
		s = "p" + s
	}
	return s
}

var nonIdentifier = regexp.MustCompile(`[^A-Za-z0-9_]+`)

// functionName is an operation's function: its operationId in PascalCase,
// or its method and path where it has none.
func functionName(o operation, op *openapi3.Operation) string {
	src := op.OperationID
	if src == "" {
		src = strings.ToLower(o.Method) + " " + pathParam.ReplaceAllString(o.Path, "by $1")
	}
	var b strings.Builder
	for _, word := range regexp.MustCompile(`[^A-Za-z0-9]+`).Split(src, -1) {
		if word == "" {
			continue
		}
		b.WriteString(strings.ToUpper(word[:1]) + word[1:])
	}
	name := b.String()
	if name == "" || !unicode.IsLetter(rune(name[0])) {
		name = "Op" + name
	}
	return "#" + name
}

type packageFunction struct {
	Name, Method, Summary, Path, URL string
	PathParams, QueryParams          []field
	Body                             string
	BodyRequired                     bool
}

type packageData struct {
	Package string
	// UsesNet says whether a function escapes a path or builds a query, so
	// the package imports net only when it uses it.
	UsesNet   bool
	BaseURL   string
	Headers   []string
	Functions []packageFunction
}

// packageOperations are the operations the package holds: those the
// resources and sources use, and every one tagged with a tag the config names.
func packageOperations(doc *openapi3.T, cfg *Config) ([]operation, error) {
	seen := map[operation]bool{}
	var out []operation
	add := func(o operation) {
		if !seen[o] {
			seen[o] = true
			out = append(out, o)
		}
	}
	for _, name := range sortedKeys(cfg.Resources) {
		r := cfg.Resources[name]
		for _, s := range []string{r.Create, r.Read, r.Update, r.Delete} {
			if s == "" {
				continue
			}
			o, err := parseOperation(s)
			if err != nil {
				return nil, err
			}
			if _, err := lookupOperation(doc, o); err != nil {
				return nil, fmt.Errorf("resource %s: %w", name, err)
			}
			add(o)
		}
	}
	for _, name := range sortedKeys(cfg.Sources) {
		o, err := parseOperation(cfg.Sources[name].Read)
		if err != nil {
			return nil, err
		}
		if _, err := lookupOperation(doc, o); err != nil {
			return nil, fmt.Errorf("source %s: %w", name, err)
		}
		add(o)
	}
	tags := map[string]bool{}
	for _, t := range cfg.Package.Tags {
		tags[t] = true
	}
	if len(tags) > 0 {
		paths := doc.Paths.Map()
		for _, p := range sortedKeys(paths) {
			ops := paths[p].Operations()
			for _, method := range sortedKeys(ops) {
				for _, t := range ops[method].Tags {
					if tags[t] {
						add(operation{Method: strings.ToUpper(method), Path: p})
						break
					}
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].Method < out[j].Method
	})
	return out, nil
}

// GeneratePackage writes the CUE of the Package: a #Client, and one function
// per operation that issues the call itself. A Package cannot import another
// package, vela/http included, so each function names the http provider
// directly, as a call to it would.
func GeneratePackage(doc *openapi3.T, cfg *Config) ([]byte, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	ops, err := packageOperations(doc, cfg)
	if err != nil {
		return nil, err
	}
	data := packageData{Package: cfg.Package.cuePackage(), BaseURL: baseURL(doc, cfg)}
	headers := map[string]string{"Content-Type": "application/json"}
	for k, v := range cfg.Headers {
		headers[k] = v
	}
	for _, k := range sortedKeys(headers) {
		data.Headers = append(data.Headers, label(k)+": *"+quote(headers[k])+" | string")
	}
	names := map[string]bool{}
	for _, o := range ops {
		op, _ := lookupOperation(doc, o)
		f := packageFunction{
			Name:    functionName(o, op),
			Method:  o.Method,
			Summary: usage(op.Summary),
			Path:    o.Path,
			URL:     functionURL(o),
		}
		if names[f.Name] {
			return nil, fmt.Errorf("two operations make function %s", f.Name)
		}
		names[f.Name] = true
		inPath := pathParameters(op)
		for _, p := range o.params() {
			pf := field{name: p, typ: pathParamType(inPath[p])}
			if pp := inPath[p]; pp != nil {
				pf.doc = usage(pp.Description)
			}
			f.PathParams = append(f.PathParams, pf)
		}
		for _, p := range op.Parameters {
			if p == nil || p.Value == nil || p.Value.In != openapi3.ParameterInQuery {
				continue
			}
			f.QueryParams = append(f.QueryParams, field{name: p.Value.Name, typ: queryType(p.Value.Schema), optional: !p.Value.Required, doc: usage(p.Value.Description)})
		}
		sort.Slice(f.QueryParams, func(i, j int) bool { return f.QueryParams[i].name < f.QueryParams[j].name })
		if body := requestSchema(op); body != nil {
			f.Body = cueType(&openapi3.SchemaRef{Value: body}, 1)
			f.BodyRequired = op.RequestBody.Value.Required
		}
		data.UsesNet = data.UsesNet || len(f.PathParams) > 0 || len(f.QueryParams) > 0
		data.Functions = append(data.Functions, f)
	}
	var buf bytes.Buffer
	if err := packageTemplate.Execute(&buf, data); err != nil {
		return nil, err
	}
	src, err := format.Source(buf.Bytes(), format.Simplify())
	if err != nil {
		return nil, fmt.Errorf("generated package does not parse: %w\n%s", err, buf.String())
	}
	return src, nil
}

// PackageObject wraps the package's CUE in a Package object to apply.
func PackageObject(cfg *Config, src []byte, namespace string) ([]byte, error) {
	obj := map[string]any{
		"apiVersion": "cue.oam.dev/v1alpha1",
		"kind":       "Package",
		"metadata":   map[string]any{"name": cfg.Package.name(), "namespace": namespace},
		"spec": map[string]any{
			"path":      cfg.Package.Path,
			"templates": map[string]string{cfg.Package.cuePackage() + ".cue": string(src)},
		},
	}
	return yaml.Marshal(obj)
}

// pathParamType is a path parameter's type: int where the document says
// integer, string otherwise.
func pathParamType(p *openapi3.Parameter) string {
	if p != nil && p.Schema != nil && p.Schema.Value != nil && p.Schema.Value.Type != nil && p.Schema.Value.Type.Is("integer") {
		return "int"
	}
	return "string"
}

func queryType(ref *openapi3.SchemaRef) string {
	t := cueType(ref, maxDepth)
	switch t {
	case "string", "int", "number", "bool":
		return t
	}
	if strings.Contains(t, "|") && !strings.Contains(t, "{") {
		return t
	}
	return "string"
}

func functionURL(o operation) string {
	var b strings.Builder
	b.WriteString(`"\(client.base)`)
	rest := o.Path
	for {
		loc := pathParam.FindStringSubmatchIndex(rest)
		if loc == nil {
			b.WriteString(cueInterpolationSafe.ReplaceAllString(rest, `\$0`))
			break
		}
		b.WriteString(cueInterpolationSafe.ReplaceAllString(rest[:loc[0]], `\$0`))
		b.WriteString(`\(net.PathEscape("\(path.` + label(rest[loc[2]:loc[3]]) + `)"))`)
		rest = rest[loc[1]:]
	}
	b.WriteString(`"`)
	return b.String()
}

func baseURL(doc *openapi3.T, cfg *Config) string {
	if cfg.BaseURL != "" {
		return cfg.BaseURL
	}
	if len(doc.Servers) > 0 {
		return doc.Servers[0].URL
	}
	return ""
}

var packageTemplate = template.Must(template.New("package").Funcs(template.FuncMap{
	"quote": quote,
	"write": func(f field) string {
		var b strings.Builder
		f.write(&b)
		return b.String()
	},
}).Parse(`package {{.Package}}

import (
	"encoding/json"
{{- if .UsesNet}}
	"net"
{{- end}}
	"strings"
)

// #Client is where and as whom a function calls: credentials names the Config
// the http provider applies, or the caller sets a credential header; base
// defaults to the document's server.
#Client: {
	base: *{{quote .BaseURL}} | string
	credentials?: string
	header: {
{{range .Headers}}		{{.}}
{{end}}		[string]: string
	}
}

// #Call is what every function shares: the call to the http provider and its
// decoded answer.
#Call: {
	#do:       "do"
	#provider: "http"
	client: #Client
	$params: {
		method: string
		url:    string
		request: {
			header: client.header
			body?:  string
			if client.credentials != _|_ {
				auth: config: client.credentials
			}
		}
		...
	}
	$returns: {
		statusCode?: int
		body?:       string
		header?: [string]: [...string]
		...
	}
	// status is the answer's status code.
	status: $returns.statusCode
	// response is the answer's body decoded, null when it has none or it is
	// not JSON.
	response: [if $returns.body != _|_ if json.Valid($returns.body) {json.Unmarshal($returns.body)}, null][0]
	// notJSON is set when the server answered a success with a body that is
	// not JSON, as a web page answers a baseURL that misses the API.
	notJSON: [if $returns.body != _|_ if status < 300 if $returns.body != "" {!json.Valid($returns.body)}, false][0]
	// reason is what the server said when it refused, or when its answer was
	// not JSON, cut to 300 characters; there only when it said something.
	_said: [if $returns.body != _|_ if status >= 300 || notJSON {strings.TrimSpace($returns.body)}, ""][0]
	if _said != "" {
		reason: [
			if len(strings.Runes(_said)) > 300 {strings.SliceRunes(_said, 0, 300) + "..."},
			_said,
		][0]
	}
	...
}
{{range .Functions}}
// {{.Name}}{{if .Summary}}: {{.Summary}}{{end}}
// {{.Method}} {{.Path}}
{{.Name}}: #Call & {
	client: _
{{if .PathParams}}	path: {
{{range .PathParams}}{{write .}}{{end}}	}
{{end}}{{if .QueryParams}}	query?: {
{{range .QueryParams}}{{write .}}{{end}}	}
{{end}}{{if .Body}}	body{{if not .BodyRequired}}?{{end}}: {{.Body}}
{{end}}	$params: {
		method: {{quote .Method}}
{{if .QueryParams}}		_query: [if query != _|_ {strings.Join([for k, v in query {"\(k)=\(net.QueryEscape("\(v)"))"}], "&")}, ""][0]
		url: [if _query != "" {{"{"}}{{.URL}} + "?" + _query}, {{.URL}}][0]
{{else}}		url: {{.URL}}
{{end}}{{if .Body}}		request: body: _encoded
{{end}}	}
{{- if .Body}}
	// Encoded here: inside request, body names request.body itself.
	_encoded: [if body != _|_ {json.Marshal(body)}, ""][0]
{{- end}}
}
{{end}}`))
