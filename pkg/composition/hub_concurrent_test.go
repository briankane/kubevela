//go:build !race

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
	"testing"

	"github.com/kubevela/pkg/cue/cuex"
	cuexhttp "github.com/kubevela/pkg/cue/cuex/providers/http"
	"github.com/stretchr/testify/require"

	compprovider "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/composition"
)

// Not built under the race detector: compiles at once share cuex's built-in
// packages, and CUE writes into them as it builds, which the detector reports
// whoever calls it. TestPlacementsAskingAndLeavingAtOnceKeepEveryAsk covers
// the hub lock under it.

// Placements reconciled at once, as a deploy to several clusters runs them,
// share the hub-only part: it is made once and keeps its record.
func TestPlacementsAskingAtOnceShareTheHubOnlyPart(t *testing.T) {
	for round := 0; round < 20; round++ {
		f, props := hubFixture(t)
		ps := []Placement{east, west, south, local}
		for pass := 0; pass < 2; pass++ {
			var wg sync.WaitGroup
			for _, p := range ps {
				wg.Add(1)
				// Each placement runs its own copy of the engine over one store, as
				// the controller's deploy does.
				e := *f.e
				e.Compiler = cuex.NewCompilerWithInternalPackages(compprovider.Package, cuexhttp.Package)
				go func(p Placement) {
					defer wg.Done()
					_, err := e.Reconcile(context.Background(), "x", "hubbed", props, p)
					require.NoError(t, err)
				}(p)
			}
			wg.Wait()
		}
		calls := f.api.take()
		require.Equal(t, 1, count(calls, "PUT cat"), "round %d: %v", round, calls)
		cat := f.store.Get("x/cat", "local")
		require.Len(t, cat.Records, 1, "round %d", round)
		require.Len(t, cat.Asks, 4, "round %d", round)
	}
}
