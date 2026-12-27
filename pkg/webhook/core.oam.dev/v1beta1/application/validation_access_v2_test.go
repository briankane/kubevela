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
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	defv2alpha1 "github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// asV2 swaps the hub's ComponentDefinitions of these names for Definitions
// 2.0 components of the same names and labels.
func asV2(t *testing.T, cli client.Client, namespace string, names ...string) {
	t.Helper()
	ctx := context.Background()
	for _, name := range names {
		cd := &v1beta1.ComponentDefinition{}
		require.NoError(t, cli.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, cd))
		require.NoError(t, cli.Delete(ctx, cd))
		require.NoError(t, cli.Create(ctx, &defv2alpha1.Definition{
			ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name, Labels: cd.Labels},
			Spec: defv2alpha1.DefinitionSpec{Role: "#Component", Name: name,
				Header: &runtime.RawExtension{Raw: []byte(`{"type":"component"}`)}},
		}))
	}
}

// A Definitions 2.0 component is used as the ComponentDefinition it stands
// for is: the same roles grant it, and the same refusals hold it back.
func TestAV2DefinitionIsHeldToTheSameAccess(t *testing.T) {
	modes(t, access.ModeEnforce, tenancy.ProjectModeOff)
	ctx := context.Background()
	refused := func(cli client.Client, typ string) []string {
		var out []string
		for _, e := range (&ValidatingHandler{Client: cli}).ValidateAccess(ctx, accessApp("payments-api", []string{typ}, nil)).Errs {
			out = append(out, e.Error())
		}
		return out
	}
	legacy, v2 := accessHub(t), accessHub(t)
	asV2(t, v2, "vela-system", "webservice", "aws-rds", "k8s-objects")
	asV2(t, v2, "vela-tenant-payments", "ledger", "raw")
	for _, typ := range []string{"webservice", "aws-rds", "k8s-objects", "ledger", "raw"} {
		require.Equal(t, refused(legacy, typ), refused(v2, typ), typ)
	}
	require.NotEmpty(t, refused(v2, "k8s-objects"), "k8s-objects is privileged")
	require.NotEmpty(t, refused(v2, "raw"), "raw is privileged")
}
