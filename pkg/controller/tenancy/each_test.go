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

package tenancy

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestEach(t *testing.T) {
	items := make([]int, 100)
	var done, now, most atomic.Int32
	require.NoError(t, each(context.Background(), items, func(context.Context, int) error {
		if n := now.Add(1); n > most.Load() {
			most.Store(n)
		}
		time.Sleep(time.Millisecond)
		now.Add(-1)
		done.Add(1)
		return nil
	}))
	require.EqualValues(t, 100, done.Load())
	require.LessOrEqual(t, most.Load(), int32(atOnce))
	require.Greater(t, most.Load(), int32(1))

	refused := errors.New("refused")
	done.Store(0)
	require.ErrorIs(t, each(context.Background(), items, func(context.Context, int) error { done.Add(1); return refused }), refused)
	require.Less(t, done.Load(), int32(100), "it stops at a refusal")

	ended, cancel := context.WithCancel(context.Background())
	cancel()
	require.ErrorIs(t, each(ended, items, func(context.Context, int) error { return nil }), context.Canceled, "work left undone is no success")
}
