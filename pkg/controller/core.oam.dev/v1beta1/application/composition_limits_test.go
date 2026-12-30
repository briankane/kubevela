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

package application

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	kvhttp "github.com/kubevela/pkg/cue/cuex/providers/http"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/callmode"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/guardedhttp"
	utilcommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestCompositionSettingsLimitHosts(t *testing.T) {
	props := &compositionSettingsProps{}
	require.NoError(t, json.Unmarshal([]byte(`{"rateLimits": [
		{"host": "api.github.com", "perSecond": 5, "burst": 10},
		{"host": "dbaas.example.com", "perSecond": 0.5}]}`), props))
	limits, err := props.hostLimits()
	require.NoError(t, err)
	require.Equal(t, map[string]guardedhttp.HostLimit{
		"api.github.com":    {PerSecond: 5, Burst: 10},
		"dbaas.example.com": {PerSecond: 0.5, Burst: 1},
	}, limits)

	require.NoError(t, json.Unmarshal([]byte(`{"rateLimits": [{"host": "a.example.com", "perSecond": 1}, {"host": "A.example.com", "perSecond": 2}]}`), props))
	_, err = props.hostLimits()
	require.ErrorContains(t, err, `rateLimits names a.example.com twice`)
}

func TestAPreviewIsHeldToTheHostLimits(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()
	t.Cleanup(func() { guardedhttp.SetHostLimits(nil) })
	settings := &configv1alpha1.Config{
		ObjectMeta: metav1.ObjectMeta{Name: CompositionSettingsName, Namespace: "vela-system"},
		Spec: configv1alpha1.ConfigSpec{Properties: &runtime.RawExtension{
			Raw: []byte(`{"rateLimits":[{"host":"127.0.0.1","perSecond":0.1,"burst":1}]}`)}},
	}
	cli := fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithRuntimeObjects(settings).Build()
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "team-a"}}
	_, err := PlanApplication(context.Background(), cli, app, nil)
	require.NoError(t, err)

	ctx := callmode.WithBackoff(context.Background(), &callmode.Backoff{})
	params := &kvhttp.DoParams{Params: kvhttp.RequestVars{Method: http.MethodGet, URL: server.URL}}
	_, err = guardedhttp.Do(ctx, params)
	require.NoError(t, err, "within the burst")
	_, err = guardedhttp.Do(ctx, params)
	require.ErrorContains(t, err, "rate limited by 127.0.0.1", "the preview's process holds to the limits too")
}
