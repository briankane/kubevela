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

package guardedhttp

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/callmode"
)

// HostLimit is how many requests a second compositions may send one host,
// and how many at once.
type HostLimit struct {
	PerSecond float64
	Burst     int
}

// maxInlineWait is the longest a call waits for its host's limit; a longer
// wait is the part's, as a 429's is, so no reconcile blocks on it.
const maxInlineWait = time.Second

// hostLimits are this process's limiters, by host.
var hostLimits = struct {
	mu       sync.Mutex
	limiters map[string]*rate.Limiter
}{limiters: map[string]*rate.Limiter{}}

// SetHostLimits sets the limits compositions' calls are held to, by host
// name. A host listed before keeps its limiter, so what it has sent still
// counts; a host left out is no longer limited.
func SetHostLimits(limits map[string]HostLimit) {
	hostLimits.mu.Lock()
	defer hostLimits.mu.Unlock()
	next := make(map[string]*rate.Limiter, len(limits))
	for host, l := range limits {
		host = strings.ToLower(host)
		lim, ok := hostLimits.limiters[host]
		if !ok {
			lim = rate.NewLimiter(rate.Limit(l.PerSecond), max(l.Burst, 1))
		}
		lim.SetLimit(rate.Limit(l.PerSecond))
		lim.SetBurst(max(l.Burst, 1))
		next[host] = lim
	}
	hostLimits.limiters = next
}

// waitForHost holds a composition's call to host within its limit: briefly
// here, or by noting the wait on b and failing the call.
func waitForHost(ctx context.Context, b *callmode.Backoff, host string) error {
	hostLimits.mu.Lock()
	lim := hostLimits.limiters[strings.ToLower(host)]
	hostLimits.mu.Unlock()
	if lim == nil {
		return nil
	}
	r := lim.Reserve()
	wait := r.Delay()
	if wait > maxInlineWait {
		r.Cancel()
		b.Note(host, wait)
		return fmt.Errorf("rate limited by %s: composition-settings allows %g requests a second", host, float64(lim.Limit()))
	}
	if wait > 0 {
		t := time.NewTimer(wait)
		defer t.Stop()
		select {
		case <-ctx.Done():
			r.Cancel()
			return ctx.Err()
		case <-t.C:
		}
	}
	return nil
}
