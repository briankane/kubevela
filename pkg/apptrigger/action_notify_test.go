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
	"encoding/json"
	"errors"
	"net/url"
	"testing"

	"github.com/kubevela/kube-trigger/pkg/engine"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	triggerv1alpha1 "github.com/kubevela/kube-trigger/api/core/v1alpha1"
	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

type sent struct {
	url    string
	header map[string]string
	body   map[string]interface{}
}

// sendTo swaps the notify client for one that records each post and answers
// code, or fails with err.
func sendTo(t *testing.T, code int, err error) *[]sent {
	t.Helper()
	var got []sent
	old := notifyPost
	notifyPost = func(_ context.Context, u string, header map[string]string, body []byte) (int, error) {
		s := sent{url: u, header: header}
		require.NoError(t, json.Unmarshal(body, &s.body))
		got = append(got, s)
		return code, err
	}
	t.Cleanup(func() { notifyPost = old })
	return &got
}

func notifyConfig(name string, props string) *configv1alpha1.Config {
	return &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: name},
		Spec: configv1alpha1.ConfigSpec{Properties: &runtime.RawExtension{Raw: []byte(props)}}}
}

func runNotify(t *testing.T, typ, props string, objs ...client.Object) error {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	require.NoError(t, triggerv1alpha1.AddToScheme(scheme))
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, configv1alpha1.AddToScheme(scheme))
	mapper := meta.NewDefaultRESTMapper(nil)
	mapper.Add(triggerv1alpha1.GroupVersion.WithKind("ActionDefinition"), meta.RESTScopeNamespace)
	mapper.Add(v1beta1.SchemeGroupVersion.WithKind("Application"), meta.RESTScopeNamespace)
	stored := app()
	objs = append(objs, stored)
	for _, d := range shippedDefinitions(t) {
		objs = append(objs, d)
	}
	cli := fake.NewClientBuilder().WithScheme(scheme).WithRESTMapper(mapper).WithObjects(objs...).Build()
	run, err := NewDefinitionAction(cli, &Operations{Reader: cli, Client: cli}, v1beta1.ApplicationTriggerAction{
		Type: typ, Properties: &runtime.RawExtension{Raw: []byte(props)}})
	require.NoError(t, err)
	return run.Run(context.Background(), engine.Event{Owner: Owner(stored), Trigger: "on-fail",
		Context: map[string]interface{}{"event": "workflow-failed", "data": map[string]interface{}{"name": "shop"}}})
}

func TestNotifySlackPostsThroughItsConfig(t *testing.T) {
	got := sendTo(t, 200, nil)
	require.NoError(t, runNotify(t, "notify-slack", `{"config":"team","text":"$(context.event) on $(context.data.name)"}`,
		notifyConfig("team", `{"url":"https://hooks.slack.com/services/T/B/secret"}`)))
	require.Len(t, *got, 1)
	require.Equal(t, "https://hooks.slack.com/services/T/B/secret", (*got)[0].url)
	require.Equal(t, map[string]interface{}{"text": "workflow-failed on shop"}, (*got)[0].body)
	require.Equal(t, "application/json", (*got)[0].header["Content-Type"])
}

func TestNotifyReadsASensitiveConfigsSecret(t *testing.T) {
	got := sendTo(t, 204, nil)
	cfg := &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "pager"},
		Spec: configv1alpha1.ConfigSpec{PropertiesFrom: &configv1alpha1.PropertiesReference{
			SecretRef: configv1alpha1.SecretKeySelector{Name: "pager-properties"}}}}
	secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "pager-properties"},
		Data: map[string][]byte{"properties": []byte(`{"url":"https://pager.example.com/hook","headers":{"Authorization":"Bearer t"}}`)}}
	require.NoError(t, runNotify(t, "notify-webhook", `{"config":"pager"}`, cfg, secret))
	require.Len(t, *got, 1)
	require.Equal(t, "Bearer t", (*got)[0].header["Authorization"])
	require.Equal(t, map[string]interface{}{"name": "shop", "namespace": "shop"}, (*got)[0].body["application"],
		"the default body names the Application")
	require.Equal(t, "workflow-failed", (*got)[0].body["event"].(map[string]interface{})["event"])
}

func TestNotifyWebhookSendsTheBodyGiven(t *testing.T) {
	got := sendTo(t, 200, nil)
	require.NoError(t, runNotify(t, "notify-webhook", `{"config":"hook","body":{"summary":"$(context.event)","severity":"high"}}`,
		notifyConfig("hook", `{"url":"https://example.com/in"}`)))
	require.Equal(t, map[string]interface{}{"summary": "workflow-failed", "severity": "high"}, (*got)[0].body)
}

func TestNotifyFailsWithoutRepeatingTheURL(t *testing.T) {
	team := notifyConfig("team", `{"url":"https://hooks.slack.com/services/T/B/secret"}`)
	sendTo(t, 0, &url.Error{Op: "Post", URL: "https://hooks.slack.com/services/T/B/secret", Err: errors.New("connection refused")})
	err := runNotify(t, "notify-slack", `{"config":"team","text":"x"}`, team)
	require.ErrorContains(t, err, "connection refused")
	require.NotContains(t, err.Error(), "secret")

	sendTo(t, 403, nil)
	err = runNotify(t, "notify-slack", `{"config":"team","text":"x"}`, team)
	require.ErrorContains(t, err, "answered 403")
	require.NotContains(t, err.Error(), "secret")

	require.ErrorContains(t, runNotify(t, "notify-slack", `{"config":"nope","text":"x"}`), "Config nope in shop")
	require.ErrorContains(t, runNotify(t, "notify-slack", `{"config":"bad","text":"x"}`, notifyConfig("bad", `{"url":"ftp://x"}`)),
		"url must be an http or https URL")
	require.ErrorContains(t, runNotify(t, "notify-slack", `{"config":"team"}`, team), "text")
}
