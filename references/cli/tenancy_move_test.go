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
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

func TestMovedProjectKeepsItsEnvironments(t *testing.T) {
	p := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-shop", Name: "web"}, Spec: v1alpha1.ProjectSpec{
		Environments: []v1alpha1.ProjectEnvironment{{Name: "default", Clusters: []string{"dev"}}, {Name: "prod"}, {Name: "dev", Namespace: "dev"}}}}
	got := movedProject(p, "risk", "site")
	require.Equal(t, "shop-web", got.Spec.Namespace)
	require.Equal(t, []v1alpha1.ProjectEnvironment{{Name: "default", Clusters: []string{"dev"}}, {Name: "prod", Namespace: "shop-web-prod"}, {Name: "dev", Namespace: "dev"}}, got.Spec.Environments)
	require.Empty(t, p.Spec.Environments[1].Namespace)
}
