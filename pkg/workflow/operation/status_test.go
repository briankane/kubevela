/*
Copyright 2023 The KubeVela Authors.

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

package operation

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	oamcommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestRecordStatus(t *testing.T) {
	ctx, key := context.Background(), client.ObjectKey{Namespace: "team", Name: "shop"}
	stored := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "shop"}}
	stored.Status.Phase = oamcommon.ApplicationRunning
	writes, meanwhile := 0, func(client.Client) {}
	cli := interceptor.NewClient(fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(stored).WithStatusSubresource(stored).Build(),
		interceptor.Funcs{SubResourcePatch: func(ctx context.Context, c client.Client, sub string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
			writes++
			do := meanwhile
			meanwhile = func(client.Client) {}
			do(c)
			return c.SubResource(sub).Patch(ctx, obj, patch, opts...)
		}})
	app := func() *v1beta1.Application {
		a := &v1beta1.Application{}
		require.NoError(t, cli.Get(ctx, key, a))
		return a
	}
	record := func(component, cluster, operation, patch string) error {
		return RecordStatus(ctx, cli, cli, key, component, cluster, operation, []byte(patch))
	}
	recorded := func() (out []string) {
		for _, e := range app().Status.OperationStatus {
			require.False(t, e.Time.IsZero())
			out = append(out, fmt.Sprintf("%s/%s %s %s", e.Component, e.Cluster, e.Operation, e.Values.Raw))
		}
		return out
	}

	require.NoError(t, record("orders", "east", "one", `{"lastBackup":{"status":"success","size":9007199254740993,"note":null}}`))
	require.NoError(t, record("orders", "west", "one", `{"lastBackup":{"status":"failed"}}`))
	require.NoError(t, record("users", "east", "two", `{"rotated":true}`))
	require.NoError(t, record("", "", "three", `{"checked":["a","b"]}`))
	require.Equal(t, []string{`orders/east one {"lastBackup":{"size":9007199254740993,"status":"success"}}`, `orders/west one {"lastBackup":{"status":"failed"}}`,
		`users/east two {"rotated":true}`, `/ three {"checked":["a","b"]}`}, recorded())
	require.Equal(t, oamcommon.ApplicationRunning, app().Status.Phase)

	t.Run("merges into what is there, for that component and cluster only", func(t *testing.T) {
		require.NoError(t, record("orders", "east", "four", `{"lastBackup":{"status":"stale","size":null},"restored":1}`))
		require.NoError(t, record("", "", "four", `{"checked":["c"]}`))
		require.Equal(t, []string{`orders/east four {"lastBackup":{"status":"stale"},"restored":1}`, `orders/west one {"lastBackup":{"status":"failed"}}`,
			`users/east two {"rotated":true}`, `/ four {"checked":["c"]}`}, recorded())
	})

	t.Run("done again writes nothing, and by another Operation says which", func(t *testing.T) {
		n := writes
		require.NoError(t, record("users", "east", "two", `{ "rotated": true }`))
		require.Equal(t, n, writes)
		require.NoError(t, record("users", "east", "five", `{"rotated":true}`))
		require.Equal(t, n+1, writes)
		require.Contains(t, recorded(), `users/east five {"rotated":true}`)
	})

	t.Run("keeps what another writes at the same time", func(t *testing.T) {
		meanwhile = func(c client.Client) {
			a := app()
			a.Status.Phase = oamcommon.ApplicationUnhealthy
			a.Status.OperationStatus = append(a.Status.OperationStatus, oamcommon.ApplicationOperationStatus{Component: "media", Operation: "six", Time: metav1.Now(), Values: a.Status.OperationStatus[0].Values})
			require.NoError(t, c.Status().Update(ctx, a))
		}
		require.NoError(t, record("orders", "west", "seven", `{"lastBackup":{"status":"success"}}`))
		require.Equal(t, oamcommon.ApplicationUnhealthy, app().Status.Phase)
		require.Contains(t, recorded(), `orders/west seven {"lastBackup":{"status":"success"}}`)
		require.Contains(t, recorded(), `media/ six {"lastBackup":{"status":"stale"},"restored":1}`)
	})

	t.Run("refuses what it cannot record, and changes nothing", func(t *testing.T) {
		was := recorded()
		for _, patch := range []string{`null`, `[1]`, `"x"`, ``} {
			require.ErrorContains(t, record("orders", "east", "eight", patch), "patch is not an object", patch)
		}
		require.ErrorContains(t, record("orders", "east", "eight", `{"log":"`+strings.Repeat("x", MaxOperationStatus)+`"}`), "and may take 65536")
		require.Equal(t, was, recorded())
		require.True(t, kerrors.IsNotFound(RecordStatus(ctx, cli, cli, client.ObjectKey{Namespace: "team", Name: "gone"}, "", "", "eight", []byte(`{}`))))
	})
}
