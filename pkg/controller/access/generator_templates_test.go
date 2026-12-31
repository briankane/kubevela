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
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestATemplatesCategoryIsItsNewestReleases(t *testing.T) {
	system := oam.SystemDefinitionNamespace
	template := func(name, category string) client.Object {
		return &v1alpha1.ApplicationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: system, Name: name}, Spec: v1alpha1.ApplicationTemplateSpec{Category: category}}
	}
	published := func(ns, name, version, category string) client.Object {
		return &v1alpha1.ApplicationTemplateRevision{
			ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name + "-v" + version, Labels: map[string]string{oam.LabelTemplateName: name}},
			Spec:       v1alpha1.ApplicationTemplateRevisionSpec{Version: version, Template: v1alpha1.ApplicationTemplateSpec{Category: category}},
		}
	}
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		template("edited", "web"), published(system, "edited", "1.0.0", "database"),
		template("moved", "web"), published(system, "moved", "1.9.0", "database"), published(system, "moved", "1.10.0", "web"),
		template("trying", "web"), published(system, "trying", "1.0.0", "database"), published(system, "trying", "2.0.0-beta.1", "web"),
		template("early", "web"), published(system, "early", "0.1.0-beta.1", "database"),
		template("draft", "web"), published("elsewhere", "draft", "1.0.0", "database"),
	).Build()

	in, err := (&Generator{Client: cli, SystemNamespace: system, WithTemplates: true}).inputs(context.Background())
	require.NoError(t, err)
	require.ElementsMatch(t, []roles.ApplicationTemplate{
		{Namespace: system, Name: "edited", Category: "database"},
		{Namespace: system, Name: "moved", Category: "web"},
		{Namespace: system, Name: "trying", Category: "database"},
		{Namespace: system, Name: "early", Category: "database"},
		{Namespace: system, Name: "draft"},
	}, in.ApplicationTemplates)
}
