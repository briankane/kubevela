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
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// An API that asks to wait is waited for, not counted as a failure.
func TestAPartWaitsAsLongAsTheAPIAsks(t *testing.T) {
	f, props := planFixture(t)
	f.api.status, f.api.retryAfter = http.StatusTooManyRequests, "30"
	r := f.reconcile(t, "x", "res", props, local)
	require.False(t, r.Settled)
	require.False(t, r.Failed)
	require.Empty(t, r.Errs)
	require.Equal(t, 30*time.Second, r.Next)
	require.Contains(t, r.Message, "rate limited by 127.0.0.1")
	require.Equal(t, []string{"GET x"}, f.api.take(), "nothing created on an answer that said nothing")

	require.Equal(t, 30*time.Second, f.reconcile(t, "x", "res", props, local).Next, "held: nothing sent until the wait is over")
	require.Empty(t, f.api.take())

	f.now = f.now.Add(time.Minute)
	f.api.status, f.api.retryAfter = http.StatusServiceUnavailable, ""
	r = f.reconcile(t, "x", "res", props, local)
	require.Equal(t, DefaultRateLimitWait, r.Next, "no Retry-After waits the default")

	f.now = f.now.Add(time.Minute)
	f.api.retryAfter = "86400"
	require.Equal(t, MaxRateLimitWait, f.reconcile(t, "x", "res", props, local).Next)

	f.now = f.now.Add(2 * time.Hour)
	f.api.status = 0
	require.True(t, f.reconcile(t, "x", "res", props, local).Settled)
}

// A read the API refuses keeps what the last read found.
func TestARateLimitedReadKeepsTheLastObservation(t *testing.T) {
	f, props := planFixture(t)
	require.True(t, f.reconcile(t, "x", "res", props, local).Healthy)
	f.api.take()
	f.now = f.now.Add(time.Hour)

	f.api.status, f.api.retryAfter = http.StatusTooManyRequests, "120"
	r := f.reconcile(t, "x", "res", props, local)
	require.True(t, r.Healthy, "still as last read")
	require.True(t, r.Settled)
	require.Equal(t, 120*time.Second, r.Next)
	require.Equal(t, []string{"GET x"}, f.api.take())
}

// A preview the API rate limits is not complete, and says why.
func TestARateLimitedPreviewFails(t *testing.T) {
	f, props := planFixture(t)
	f.api.status, f.api.retryAfter = http.StatusTooManyRequests, "30"
	p := f.plan(t, props)
	require.NotEmpty(t, p.Errors)
	require.True(t, strings.Contains(strings.Join(p.Errors, "\n"), "rate limited by"))
}

// observed is res read through #Observe, which decides whether the object is there.
var observed = res + `
#read: composition.#Observe & {
	known: true
	desired: {size: parameter.size}
	#get: {
		_r: http.#Get & {$params: url: _url}
		$params: {method: "GET", url: _url}
		status: _r.$returns.statusCode
		response: [if status == 200 {json.Unmarshal(_r.$returns.body)}, {}][0]
	}
	keep: {}
	outputs: {}
}
`

// Only a 404 says an object is gone; any other failure is a read that failed.
func TestAnObserveErrorIsNotAMissingObject(t *testing.T) {
	f, props := planFixture(t)
	f.defs["res"].Template = observed
	require.True(t, f.reconcile(t, "x", "res", props, local).Healthy)
	f.api.take()
	f.now = f.now.Add(time.Hour)

	f.api.status = http.StatusInternalServerError
	r := f.reconcile(t, "x", "res", props, local)
	require.True(t, r.Settled, "not unsettled to be made again")
	require.Contains(t, r.Message, "returned 500")
	require.Equal(t, []string{"GET x"}, f.api.take(), "no #apply")
}

func TestAWaitIsGivenInWholeSeconds(t *testing.T) {
	r := &run{}
	r.backoff.Note("api.example.com", 49921*time.Millisecond)
	wait, msg, ok := r.rateLimited()
	require.True(t, ok)
	require.Equal(t, 50*time.Second, wait)
	require.Equal(t, "rate limited by api.example.com, trying again in 50s", msg)
}
