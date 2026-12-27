/*
 Copyright 2026. The KubeVela Authors.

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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// An Operation names a crate's OperationTemplate by its crate reference, as
// an Application names a crate's definition, or by the name it installs as.
func TestACrateTemplateIsFoundByItsReference(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, v2alpha1.AddToScheme(scheme))
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(&v2alpha1.OperationTemplate{
		ObjectMeta: metav1.ObjectMeta{Namespace: oam.SystemDefinitionNamespace, Name: "acme-web-v1-pause"},
	}).Build()
	for _, name := range []string{"acme-web/v1/pause", "acme-web-v1-pause"} {
		tmpl, err := FindTemplate(context.Background(), cli, "team-a", name)
		require.NoError(t, err, name)
		require.Equal(t, "acme-web-v1-pause", tmpl.Name, name)
	}

	from := &v2alpha1.OperationTemplateSnapshot{Namespace: "team-a", Name: "parent"}
	taken := []v2alpha1.OperationTemplateSnapshot{{Namespace: oam.SystemDefinitionNamespace, Name: "acme-web-v1-pause"}}
	for _, name := range []string{"acme-web/v1/pause", "acme-web-v1-pause"} {
		got := TakenChild(from, taken, name)
		require.NotNil(t, got, name)
		require.Equal(t, "acme-web-v1-pause", got.Name, name)
	}
}
