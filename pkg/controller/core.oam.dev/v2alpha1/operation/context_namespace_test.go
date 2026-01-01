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

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
)

func TestContextNamespaceIsWhereTheTargetRuns(t *testing.T) {
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "backup", Namespace: "retail-shop"}}
	op.Status.Template = &v2alpha1.OperationTemplateSnapshot{}
	for name, c := range map[string]struct{ runsIn, want string }{
		"a component placed in another namespace": {runsIn: "retail-shop-dev", want: "retail-shop-dev"},
		"nothing with a namespace of its own":     {want: "retail-shop"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := buildProcessContext(context.Background(), op, &v2alpha1.OperationWorkflowStatus{Cluster: "retail-dev", Namespace: c.runsIn}, nil)
			require.NoError(t, err)
			require.Equal(t, c.want, got.GetData("namespace"))
			require.Equal(t, "retail-shop", got.GetData(velaprocess.ContextAppNamespace))
		})
	}
}
