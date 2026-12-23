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

package sources

import (
	"context"
	"time"

	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
)

// sinceStore is a cache that holds nothing read up to since.
type sinceStore struct {
	velaprocess.SourceCacheStore
	since time.Time
}

// ReadSince is store less whatever it read up to since: an entry that old, or whose age it cannot tell, is not there. What
// is read in its place is written to store, for every reader. An entry's age is known to the second.
func ReadSince(store velaprocess.SourceCacheStore, since time.Time) velaprocess.SourceCacheStore {
	if store == nil {
		return nil
	}
	return &sinceStore{SourceCacheStore: store, since: since}
}

// Read implements velaprocess.SourceCacheStore.
func (s *sinceStore) Read(ctx context.Context, cacheKey string, ttl time.Duration) (velaprocess.SourceCacheRead, error) {
	got, err := s.SourceCacheStore.Read(ctx, cacheKey, ttl)
	if err != nil || !got.Found {
		return got, err
	}
	if ttl <= 0 || !got.ExpiresAt.Add(-ttl).Truncate(time.Second).After(s.since) {
		return velaprocess.SourceCacheRead{}, nil
	}
	return got, nil
}

// Touch implements velaprocess.SourceCacheToucher.
func (s *sinceStore) Touch(ctx context.Context, cacheKey string) error {
	if t, ok := s.SourceCacheStore.(velaprocess.SourceCacheToucher); ok {
		return t.Touch(ctx, cacheKey)
	}
	return nil
}
