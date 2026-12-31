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

package form

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/onsi/gomega"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/utils/schema"
)

func webserviceSchema(t *testing.T) *openapi3.Schema {
	data, err := os.ReadFile("testdata/api-schema.json")
	require.NoError(t, err)
	var doc struct {
		Schema *openapi3.Schema `json:"schema"`
	}
	require.NoError(t, json.Unmarshal(data, &doc))
	require.Len(t, doc.Schema.Required, 3)
	return doc.Schema
}

func TestFromOpenAPI(t *testing.T) {
	ui := FromOpenAPI(webserviceSchema(t))
	require.Len(t, ui, 12)
	require.Nil(t, FromOpenAPI(nil))
}

func TestMergeCustom(t *testing.T) {
	data, err := os.ReadFile("testdata/ui-custom-schema.yaml")
	require.NoError(t, err)
	var custom schema.UISchema
	require.NoError(t, yaml.Unmarshal(data, &custom))
	ui := Merge(FromOpenAPI(webserviceSchema(t)), custom)
	require.Len(t, ui, 12)
	require.Equal(t, "livenessProbe", ui[7].JSONKey)
	require.Len(t, ui[7].SubParameters, 8)
}

func TestMergeWithoutBase(t *testing.T) {
	custom := schema.UISchema{{JSONKey: "a", Sort: 2}}
	require.Equal(t, custom, Merge(nil, custom))
}

func TestSortDefault(t *testing.T) {
	sub := func(n int) schema.UISchema {
		var s schema.UISchema
		for i := 0; i < n; i++ {
			s = append(s, &schema.UIParameter{})
		}
		return s
	}
	params := schema.UISchema{
		{Label: "P1", Validate: &schema.Validate{Required: true}, SubParameters: sub(1), Sort: 100},
		{Label: "T2", Validate: &schema.Validate{Required: true}, SubParameters: sub(3), Sort: 100},
		{Label: "T3", Validate: &schema.Validate{}, SubParameters: sub(2), Sort: 100},
		{Label: "T4", Validate: &schema.Validate{}, Sort: 100},
		{Label: "A5", Validate: &schema.Validate{Required: true}, SubParameters: sub(1), Sort: 100},
	}
	sortDefault(params)
	var got []string
	for _, p := range params {
		got = append(got, p.Label)
		require.Equal(t, uint(100+len(got)-1), p.Sort)
	}
	require.Equal(t, []string{"A5", "P1", "T2", "T4", "T3"}, got)
}

func configMap(name string, data map[string]string) *corev1.ConfigMap {
	return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}, Data: data}
}

func TestResolve(t *testing.T) {
	api, err := json.Marshal(&openapi3.Schema{
		Type:       &openapi3.Types{"object"},
		Properties: openapi3.Schemas{"image": {Value: &openapi3.Schema{Type: &openapi3.Types{"string"}}}, "port": {Value: &openapi3.Schema{Type: &openapi3.Types{"integer"}}}},
		Required:   []string{"image"},
	})
	require.NoError(t, err)
	generated, err := json.Marshal(schema.UISchema{
		{JSONKey: "image", Label: "Image", UIType: "ImageInput", Sort: 1},
		{JSONKey: "port", Label: "Port", UIType: "Number", Sort: 2},
	})
	require.NoError(t, err)
	custom, err := json.Marshal(schema.UISchema{{JSONKey: "port", Label: "Container port", Sort: 0}, {JSONKey: "gone", Label: "Not in the base"}})
	require.NoError(t, err)

	s := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(s))
	cli := fake.NewClientBuilder().WithScheme(s).WithObjects(
		configMap("component-schema-web", map[string]string{types.OpenapiV3JSONSchema: string(api), types.DefaultUISchema: string(generated)}),
		configMap("component-uischema-web", map[string]string{types.UISchema: string(custom)}),
		configMap("component-schema-old", map[string]string{types.OpenapiV3JSONSchema: string(api)}),
		configMap("component-schema-web-v2", map[string]string{types.OpenapiV3JSONSchema: string(api)}),
	).Build()
	ctx := context.Background()

	t.Run("generated, patched by the custom schema", func(t *testing.T) {
		r, err := Resolve(ctx, cli, Definition{Type: "component", Name: "web", Namespace: "vela-system"})
		require.NoError(t, err)
		require.NotNil(t, r.APISchema)
		require.Len(t, r.UISchema, 2)
		require.Equal(t, "ImageInput", r.UISchema[0].UIType)
		require.Equal(t, "Container port", r.UISchema[1].Label)
		require.Equal(t, "Number", r.UISchema[1].UIType)
	})
	t.Run("drawn from OpenAPI where nothing was generated", func(t *testing.T) {
		r, err := Resolve(ctx, cli, Definition{Type: "component", Name: "old", Namespace: "vela-system"})
		require.NoError(t, err)
		require.Len(t, r.UISchema, 2)
		require.Equal(t, "image", r.UISchema[0].JSONKey)
		require.True(t, r.UISchema[0].Validate.Required)
	})
	t.Run("a version", func(t *testing.T) {
		r, err := Resolve(ctx, cli, Definition{Type: "component", Name: "web", Namespace: "vela-system", Version: "v2"})
		require.NoError(t, err)
		require.NotNil(t, r.APISchema)
		_, err = Resolve(ctx, cli, Definition{Type: "component", Name: "web", Namespace: "vela-system", Version: "v9"})
		require.ErrorIs(t, err, ErrNotFound)
	})
	t.Run("no schema at all", func(t *testing.T) {
		r, err := Resolve(ctx, cli, Definition{Type: "trait", Name: "none", Namespace: "vela-system"})
		require.NoError(t, err)
		require.Nil(t, r.APISchema)
		require.Nil(t, r.UISchema)
	})
}

// TestSortDefaultCases are VelaUX's cases for the order a drawn form takes.
func TestSortDefaultCases(t *testing.T) {
	g := gomega.NewWithT(t)
	Expect := g.Expect
	Equal := gomega.Equal
	var params = []*schema.UIParameter{
		{
			Label: "P1",
			Validate: &schema.Validate{
				Required: true,
			},
			SubParameters: []*schema.UIParameter{
				{Label: "P1S1"},
			},
			Sort: 100,
		}, {
			Label: "T2",
			Validate: &schema.Validate{
				Required: true,
			},
			SubParameters: []*schema.UIParameter{
				{Label: "T2S1"},
				{Label: "T2S2"},
				{Label: "T2S3"},
			},
			Sort: 100,
		}, {
			Label: "T3",
			Validate: &schema.Validate{
				Required: false,
			},
			Sort: 100,
		}, {
			Label: "P4",
			Validate: &schema.Validate{
				Required: false,
			},
			Sort: 100,
		}, {
			Label: "T5",
			Validate: &schema.Validate{
				Required: true,
			},
			SubParameters: []*schema.UIParameter{
				{Label: "T5S1"},
				{Label: "T5S2"},
			},
			Sort: 100,
		}, {
			Label: "P6",
			Validate: &schema.Validate{
				Required: true,
			},
			SubParameters: []*schema.UIParameter{
				{Label: "P6S1"},
				{Label: "P6S2"},
				{Label: "P6S3"},
			},
			Sort: 100,
		},
	}

	var expectedParams = []*schema.UIParameter{
		{
			Label: "P1",
			Validate: &schema.Validate{
				Required: true,
			},
			SubParameters: []*schema.UIParameter{
				{Label: "P1S1"},
			},
			Sort: 100,
		}, {
			Label: "T5",
			Validate: &schema.Validate{
				Required: true,
			},
			SubParameters: []*schema.UIParameter{
				{Label: "T5S1"},
				{Label: "T5S2"},
			},
			Sort: 101,
		}, {
			Label: "P6",
			Validate: &schema.Validate{
				Required: true,
			},
			SubParameters: []*schema.UIParameter{
				{Label: "P6S1"},
				{Label: "P6S2"},
				{Label: "P6S3"},
			},
			Sort: 102,
		}, {
			Label: "T2",
			Validate: &schema.Validate{
				Required: true,
			},
			SubParameters: []*schema.UIParameter{
				{Label: "T2S1"},
				{Label: "T2S2"},
				{Label: "T2S3"},
			},
			Sort: 103,
		}, {
			Label: "P4",
			Validate: &schema.Validate{
				Required: false,
			},
			Sort: 104,
		}, {
			Label: "T3",
			Validate: &schema.Validate{
				Required: false,
			},
			Sort: 105,
		},
	}

	sortDefault(params)
	for i, param := range params {
		Expect(param.Label).Should(Equal(expectedParams[i].Label))
		Expect(param.Sort).Should(Equal(expectedParams[i].Sort))
	}
}
