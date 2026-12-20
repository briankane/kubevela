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

// Call is a changing call a plan recorded.
type Call struct {
	Method string `json:"method"`
	URL    string `json:"url"`
}

// Plan collects the changing calls a run would have sent.
type Plan struct {
	mu    sync.Mutex
	calls []Call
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

type key struct{}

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
