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

package rolloutchild

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/validation"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

func TestName(t *testing.T) {
	name := func(parent, uid, step string, what oamprovidertypes.RolloutStart) string {
		out, err := Name(&v1beta1.ClusterRollout{ObjectMeta: metav1.ObjectMeta{Name: parent, UID: types.UID(uid)}}, step, what)
		require.NoError(t, err)
		return out
	}
	data := oamprovidertypes.RolloutStart{Blueprint: "data"}
	for _, step := range []string{"Data_Layer", "a", strings.Repeat("x", 300), "--"} {
		got := name("all.of-it"+strings.Repeat("y", 240), "uid", step, data)
		require.Empty(t, validation.IsDNS1123Subdomain(got), got)
		require.Less(t, len(got), 200)
	}
	is := name("p", "1", "Data_Layer", data)
	require.Regexp(t, "^p-data-layer-[0-9a-f]{10}$", is)
	require.Equal(t, is, name("p", "1", "Data_Layer", oamprovidertypes.RolloutStart{Blueprint: "data", MatchLabels: map[string]string{}}))
	require.Equal(t, "mine", name("p", "1", "a", oamprovidertypes.RolloutStart{Name: "mine", Blueprint: "data"}))
	eu := oamprovidertypes.RolloutStart{Blueprint: "data", MatchLabels: map[string]string{"region": "eu"}}
	for _, other := range []string{
		name("p", "2", "Data_Layer", data), name("p", "1", "data-layer", data), name("p", "1", "Data_Layer", eu),
		name("p", "1", "Data_Layer", oamprovidertypes.RolloutStart{Blueprint: "data", Revision: "data-v1.0.0"}),
		name("p", "1", "Data_Layer", oamprovidertypes.RolloutStart{Blueprint: "data", Strategy: "s"}),
		name("p", "1", "Data_Layer", oamprovidertypes.RolloutStart{Blueprint: "data", BreakRequirements: true}),
	} {
		require.NotEqual(t, is, other)
	}
}
