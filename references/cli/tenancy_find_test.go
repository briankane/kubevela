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

package cli

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func TestSomebodyWhoMayNotReadProjectsIsToldWhatToWrite(t *testing.T) {
	c := fake.NewClientBuilder().WithInterceptorFuncs(interceptor.Funcs{Get: func(_ context.Context, _ client.WithWatch, key client.ObjectKey, _ client.Object, _ ...client.GetOption) error {
		return apierrors.NewForbidden(schema.GroupResource{Group: "core.oam.dev", Resource: "projects"}, key.Name, nil)
	}}).Build()
	_, err := projectNamespace(context.Background(), c, "payments/api")
	require.ErrorContains(t, err, "name the project by its namespace, which is payments-api unless")
	ns, err := projectNamespace(context.Background(), c, "payments-api")
	require.NoError(t, err)
	require.Equal(t, "payments-api", ns)
}

type oneClient struct{ c client.Client }

func (o oneClient) Client() client.Client { return o.c }

func (o oneClient) Config() *rest.Config { return &rest.Config{} }

func TestAProjectsMemberIsToldNoAndNothingElse(t *testing.T) {
	c := fake.NewClientBuilder().WithInterceptorFuncs(interceptor.Funcs{
		Create: func(context.Context, client.WithWatch, client.Object, ...client.CreateOption) error { return nil },
		List: func(context.Context, client.WithWatch, client.ObjectList, ...client.ListOption) error {
			return apierrors.NewForbidden(schema.GroupResource{Group: "rbac.authorization.k8s.io", Resource: "clusterroles"}, "", nil)
		}}).Build()
	var out bytes.Buffer
	cmd := newAccessCanICommand(oneClient{c}, util.IOStreams{In: &out, Out: &out, ErrOut: &out})
	cmd.SetArgs([]string{"use", "componentdefinitions/vela-system.aws-rds", "-n", "payments-api"})
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	require.ErrorIs(t, cmd.Execute(), ErrAccessRefused)
	require.Equal(t, "no\n", out.String())
}
