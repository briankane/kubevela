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

package access

import (
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

func TestEnvironmentsOfAProject(t *testing.T) {
	project := func(ns string, envs ...v1alpha1.ProjectEnvironment) *v1alpha1.Project {
		return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-shop", Name: "web"},
			Spec: v1alpha1.ProjectSpec{Namespace: ns, Environments: envs}}
	}
	for _, tc := range []struct {
		name string
		p    *v1alpha1.Project
		want map[string]string
	}{
		{"default is there unlisted", project(""), map[string]string{"default": "shop-web"}},
		{"no name is default", project("", v1alpha1.ProjectEnvironment{Clusters: []string{"dev"}}), map[string]string{"default": "shop-web"}},
		{"default is the adopted namespace", project("web"), map[string]string{"default": "web"}},
		{"a named one sits under the project", project("", v1alpha1.ProjectEnvironment{Name: "prod"}), map[string]string{"default": "shop-web", "prod": "shop-web-prod"}},
		{"under its name even when adopted", project("web", v1alpha1.ProjectEnvironment{Name: "prod"}), map[string]string{"default": "web", "prod": "shop-web-prod"}},
		{"an adopted one keeps its namespace", project("", v1alpha1.ProjectEnvironment{Name: "dev", Namespace: "dev"}), map[string]string{"default": "shop-web", "dev": "dev"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := map[string]string{}
			for _, e := range ProjectEnvironments(tc.p) {
				got[e.Name] = EnvironmentNamespace(tc.p, e)
			}
			require.Equal(t, tc.want, got)
		})
	}
	t.Run("default comes first and keeps its clusters", func(t *testing.T) {
		got := ProjectEnvironments(project("", v1alpha1.ProjectEnvironment{Name: "prod"}, v1alpha1.ProjectEnvironment{Clusters: []string{"dev"}}))
		require.Equal(t, []v1alpha1.ProjectEnvironment{{Name: "default", Clusters: []string{"dev"}}, {Name: "prod"}}, got)
	})
	t.Run("a recorded namespace stays", func(t *testing.T) {
		p := project("", v1alpha1.ProjectEnvironment{Name: "prod"})
		p.Status.Environments = []v1alpha1.EnvironmentStatus{{Name: "prod", Namespace: "older-web-prod"}}
		require.Equal(t, "older-web-prod", EnvironmentNamespace(p, p.Spec.Environments[0]))
	})
}
