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

package apptrigger

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

var (
	secret     = schema.GroupVersionKind{Version: "v1", Kind: "Secret"}
	configMap  = schema.GroupVersionKind{Version: "v1", Kind: "ConfigMap"}
	deployment = schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "Deployment"}
)

func kindsConfig(ns, name, template, props string) *configv1alpha1.Config {
	return &configv1alpha1.Config{
		ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name},
		Spec: configv1alpha1.ConfigSpec{
			TemplateRef: &configv1alpha1.ConfigTemplateReference{Name: template},
			Properties:  &runtime.RawExtension{Raw: []byte(props)},
		},
	}
}

func kindsIn(t *testing.T, ns string, objs ...client.Object) []schema.GroupVersionKind {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, configv1alpha1.AddToScheme(scheme))
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objs...).Build()
	kinds, err := KindsIn(context.Background(), cli, nil, ns)
	require.NoError(t, err)
	return kinds
}

func TestKindsIn(t *testing.T) {
	wide := kindsConfig("vela-system", "platform", KindsConfigTemplate,
		`{"kinds":[{"apiVersion":"v1","kind":"Secret"},{"apiVersion":"v1","kind":"ConfigMap"},{"apiVersion":"apps/v1","kind":"Deployment"}]}`)

	require.Equal(t, []schema.GroupVersionKind{secret, configMap, configv1alpha1.ConfigGroupVersionKind, v1beta1.ApplicationKindVersionKind}, kindsIn(t, "team"), "the defaults with no Config")
	require.Equal(t, []schema.GroupVersionKind{secret, configMap, deployment}, kindsIn(t, "team", wide), "vela-system sets them")

	narrow := kindsConfig("team", "mine", KindsConfigTemplate, `{"kinds":[{"apiVersion":"v1","kind":"Secret"}]}`)
	require.Equal(t, []schema.GroupVersionKind{secret}, kindsIn(t, "team", wide, narrow), "a namespace narrows them")

	widen := kindsConfig("team", "mine", KindsConfigTemplate,
		`{"kinds":[{"apiVersion":"v1","kind":"Secret"},{"apiVersion":"batch/v1","kind":"Job"}]}`)
	require.Equal(t, []schema.GroupVersionKind{secret}, kindsIn(t, "team", widen), "and never widens them")

	other := kindsConfig("team", "unrelated", "some-other-template", `{"kinds":[]}`)
	require.Equal(t, []schema.GroupVersionKind{secret, configMap, configv1alpha1.ConfigGroupVersionKind, v1beta1.ApplicationKindVersionKind}, kindsIn(t, "team", other), "another template's Config is not read")

	empty := kindsConfig("team", "none", KindsConfigTemplate, `{"kinds":[]}`)
	require.Empty(t, kindsIn(t, "team", empty), "a namespace may allow nothing")
	require.Equal(t, []schema.GroupVersionKind{secret, configMap, configv1alpha1.ConfigGroupVersionKind, v1beta1.ApplicationKindVersionKind}, kindsIn(t, "other-team", empty), "only for itself")

	sys := kindsConfig("vela-system", "none", KindsConfigTemplate, `{"kinds":[]}`)
	require.Empty(t, kindsIn(t, "team", sys), "vela-system may allow nothing anywhere")
}

func TestARefusedKindSaysWhereKindsAreSet(t *testing.T) {
	s := DefaultSettings()
	s.Kinds = []schema.GroupVersionKind{secret}
	b := Build(context.Background(), app(watch("w", `{"apiVersion":"v1","kind":"ConfigMap"}`)), s, noop, nil)
	require.Contains(t, b.Refused[0].Error(), "may watch v1/Secret only")
	require.Contains(t, b.Refused[0].Error(), KindsConfigTemplate)

	s.Kinds = nil
	b = Build(context.Background(), app(watch("w", `{"apiVersion":"v1","kind":"Secret"}`)), s, noop, nil)
	require.Contains(t, b.Refused[0].Error(), "no kind may be watched")
}
