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

package operation

import (
	"context"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

func TestAskSendsAllOfARequestAndNothingOfTheLast(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, v2alpha1.AddToScheme(scheme))
	now := metav1.Now().Rfc3339Copy()
	full := v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Cluster: "eu", Step: "save", Force: true, FailedOnly: true,
		Only: true, RefreshInputs: true, StepSession: "abc", By: "somebody", Person: "ann", Invoker: &v2alpha1.OperationInvoker{User: "somebody"}, Time: &now}
	for v, i := reflect.ValueOf(full), 0; i < v.NumField(); i++ {
		require.False(t, v.Field(i).IsZero(), "%s is not covered here", v.Type().Field(i).Name)
	}
	// What the webhook writes is not the asker's to send.
	sent := full
	sent.StepSession, sent.By, sent.Person, sent.Invoker, sent.Time = "", "", "", nil, nil
	bare := v2alpha1.OperationRequest{Action: v2alpha1.OperationActionResume}
	for name, tc := range map[string]struct {
		last         *v2alpha1.OperationRequest
		asked, wants v2alpha1.OperationRequest
	}{
		"the first":        {asked: full, wants: sent},
		"one after a full": {last: &full, asked: bare, wants: bare},
	} {
		t.Run(name, func(t *testing.T) {
			op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "backup"}, Status: v2alpha1.OperationStatus{Request: tc.last}}
			c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(op).WithStatusSubresource(op).Build()
			require.NoError(t, Ask(context.Background(), c, op.DeepCopy(), tc.asked))
			got := &v2alpha1.Operation{}
			require.NoError(t, c.Get(context.Background(), client.ObjectKeyFromObject(op), got))
			require.Equal(t, tc.wants, *got.Status.Request)
		})
	}
}
