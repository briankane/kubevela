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
	"sync"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// MemoryStore keeps entries in memory, for runs with no tracker to keep them
// in (tests, dry-run), keyed by path and Cluster.
type MemoryStore struct {
	mu      sync.Mutex
	entries map[[2]string]*v1beta1.CompositionEntry
}

// NewMemoryStore returns an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{entries: map[[2]string]*v1beta1.CompositionEntry{}}
}

// Get returns a copy of the entry, or nil.
func (s *MemoryStore) Get(path, cluster string) *v1beta1.CompositionEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e := s.entries[[2]string{path, Cluster(cluster)}]; e != nil {
		return e.DeepCopy()
	}
	return nil
}

// List returns a copy of every entry.
func (s *MemoryStore) List() []v1beta1.CompositionEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]v1beta1.CompositionEntry, 0, len(s.entries))
	for _, e := range s.entries {
		out = append(out, *e.DeepCopy())
	}
	return out
}

// Save keeps a copy of the entry.
func (s *MemoryStore) Save(_ context.Context, e *v1beta1.CompositionEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := e.DeepCopy()
	kept.Cluster = Cluster(e.Cluster)
	s.entries[[2]string{e.Path, kept.Cluster}] = kept
	return nil
}

// Remove drops the entry.
func (s *MemoryStore) Remove(_ context.Context, path, cluster string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.entries, [2]string{path, Cluster(cluster)})
	return nil
}
