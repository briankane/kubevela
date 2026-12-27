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
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
)

type cannedStore struct {
	read    velaprocess.SourceCacheRead
	err     error
	written []string
	touched []string
}

func (c *cannedStore) Read(context.Context, string, time.Duration) (velaprocess.SourceCacheRead, error) {
	return c.read, c.err
}

func (c *cannedStore) Write(_ context.Context, key, _ string, _ map[string]interface{}, _ velaprocess.SourceCacheWriteMeta) error {
	c.written = append(c.written, key)
	return nil
}

func (c *cannedStore) Touch(_ context.Context, key string) error {
	c.touched = append(c.touched, key)
	return nil
}

func TestACacheReadSinceATimeHoldsNothingOlder(t *testing.T) {
	asked := time.Date(2026, 8, 6, 2, 0, 10, 0, time.UTC)
	synced := func(at time.Time, ttl time.Duration) velaprocess.SourceCacheRead {
		return velaprocess.SourceCacheRead{Data: map[string]interface{}{"a": "b"}, Found: true, ExpiresAt: at.Add(ttl)}
	}
	for name, tc := range map[string]struct {
		read  velaprocess.SourceCacheRead
		ttl   time.Duration
		found bool
	}{
		"read before":                    {synced(asked.Add(-time.Minute), time.Hour), time.Hour, false},
		"in the same second, so unknown": {synced(asked.Add(700*time.Millisecond), time.Hour), time.Hour, false},
		"read after":                     {synced(asked.Add(time.Second), time.Hour), time.Hour, true},
		"with no expiry, so unknown":     {velaprocess.SourceCacheRead{Found: true}, time.Hour, false},
		"with no lifetime, so unknown":   {synced(asked.Add(time.Hour), time.Hour), 0, false},
		"not there":                      {velaprocess.SourceCacheRead{}, time.Hour, false},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := ReadSince(&cannedStore{read: tc.read}, asked).Read(context.Background(), "k", tc.ttl)
			require.NoError(t, err)
			require.Equal(t, tc.found, got.Found)
			if tc.found {
				require.Equal(t, tc.read, got)
			} else {
				require.Zero(t, got, "nothing a failed read could fall back on")
			}
		})
	}
}

func TestACacheReadSinceATimeIsOtherwiseTheCache(t *testing.T) {
	ctx, under := context.Background(), &cannedStore{err: errors.New("down")}
	s := ReadSince(under, time.Now())
	_, err := s.Read(ctx, "k", time.Hour)
	require.EqualError(t, err, "down")
	require.NoError(t, s.Write(ctx, "k", "bucket", nil, velaprocess.SourceCacheWriteMeta{}))
	require.NoError(t, s.(velaprocess.SourceCacheToucher).Touch(ctx, "k"))
	require.Equal(t, []string{"k"}, under.written)
	require.Equal(t, []string{"k"}, under.touched)
	require.Nil(t, ReadSince(nil, time.Now()))
}
