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

// Package callmode says whether the calls a template makes may change what
// they call. The composition engine sets it; the guarded vela/http provider
// honours it, so no template can get it wrong.
package callmode

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"sync"
)

// Mode is how changing calls are treated. The zero Mode sends them.
type Mode struct {
	// ReadOnly, when set, is why changing calls are refused.
	ReadOnly string
	// Plan, when set, records changing calls instead of sending them.
	Plan *Plan
}

// Call is a changing call a plan recorded, with the part that made it.
type Call struct {
	Part   string `json:"-"`
	Method string `json:"method"`
	URL    string `json:"url"`
	// Body is a digest of what the call would send, so a plan's hash
	// differs with the values as well as the fields.
	Body string `json:"body,omitempty"`
}

// Plan collects the changing calls a run would have sent, and the fields
// each part found changed.
type Plan struct {
	mu     sync.Mutex
	calls  []Call
	fields map[string][]string
}

// Add records a call.
func (p *Plan) Add(c Call) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls = append(p.calls, c)
}

// Calls are the calls recorded so far, in order.
func (p *Plan) Calls() []Call {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]Call(nil), p.calls...)
}

// AddFields records fields a part found changed.
func (p *Plan) AddFields(part string, fields []string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.fields == nil {
		p.fields = map[string][]string{}
	}
	for _, f := range fields {
		if !slices.Contains(p.fields[part], f) {
			p.fields[part] = append(p.fields[part], f)
		}
	}
}

// Fields are the fields a part found changed.
func (p *Plan) Fields(part string) []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.fields[part]...)
}

type key struct{}

type partKey struct{}

// WithPart returns ctx naming the part whose calls follow.
func WithPart(ctx context.Context, part string) context.Context {
	return context.WithValue(ctx, partKey{}, part)
}

// PartFrom is the part ctx names, empty when none.
func PartFrom(ctx context.Context) string {
	p, _ := ctx.Value(partKey{}).(string)
	return p
}

// With returns ctx carrying m.
func With(ctx context.Context, m Mode) context.Context {
	return context.WithValue(ctx, key{}, m)
}

// From is the Mode ctx carries, the zero Mode when none.
func From(ctx context.Context) Mode {
	m, _ := ctx.Value(key{}).(Mode)
	return m
}

// Changes reports whether method changes what it is sent to: anything but
// GET, HEAD and OPTIONS.
func Changes(method string) bool {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case "", http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	}
	return true
}
