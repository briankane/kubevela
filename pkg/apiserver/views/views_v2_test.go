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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	defv2alpha1 "github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/apiserver/views"
)

// A project sees the Definitions 2.0 Definitions it may use beside the
// legacy ones, by the kind their role is, and never their code.
func TestAProjectSeesTheV2DefinitionsItMayUse(t *testing.T) {
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	access.AccessMode = access.ModeEnforce
	c := hub()
	v2 := func(ns, name, role, header string) *defv2alpha1.Definition {
		return &defv2alpha1.Definition{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name},
			Spec: defv2alpha1.DefinitionSpec{Role: role, Name: name, Body: "SECRETSAUCE", Header: &runtime.RawExtension{Raw: []byte(header)}}}
	}
	ctx := context.Background()
	for _, d := range []*defv2alpha1.Definition{
		v2("vela-system", "v2-web", "#Component", `{"type":"component","description":"A v2 web service."}`),
		v2("vela-system", "v2-db", "#Component", `{"type":"component"}`),
		v2("vela-system", "on-push", "#Trigger", `{"type":"trigger"}`),
		v2("payments-api", "v2-local", "#Component", `{"type":"component"}`),
		v2("payments-api", "v2-sidecar", "#Trait", `{"type":"trait"}`),
	} {
		require.NoError(t, c.Create(ctx, d))
	}
	require.NoError(t, c.Create(ctx, use("v2", "componentdefinitions", "vela-system.v2-web")))
	require.NoError(t, c.Create(ctx, bind("payments-api", "v2")))
	v := &views.Views{Client: c, Decider: access.Local{Reader: c}, Packages: pkgs}

	defs, err := v.Definitions(ctx, "payments-api")
	require.NoError(t, err)
	require.Equal(t, []string{"payments-api.checkout", "payments-api.v2-local", "vela-system.v2-web", "vela-system.webservice"}, names(defs, func(d struct2) string { return d.Name }))
	web := defs[2]
	require.Equal(t, "component", web.Spec.Kind)
	require.Equal(t, "A v2 web service.", web.Spec.Description)
	require.Contains(t, web.Spec.Granted, "v2")
	b, err := json.Marshal(defs)
	require.NoError(t, err)
	require.NotContains(t, string(b), "SECRETSAUCE")
}
