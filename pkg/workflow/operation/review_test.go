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
	"testing"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
)

func TestAReviewTheHubCannotAnswerIsNoAnswer(t *testing.T) {
	ctx, op := context.Background(), &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "move"}}
	reviews := schema.GroupResource{Group: "vela.oam.dev", Resource: "operationreviews"}
	for name, tc := range map[string]struct {
		said             error
		answered, failed bool
	}{
		"an answer":                 {answered: true},
		"a hub without the API":     {said: &meta.NoKindMatchError{GroupKind: schema.GroupKind{Group: "vela.oam.dev", Kind: "OperationReview"}}},
		"one that lost it since":    {said: apierrors.NewGenericServerResponse(404, "POST", reviews, "", "", 0, true)},
		"one that is down":          {said: apierrors.NewServiceUnavailable("the server is currently unable to handle the request")},
		"one that grants it nobody": {said: apierrors.NewForbidden(reviews, "", nil)},
		"no such Operation":         {said: apierrors.NewNotFound(v2alpha1.Resource("operations"), "move"), failed: true},
		"a question it can't read":  {said: apierrors.NewBadRequest("spec.request.action"), failed: true},
	} {
		t.Run(name, func(t *testing.T) {
			cli := interceptor.NewClient(fake.NewClientBuilder().Build(), interceptor.Funcs{Create: func(_ context.Context, _ client.WithWatch, obj client.Object, _ ...client.CreateOption) error {
				u := obj.(*unstructured.Unstructured)
				require.Equal(t, map[string]interface{}{"operation": "move", "request": map[string]interface{}{"action": "restart", "step": "copy"}}, u.Object["spec"])
				require.Equal(t, "shop", u.GetNamespace())
				if tc.said == nil {
					u.Object["status"] = map[string]interface{}{"actions": []interface{}{map[string]interface{}{"action": "restart", "allowed": true}}}
				}
				return tc.said
			}})
			got, answered, err := Review(ctx, cli, op, &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Step: "copy"})
			require.Equal(t, tc.answered, answered)
			require.Equal(t, tc.failed, err != nil, "%v", err)
			if tc.answered {
				require.Equal(t, []views.OperationReviewAction{{Action: "restart", Allowed: true}}, got)
			}
		})
	}
}
