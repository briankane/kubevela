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

package roles

import (
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// A set is given to whoever may use it, so no project's own cluster is in one.
func TestASetLeavesOutProjectsOwnClusters(t *testing.T) {
	everything := metav1.LabelSelector{}
	b := &builder{in: Inputs{Clusters: []Cluster{{Name: "shared"}, {Name: "own", Project: "t-web"}, {Name: "left", Project: NoProject}}}}
	require.Equal(t, []string{"shared"}, b.match(everything, nil))
	names := func(project string, platform bool) (out []string) {
		for _, c := range ClustersFor(b.in.Clusters, project, platform) {
			out = append(out, c.Name)
		}
		return out
	}
	require.Equal(t, []string{"shared", "own"}, names("t-web", false))
	require.Equal(t, []string{"shared"}, names("u-web", false))
	require.Equal(t, []string{"shared", "own", "left"}, names("ops", true))
}
