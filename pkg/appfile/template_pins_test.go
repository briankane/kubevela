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

package appfile

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	utilcommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

// An Application made from a template keeps the revisions the template was published with once a definition takes a version.
func TestATemplatesRevisionPinsOutliveAVersion(t *testing.T) {
	spec := func(version, template string) v1beta1.ComponentDefinitionSpec {
		return v1beta1.ComponentDefinitionSpec{Version: version, Workload: common.WorkloadTypeDescriptor{Definition: common.WorkloadGVK{APIVersion: "v1", Kind: "ConfigMap"}},
			Schematic: &common.Schematic{CUE: &common.CUE{Template: template}}}
	}
	at := metav1.ObjectMeta{Name: "web", Namespace: oam.SystemDefinitionNamespace}
	revision := func(name, version, template string) *v1beta1.DefinitionRevision {
		return &v1beta1.DefinitionRevision{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: at.Namespace, Labels: map[string]string{oam.LabelComponentDefinitionName: "web"}},
			Spec: v1beta1.DefinitionRevisionSpec{DefinitionType: common.ComponentType, ComponentDefinition: v1beta1.ComponentDefinition{ObjectMeta: at, Spec: spec(version, template)}}}
	}
	cli := fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(
		&v1beta1.ComponentDefinition{ObjectMeta: at, Spec: spec("2.0.0", "output: new: true")},
		revision("web-v3", "", "output: old: true"), revision("web-v2.0.0", "2.0.0", "output: new: true")).Build()
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "demo"}, Spec: v1beta1.ApplicationSpec{
		Components: []common.ApplicationComponent{{Name: "a", Type: "web@v3"}}}}

	_, err := NewApplicationParser(cli).GenerateAppFile(context.Background(), app.DeepCopy())
	require.Error(t, err, "written by hand it names version 3")
	app.Spec.Template = &v1beta1.ApplicationTemplateRef{Name: "web", Version: "1.0.0"}
	af, err := NewApplicationParser(cli).GenerateAppFile(context.Background(), app)
	require.NoError(t, err)
	require.Equal(t, "output: old: true", af.ParsedComponents[0].FullTemplate.TemplateStr)
}
