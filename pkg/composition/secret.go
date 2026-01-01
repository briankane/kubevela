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

package composition

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"

	"k8s.io/apimachinery/pkg/util/validation"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	compprovider "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/composition"
)

// Secrets writes and deletes the Secrets compositions keep sensitive values
// in. They are written straight to the placement's cluster, never through
// the ResourceTracker, which records every object it dispatches in full.
type Secrets interface {
	// Write creates or updates the Secret name in the placement's
	// namespace, refusing one the part did not write.
	Write(ctx context.Context, p Placement, owner SecretOwner, name string, data map[string]string) error
	// Delete deletes the Secret, gone already being no error.
	Delete(ctx context.Context, p Placement, owner SecretOwner, name string) error
}

// SecretOwner is the part a Secret is written for.
type SecretOwner struct {
	App, AppNamespace, Path string
}

// minSensitiveLen is the shortest sensitive value also refused inside a
// longer string, such as a password in a connection URL; shorter ones are
// refused only as whole values, since they turn up by chance.
const minSensitiveLen = 6

// sensitive is the values written to Secrets during one reconcile.
type sensitive struct {
	mu     sync.Mutex
	values []string
}

func (s *sensitive) add(data map[string]string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range data {
		if v != "" && !slices.Contains(s.values, v) {
			s.values = append(s.values, v)
		}
	}
}

// find is the dotted path of the first field of v holding a sensitive
// value, empty when none does.
func (s *sensitive) find(v any) string {
	if s == nil {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.values) == 0 {
		return ""
	}
	return s.findIn("", v)
}

func (s *sensitive) findIn(path string, v any) string {
	switch x := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			p := k
			if path != "" {
				p = path + "." + k
			}
			if found := s.findIn(p, x[k]); found != "" {
				return found
			}
		}
	case []any:
		for i, item := range x {
			if found := s.findIn(fmt.Sprintf("%s[%d]", path, i), item); found != "" {
				return found
			}
		}
	case string:
		for _, secret := range s.values {
			if x == secret || (len(secret) >= minSensitiveLen && strings.Contains(x, secret)) {
				if path == "" {
					return "(value)"
				}
				return path
			}
		}
	}
	return ""
}

// refuseSensitive is the error for what holds a value written to a Secret,
// naming the field and never the value.
func refuseSensitive(what, field string) error {
	return fmt.Errorf("%s: %s holds a value written to a Secret; sensitive values reach only the Secret", what, field)
}

// WriteSecret writes the Secret beside the placement, lists it in the entry
// so it is deleted with the part, and marks its values sensitive.
func (r *run) WriteSecret(ctx context.Context, in *compprovider.WriteSecretParams) (*compprovider.WriteSecretReturns, error) {
	if err := r.writeSecret(ctx, &in.Params); err != nil {
		return nil, err
	}
	return &compprovider.WriteSecretReturns{}, nil
}

func (r *run) writeSecret(ctx context.Context, s *compprovider.SecretVars) error {
	if errs := validation.IsDNS1123Subdomain(s.Name); len(errs) > 0 {
		return fmt.Errorf("#WriteSecret: %q is not a valid Secret name: %s", s.Name, strings.Join(errs, "; "))
	}
	if r.e.Secrets == nil {
		return fmt.Errorf("#WriteSecret: Secrets cannot be written here")
	}
	// Marked before the write, so nothing recorded alongside it slips
	// through while it is in flight.
	r.e.sensitiveValues().add(s.Data)
	if err := r.e.Secrets.Write(ctx, r.placement, r.e.secretOwner(r.entry), s.Name, s.Data); err != nil {
		return fmt.Errorf("#WriteSecret %s: %w", s.Name, err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if slices.Contains(r.entry.Secrets, s.Name) {
		return nil
	}
	r.entry.Secrets = append(r.entry.Secrets, s.Name)
	if err := r.e.Store.Save(ctx, r.entry); err != nil {
		r.err = err
		return err
	}
	return nil
}

func (e *Engine) secretOwner(entry *v1beta1.CompositionEntry) SecretOwner {
	return SecretOwner{App: e.App.Name, AppNamespace: e.App.Namespace, Path: entry.Path}
}

// sensitiveValues is the values marked sensitive so far, made on first use.
// One engine runs one part at a time, so the first use is never raced.
func (e *Engine) sensitiveValues() *sensitive {
	if e.secret == nil {
		e.secret = &sensitive{}
	}
	return e.secret
}

// deleteSecrets deletes the Secrets an entry's runs wrote.
func (e *Engine) deleteSecrets(ctx context.Context, entry *v1beta1.CompositionEntry) error {
	if len(entry.Secrets) == 0 || e.Secrets == nil {
		return nil
	}
	p := Placement{Cluster: entry.Cluster, Namespace: entry.Namespace}
	for _, name := range e.secretsOf(entry) {
		if err := e.Secrets.Delete(ctx, p, e.secretOwner(entry), name); err != nil {
			return fmt.Errorf("deleting Secret %s: %w", name, err)
		}
	}
	return nil
}
