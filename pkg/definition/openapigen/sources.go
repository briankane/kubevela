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

	"github.com/oam-dev/kubevela/pkg/definition/cachekey"
)

type sourceData struct {
	Name, Description, API, Source string
	ImportPath, Pkg                string
	Auth                           kv
	// Scheme is set when the provider applies the credentials.
	Scheme string

	Parameters []field
	Schema     []field
	CacheBy    []kv
	Get        string
	// Output is empty for the whole response.
	Output         []kv
	TTL, OnFailure string
}

// generateSource writes one SourceDefinition. The cache key is not written:
// it is inferred from the context the template reads and stamped when the
// definition is applied, as for any source.
func generateSource(doc *openapi3.T, cfg *Config, name string, src Source, rules *cachekey.Rules) ([]byte, error) {
	read, _ := parseOperation(src.Read)
	op, err := lookupOperation(doc, read)
	if err != nil {
		return nil, err
	}
	pkg := cfg.Package.cuePackage()
	d := &sourceData{
		Name: name, API: cfg.API, ImportPath: cfg.Package.Path, Pkg: pkg, Auth: authHeader(cfg, "properties"), Scheme: cfg.Auth.Scheme,
		Get:       call(pkg, read, op, func(p string) string { return "parameter." + label(p) }, ""),
		TTL:       src.TTL,
		OnFailure: src.OnStaleFailure,
	}
	if d.TTL == "" {
		d.TTL = "5m"
	}
	if d.OnFailure == "" {
		d.OnFailure = "use-stale"
	}
	pathParams := pathParameters(op)
	for _, p := range read.params() {
		f := field{name: p, typ: pathParamType(pathParams[p])}
		if pp := pathParams[p]; pp != nil {
			f.doc = usage(pp.Description)
		}
		d.Parameters = append(d.Parameters, f)
	}
	for _, c := range src.CacheBy {
		expr, err := contextRead(c)
		if err != nil {
			return nil, err
		}
		d.CacheBy = append(d.CacheBy, kv{quote(c), expr})
	}

	response := responseSchema(op)
	if len(src.Output) == 0 {
		d.Schema = responseFields(response)
	} else {
		for _, k := range sortedKeys(src.Output) {
			expr, err := responsePath(response, src.Output[k])
			if err != nil {
				return nil, fmt.Errorf("output %s: %w", k, err)
			}
			d.Output = append(d.Output, kv{label(k), "_get.response" + strings.TrimPrefix(expr, "state")})
			d.Schema = append(d.Schema, field{name: k, typ: responseType(response, src.Output[k]), optional: true})
		}
	}

	d.Description = src.Description
	if d.Description == "" {
		d.Description = usage(op.Summary)
	}
	d.Source = fmt.Sprintf("%s %s (%s)", doc.Info.Title, doc.Info.Version, op.OperationID)

	var buf bytes.Buffer
	if err := sourceTemplate.Execute(&buf, d); err != nil {
		return nil, err
	}
	out, err := format.Source(buf.Bytes(), format.Simplify())
	if err != nil {
		return nil, fmt.Errorf("generated CUE does not parse: %w\n%s", err, buf.String())
	}
	// The rules refuse what a source may not read; refuse it here rather
	// than at apply.
	if _, err := cachekey.Infer(string(out), rules); err != nil {
		return nil, fmt.Errorf("cacheBy: %w", err)
	}
	return out, nil
}

var indexedContext = regexp.MustCompile(`^([A-Za-z]+)\[([^\]]+)\]$`)

// contextRead writes a cacheBy entry as the read the cache-key rules attribute:
// cluster as context.cluster, appLabels[team] as context.appLabels["team"].
// An indexed read falls back to "" so a missing label is a value, not an error.
func contextRead(s string) (string, error) {
	if m := indexedContext.FindStringSubmatch(s); m != nil {
		return fmt.Sprintf("*context.%s[%s] | \"\"", m[1], quote(m[2])), nil
	}
	if !regexp.MustCompile(`^[A-Za-z]+$`).MatchString(s) {
		return "", fmt.Errorf("cacheBy %q is not a context field or field[key]", s)
	}
	return "context." + s, nil
}

// responseFields is a response's properties, every one optional: what the
// server returns is its own, including what it alone sets (readOnly).
func responseFields(s *openapi3.Schema) []field {
	if s == nil {
		return nil
	}
	names := make([]string, 0, len(s.Properties))
	for n := range s.Properties {
		names = append(names, n)
	}
	sort.Strings(names)
	out := make([]field, 0, len(names))
	for _, n := range names {
		p := s.Properties[n]
		if p == nil || p.Value == nil {
			continue
		}
		out = append(out, field{name: n, typ: cueType(p, 1), optional: true, doc: usage(p.Value.Description)})
	}
	return out
}

// responseType is the type at a dotted path of the response.
func responseType(s *openapi3.Schema, path string) string {
	var ref *openapi3.SchemaRef
	for _, p := range strings.Split(path, ".") {
		if s == nil {
			return "_"
		}
		ref = s.Properties[p]
		if ref == nil {
			return "_"
		}
		s = ref.Value
	}
	return cueType(ref, 1)
}

var sourceTemplate = template.Must(template.New("source").Funcs(template.FuncMap{
	"quote": quote,
	"write": func(f field) string {
		var b strings.Builder
		f.write(&b)
		return b.String()
	},
}).Parse(`import (
{{- if not .Scheme}}
	"vela/velaconfig"
{{- end}}
	{{.Pkg}} {{quote .ImportPath}}
)

{{quote .Name}}: {
	type:        "source"
	description: {{quote .Description}}
	annotations: {
		"composition.oam.dev/api":            {{quote .API}}
		"composition.oam.dev/generated-from": {{quote .Source}}
	}
}

template: {
	schema: {
{{range .Schema}}{{write .}}{{end}}	}

	storage: {
		storageTTL:     {{quote .TTL}}
		onStaleFailure: {{quote .OnFailure}}
	}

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
{{range .Parameters}}{{write .}}{{end}}	}
{{if .CacheBy}}
	// Entries are kept apart by every context field the template reads;
	// these are read for that alone.
	_cacheBy: {
{{range .CacheBy}}		{{.Key}}: {{.Value}}
{{end}}	}
{{end}}
{{- if .Scheme}}
	// The http provider applies the Config's credentials, so they never enter CUE.
	_client: {{.Pkg}}.#Client & {
		credentials: parameter.credentials
		if parameter.baseURL != _|_ {
			base: parameter.baseURL
		}
	}
{{- else}}
	_cred: velaconfig.#Read & {$params: {name: parameter.credentials, namespace: context.appNamespace}}
	_client: {{.Pkg}}.#Client & {
		header: {{.Auth.Key}}: {{.Auth.Value}}
		if _cred.$returns.properties.baseURL != _|_ {
			base: _cred.$returns.properties.baseURL
		}
	}
{{- end}}

	_get: {{.Get}}
	errs: [
		if _get.notJSON {"\(_get.$params.method) \(_get.$params.url) returned \(_get.status), not JSON: \(_get.reason)"},
		if _get.status != 200 if _get.reason != _|_ {"\(_get.$params.method) \(_get.$params.url) returned \(_get.status): \(_get.reason)"},
		if _get.status != 200 if _get.reason == _|_ {"\(_get.$params.method) \(_get.$params.url) returned \(_get.status)"},
	]
{{if .Output}}
	output: {
{{range .Output}}		if {{.Value}} != _|_ { {{.Key}}: {{.Value}} }
{{end}}	}
{{else}}
	output: _get.response
{{end -}}
}
`))
