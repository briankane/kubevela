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

package definition

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/pkg/cue/process"
	"github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestAnObjectThatIsGoneIsLeftOutWhereAsked(t *testing.T) {
	read := func(ctx context.Context) (map[string]interface{}, error) {
		pCtx := process.NewContext(process.ContextData{Ctx: ctx, AppName: "shop", CompName: "db", Namespace: "team"})
		require.NoError(t, NewWorkloadAbstractEngine("db").Complete(pCtx, `
output: {apiVersion: "v1", kind: "ConfigMap"}
outputs: extra: {apiVersion: "v1", kind: "Secret", metadata: name: "db-extra"}
`, nil))
		cli := fake.NewClientBuilder().WithScheme(common.Scheme).Build()
		return NewWorkloadAbstractEngine("db").GetTemplateContext(pCtx, cli, util.NewApplicationResourceNamespaceAccessor("team", ""))
	}
	_, err := read(context.Background())
	require.ErrorContains(t, err, "no resources found gvk(/v1, Kind=ConfigMap)")

	var gone Gone
	got, err := read(ContextWithGone(context.Background(), &gone))
	require.NoError(t, err)
	require.NotContains(t, got, OutputFieldName)
	require.NotContains(t, got, OutputsFieldName)
	require.Equal(t, "ConfigMap is gone, Secret db-extra is gone", gone.String())
}
