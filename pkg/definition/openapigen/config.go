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

// Package openapigen generates composition ComponentDefinitions from an
// OpenAPI document and a config naming which operations make up each resource.
package openapigen

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/kubevela/pkg/util/httpauth"
	"sigs.k8s.io/yaml"
)

// Config says which operations of an API make up each resource. The OpenAPI
// document alone cannot: nothing in it ties a POST on one path to the GET,
// PATCH and DELETE on another.
type Config struct {
	// API names the API. It prefixes nothing; it is recorded on each definition.
	API string `json:"api"`
	// BaseURL replaces the document's first server whole, path included.
	BaseURL string `json:"baseURL,omitempty"`
	// Auth says how a request's credentials are sent.
	Auth Auth `json:"auth"`
	// Headers are sent with every request.
	Headers map[string]string `json:"headers,omitempty"`
	// Package is the cuex Package generated from the document, which the
	// resources call.
	Package Package `json:"package"`
	// Resources are keyed by the definition name to generate.
	Resources map[string]Resource `json:"resources,omitempty"`
	// Sources are reads, keyed by the SourceDefinition name to generate.
	Sources map[string]Source `json:"sources,omitempty"`
}

// Health says how a resource reports its own state, for APIs whose objects
// exist before they are ready (a database "creating", then "available").
// Without it, a resource is healthy once it exists.
type Health struct {
	// Field is a dotted path into the read response.
	Field string `json:"field"`
	// Healthy are the values that mean ready.
	Healthy []string `json:"healthy"`
	// Failed are the values that mean it will not become ready by waiting.
	Failed []string `json:"failed,omitempty"`
}

// Source is one GET, generated as a SourceDefinition: a cached read an
// Application, a workflow step or a composition binds by name.
type Source struct {
	Description string `json:"description,omitempty"`
	Read        string `json:"read"`
	// TTL is how long a read stays fresh, 5m by default.
	TTL string `json:"ttl,omitempty"`
	// OnStaleFailure is what a failed refresh does with a stale value:
	// use-stale (the default) or fail.
	OnStaleFailure string `json:"onStaleFailure,omitempty"`
	// Output projects the response to these dotted paths, keyed by output
	// name; the whole response by default. Every value is stored, so smaller
	// is better.
	Output map[string]string `json:"output,omitempty"`
	// CacheBy names context fields that separate cache entries beyond the
	// credentials' namespace, as the cache-key rules spell them: cluster,
	// appLabels[team].
	CacheBy []string `json:"cacheBy,omitempty"`
}

// Auth says how a request's credentials are sent: by scheme, applied by the
// http provider from a sensitive Config so the secret never enters CUE, or
// as a header built from a readable Config.
type Auth struct {
	// Scheme is the credentials template the Config is made from, one of
	// httpauth.Schemes. The provider applies it; Header and Value are unused.
	Scheme string `json:"scheme,omitempty"`
	// Header is the header carrying the credential, Authorization by default.
	Header string `json:"header,omitempty"`
	// Value is the header's value; {key} is replaced by that key of the Config.
	Value string `json:"value,omitempty"`
}

// Resource is one resource's operations, each written "METHOD /path".
type Resource struct {
	Description string `json:"description,omitempty"`
	Create      string `json:"create"`
	Read        string `json:"read"`
	Update      string `json:"update,omitempty"`
	Delete      string `json:"delete"`
	// Lookup fills the item path from parameters, so an existing object is
	// found by name before anything is created. Values are parameter names.
	// Leave it out where the server assigns the identity; the resource is then
	// found only through its record.
	Lookup map[string]string `json:"lookup,omitempty"`
	// ID fills the item path once the resource exists, and is what the record
	// keeps. Values are dotted paths into the response body, or
	// parameter.<name> for what the response does not carry.
	ID map[string]string `json:"id"`
	// Outputs are dotted paths into the response body, keyed by output name.
	Outputs map[string]string `json:"outputs,omitempty"`
	// Sensitive are dotted paths into the create or read response whose
	// values go to a Secret, never to outputs or the record. Fields the
	// document marks format: password are sensitive without being listed.
	Sensitive []string `json:"sensitive,omitempty"`
	// Health reads readiness from the object; it exists is enough without.
	Health *Health `json:"health,omitempty"`
	// ReadInterval is how often #read runs once healthy, 5m by default.
	ReadInterval string `json:"readInterval,omitempty"`
	// OnDeleteFailure lets a failing #delete give up: left out, it holds
	// the Application until it succeeds.
	OnDeleteFailure *DeletePolicy `json:"onDeleteFailure,omitempty"`
	// IdempotencyKey is the header the create takes an idempotency key in,
	// so a create sent again after a lost answer makes nothing new. A
	// create header parameter named Idempotency-Key is used without it.
	IdempotencyKey string `json:"idempotencyKey,omitempty"`
	// Async says how to read the operation a create answered 202 starts,
	// from its Location. Without it, the operation is done once reading it
	// answers 200, and that answer is the object.
	Async *Async `json:"async,omitempty"`
}

// Async reads the operation a create answered 202 started.
type Async struct {
	// Status is the operation's field saying how it is going, with the
	// values that mean done and failed.
	Status *Health `json:"status,omitempty"`
	// Result is a dotted path to the object in the finished operation;
	// the whole answer by default.
	Result string `json:"result,omitempty"`
}

// DeletePolicy is how long a failing #delete keeps the Application, and what
// happens after.
type DeletePolicy struct {
	// Timeout is how long #delete may keep failing, such as 10m.
	Timeout string `json:"timeout"`
	// OnTimeout is orphan: the record is dropped and the object left behind.
	OnTimeout string `json:"onTimeout"`
}

// LoadConfig reads a Config from a YAML or JSON file.
func LoadConfig(path string) (*Config, error) {
	b, err := os.ReadFile(path) //nolint:gosec // the path is the caller's own config file
	if err != nil {
		return nil, err
	}
	cfg := &Config{}
	if err := yaml.UnmarshalStrict(b, cfg); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return cfg, cfg.validate()
}

var pathParam = regexp.MustCompile(`\{([^}]+)\}`)

// operation is a parsed "METHOD /path".
type operation struct {
	Method string
	Path   string
}

func parseOperation(s string) (operation, error) {
	method, path, ok := strings.Cut(strings.TrimSpace(s), " ")
	if !ok || !strings.HasPrefix(path, "/") {
		return operation{}, fmt.Errorf("%q is not \"METHOD /path\"", s)
	}
	return operation{Method: strings.ToUpper(method), Path: strings.TrimSpace(path)}, nil
}

func (o operation) params() []string {
	var out []string
	for _, m := range pathParam.FindAllStringSubmatch(o.Path, -1) {
		out = append(out, m[1])
	}
	return out
}

func (c *Config) validate() error {
	if c.Package.Path == "" {
		return fmt.Errorf("package.path is required")
	}
	switch {
	case c.Auth.Scheme != "" && c.Auth.Value != "":
		return fmt.Errorf("auth.scheme and auth.value are exclusive: a scheme is applied by the provider")
	case c.Auth.Scheme != "":
		if !slices.Contains(httpauth.Schemes, c.Auth.Scheme) {
			return fmt.Errorf("auth.scheme %q is not one of %s", c.Auth.Scheme, strings.Join(httpauth.Schemes, ", "))
		}
	case c.Auth.Value == "":
		return fmt.Errorf("auth.scheme or auth.value is required")
	}
	if len(c.Resources) == 0 && len(c.Sources) == 0 && len(c.Package.Tags) == 0 {
		return fmt.Errorf("no resources, no sources and no package tags")
	}
	for _, name := range sortedKeys(c.Sources) {
		src := c.Sources[name]
		o, err := parseOperation(src.Read)
		if err != nil {
			return fmt.Errorf("source %s: %w", name, err)
		}
		if o.Method != "GET" {
			return fmt.Errorf("source %s: %s is not a GET; a source only reads", name, src.Read)
		}
		if src.OnStaleFailure != "" && src.OnStaleFailure != "use-stale" && src.OnStaleFailure != "fail" {
			return fmt.Errorf("source %s: onStaleFailure is use-stale or fail, not %q", name, src.OnStaleFailure)
		}
	}
	for _, name := range sortedKeys(c.Resources) {
		r := c.Resources[name]
		for _, s := range []string{r.Create, r.Read, r.Delete} {
			if _, err := parseOperation(s); err != nil {
				return fmt.Errorf("resource %s: %w", name, err)
			}
		}
		if r.Update != "" {
			if _, err := parseOperation(r.Update); err != nil {
				return fmt.Errorf("resource %s: %w", name, err)
			}
		}
		if r.Health != nil && (r.Health.Field == "" || len(r.Health.Healthy) == 0) {
			return fmt.Errorf("resource %s: health needs a field and at least one healthy value", name)
		}
		read, _ := parseOperation(r.Read)
		for _, p := range read.params() {
			if _, ok := r.ID[p]; !ok {
				return fmt.Errorf("resource %s: id has no value for %s in %s", name, p, read.Path)
			}
			if r.Lookup != nil {
				if _, ok := r.Lookup[p]; !ok {
					return fmt.Errorf("resource %s: lookup has no value for %s in %s", name, p, read.Path)
				}
			}
		}
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
