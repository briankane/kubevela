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

package clusterplane

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func TestInPlaceProblem(t *testing.T) {
	const parameter = "nodes: *1 | int\nzone?: string\n\"max-pods\": int"
	for name, tc := range map[string]struct {
		stage v1beta1.ClusterPlaneStage
		in    *v1beta1.ClusterPlaneInPlace
		says  string
	}{
		"none":                 {"", nil, ""},
		"all is well":          {v1beta1.ClusterPlaneProvision, &v1beta1.ClusterPlaneInPlace{From: "^1.2", Parameters: []string{"nodes", "zone", "max-pods"}}, ""},
		"on a Deploy plane":    {"", &v1beta1.ClusterPlaneInPlace{From: "^1.2"}, "inPlace is only for a plane with stage: provision"},
		"no range":             {v1beta1.ClusterPlaneProvision, &v1beta1.ClusterPlaneInPlace{From: "newer"}, `inPlace.from: "newer" is not a range`},
		"no parameter of that": {v1beta1.ClusterPlaneProvision, &v1beta1.ClusterPlaneInPlace{Parameters: []string{"node"}}, "the plane has no parameter node"},
	} {
		t.Run(name, func(t *testing.T) {
			err := InPlaceProblem(v1beta1.ClusterPlaneSpec{Stage: tc.stage, InPlace: tc.in, Parameter: parameter})
			if tc.says == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tc.says)
		})
	}
}
