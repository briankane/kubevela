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

package access

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/util/workqueue"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

func TestABurstOfChangesIsOnePass(t *testing.T) {
	q := workqueue.NewTypedRateLimitingQueue(workqueue.DefaultTypedControllerRateLimiter[reconcile.Request]())
	defer q.ShutDown()
	h := OnePass(everything)
	for _, n := range []string{"a", "b", "c"} {
		role := &rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: n}}
		h.Create(context.Background(), event.CreateEvent{Object: role}, q)
		h.Update(context.Background(), event.UpdateEvent{ObjectOld: role, ObjectNew: role}, q)
		h.Delete(context.Background(), event.DeleteEvent{Object: role}, q)
	}
	require.Zero(t, q.Len(), "it waits for the rest of the burst")
	require.Eventually(t, func() bool { return q.Len() == 1 }, 5*time.Second, 10*time.Millisecond)
	time.Sleep(2 * settle)
	require.Equal(t, 1, q.Len())
	got, _ := q.Get()
	require.Equal(t, everything, got)
}
