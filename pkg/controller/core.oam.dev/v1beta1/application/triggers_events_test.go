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

package application

import (
	"errors"
	"testing"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/event"
	"github.com/kubevela/kube-trigger/pkg/engine"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type capturedEvent struct {
	obj client.Object
	ev  event.Event
}

type captureRecorder struct{ got []capturedEvent }

func (r *captureRecorder) Event(obj runtime.Object, e event.Event) {
	r.got = append(r.got, capturedEvent{obj.(client.Object), e})
}
func (r *captureRecorder) WithAnnotations(...string) event.Recorder { return r }

func TestEachFiringIsAnEventOnTheApplication(t *testing.T) {
	rec := &captureRecorder{}
	tr := &appTriggers{recorder: rec}
	o := engine.Owner{Kind: "Application", Namespace: "shop", Name: "shop", UID: "u-1"}
	tr.firing(o, "on-rotate", engine.Firing{Time: time.Now(), Result: engine.ResultSucceeded})
	tr.firing(o, "on-rotate", engine.Firing{Time: time.Now(), Result: engine.ResultFailed, Error: errors.New("boom").Error()})
	tr.firing(o, "on-rotate", engine.Firing{Time: time.Now(), Result: engine.ResultDropped, Error: "cooling down until 10:00"})
	require.Len(t, rec.got, 3)
	for _, c := range rec.got {
		require.Equal(t, "shop", c.obj.GetNamespace())
		require.Equal(t, "shop", c.obj.GetName())
		require.EqualValues(t, "u-1", c.obj.GetUID())
	}
	require.Equal(t, event.TypeNormal, rec.got[0].ev.Type)
	require.EqualValues(t, "TriggerFired", rec.got[0].ev.Reason)
	require.Contains(t, rec.got[0].ev.Message, "on-rotate")
	require.Equal(t, event.TypeWarning, rec.got[1].ev.Type)
	require.EqualValues(t, "TriggerFailed", rec.got[1].ev.Reason)
	require.Contains(t, rec.got[1].ev.Message, "boom")
	require.EqualValues(t, "TriggerDropped", rec.got[2].ev.Reason)
	require.Contains(t, rec.got[2].ev.Message, "cooling down")
}
