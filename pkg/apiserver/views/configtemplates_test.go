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
package views_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	api "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/apiserver/views"
)

func configTemplate(ns, name string, scope configv1alpha1.ConfigTemplateScope, labels map[string]string) *configv1alpha1.ConfigTemplate {
	return &configv1alpha1.ConfigTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name, Labels: labels,
		Annotations: map[string]string{"kubectl.kubernetes.io/last-applied-configuration": "SECRETSAUCE"}},
		Spec: configv1alpha1.ConfigTemplateSpec{Template: "SECRETSAUCE", Scope: scope, Sensitive: true, Alias: "Alias", Description: "what it is"},
		Status: configv1alpha1.ConfigTemplateStatus{Phase: configv1alpha1.ConfigTemplatePhaseAvailable,
			Schema: &runtime.RawExtension{Raw: []byte(`{"type":"object","properties":{"host":{"type":"string"}}}`)}}}
}

func legacyTemplate(ns, name string) *corev1.ConfigMap {
	return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "config-template-" + name,
		Labels:      map[string]string{"config.oam.dev/catalog": "velacore-config", "config.oam.dev/scope": "system"},
		Annotations: map[string]string{"config.oam.dev/description": "an old one"}},
		Data: map[string]string{"template": "SECRETSAUCE", "schema": "type: object\nproperties:\n  url:\n    type: string\n"}}
}

func withTemplates(t *testing.T) *views.Views {
	t.Helper()
	c := hub()
	private := map[string]string{access.LabelPrivate: "true"}
	for _, o := range []client.Object{
		configTemplate("payments-api", "own", configv1alpha1.ConfigTemplateScopeNamespace, private),
		configTemplate("vela-tenant-payments", "shared", configv1alpha1.ConfigTemplateScopeNamespace, nil),
		configTemplate("vela-tenant-payments", "kept", configv1alpha1.ConfigTemplateScopeNamespace, private),
		configTemplate("vela-system", "registry", configv1alpha1.ConfigTemplateScopeSystem, nil),
		configTemplate("vela-system", "platform", configv1alpha1.ConfigTemplateScopeNamespace, nil),
		configTemplate("vela-system", "hidden", configv1alpha1.ConfigTemplateScopeNamespace, private),
		configTemplate("vela-system", "generated", configv1alpha1.ConfigTemplateScopeSystem, map[string]string{"sourcedefinition.oam.dev/name": "x"}),
		configTemplate("elsewhere", "theirs", configv1alpha1.ConfigTemplateScopeNamespace, nil),
		legacyTemplate("vela-system", "old"), legacyTemplate("vela-system", "registry"),
	} {
		require.NoError(t, c.Create(context.Background(), o))
	}
	return &views.Views{Client: c, Decider: access.Local{Reader: c}, Packages: pkgs}
}

func TestConfigTemplatesAreThoseAConfigHereMayUse(t *testing.T) {
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	access.AccessMode = access.ModeEnforce
	v := withTemplates(t)
	of := func(ns string) []string {
		all, err := v.ConfigTemplates(context.Background(), ns)
		require.NoError(t, err)
		b, err := json.Marshal(all)
		require.NoError(t, err)
		require.NotContains(t, string(b), "SECRETSAUCE")
		require.NotContains(t, string(b), `"schema"`, "a list has no schemas")
		return names(all, func(c api.ConfigTemplate) string { return c.Name })
	}
	require.Equal(t, []string{"payments-api.own", "vela-tenant-payments.shared", "vela-system.old", "vela-system.platform", "vela-system.registry"}, of("payments-api"))
	require.Equal(t, []string{"vela-system.old", "vela-system.registry"}, of("plain"), "outside a project: its own, and the system ones")
	require.Empty(t, of("payments-new"), "a project's namespace the project does not hold yet")
}

func TestAConfigTemplateSaysWhatToFillInAndNeverItsCode(t *testing.T) {
	v := withTemplates(t)
	for name, field := range map[string]string{"vela-system.registry": "host", "vela-system.old": "url"} {
		one, err := v.ConfigTemplate(context.Background(), "payments-api", name)
		require.NoError(t, err)
		b, err := json.Marshal(one)
		require.NoError(t, err)
		require.NotContains(t, string(b), "SECRETSAUCE")
		require.Contains(t, string(one.Spec.Schema.Raw), `"`+field+`"`)
	}
	one, err := v.ConfigTemplate(context.Background(), "payments-api", "vela-system.registry")
	require.NoError(t, err)
	one.Spec.Schema = nil
	require.Equal(t, api.ConfigTemplateSpec{Home: "vela-system", Name: "registry", Alias: "Alias", Description: "what it is", Scope: "system", Sensitive: true, Phase: "Available"}, one.Spec)
	// One that is hidden is answered as one that is not there.
	for _, name := range []string{"vela-system.hidden", "vela-tenant-payments.kept", "elsewhere.theirs", "vela-system.nothing"} {
		_, err := v.ConfigTemplate(context.Background(), "payments-api", name)
		require.True(t, apierrors.IsNotFound(err), name)
		require.NotContains(t, err.Error(), "private")
	}
}
