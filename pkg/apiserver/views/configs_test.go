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
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	authenticationv1 "k8s.io/api/authentication/v1"
	authorizationv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	api "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/apiserver/views"
)

var dev = authenticationv1.UserInfo{Username: "nuala", Groups: []string{"devs"}}

// configWriter lets nuala do the verbs given on Configs in payments-api. refuse fails a real write of the Config, or a
// dry run of it, as a webhook would.
func configWriter(t *testing.T, refuse func(dryRun bool) error, verbs ...string) (*views.ConfigWriter, client.Client) {
	t.Helper()
	inner := withTemplates(t).Client.(client.Client)
	open := configTemplate("vela-system", "open", configv1alpha1.ConfigTemplateScopeSystem, nil)
	open.Spec.Sensitive = false
	unread := configTemplate("vela-system", "unread", configv1alpha1.ConfigTemplateScopeSystem, nil)
	unread.Status = configv1alpha1.ConfigTemplateStatus{}
	require.NoError(t, inner.Create(context.Background(), open))
	require.NoError(t, inner.Create(context.Background(), unread))
	refused := func(o client.Object, dry []string) error {
		if _, ok := o.(*configv1alpha1.Config); ok && refuse != nil {
			return refuse(len(dry) > 0)
		}
		return nil
	}
	c := interceptor.NewClient(inner.(client.WithWatch), interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
			if r, ok := o.(*authorizationv1.SubjectAccessReview); ok {
				a := r.Spec.ResourceAttributes
				for _, v := range verbs {
					r.Status.Allowed = r.Status.Allowed || (r.Spec.User == "nuala" && a.Verb == v && a.Group == "config.oam.dev" && a.Resource == "configs" && a.Namespace == "payments-api")
				}
				return nil
			}
			if err := refused(o, (&client.CreateOptions{}).ApplyOptions(opts).DryRun); err != nil {
				return err
			}
			return c.Create(ctx, o, opts...)
		},
		Update: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.UpdateOption) error {
			if err := refused(o, (&client.UpdateOptions{}).ApplyOptions(opts).DryRun); err != nil {
				return err
			}
			return c.Update(ctx, o, opts...)
		},
	})
	return &views.ConfigWriter{Views: &views.Views{Client: c, Decider: access.Local{Reader: c}, Packages: pkgs}, Client: c}, c
}

func asked(template, properties string) *api.Config {
	return &api.Config{ObjectMeta: metav1.ObjectMeta{Name: "db"}, Spec: api.ConfigSpec{Template: template, Alias: "DB",
		Properties: &runtime.RawExtension{Raw: []byte(properties)}}}
}

func storedConfig(c client.Client) (cfg *configv1alpha1.Config, secret *corev1.Secret) {
	cfg, secret = &configv1alpha1.Config{}, &corev1.Secret{}
	if c.Get(context.Background(), client.ObjectKey{Namespace: "payments-api", Name: "db"}, cfg) != nil {
		cfg = nil
	}
	if c.Get(context.Background(), client.ObjectKey{Namespace: "payments-api", Name: "db-properties"}, secret) != nil {
		secret = nil
	}
	return cfg, secret
}

func TestTheHubKeepsASensitiveConfigsPropertiesInASecret(t *testing.T) {
	w, c := configWriter(t, nil, "create", "update")
	out, err := w.Write(context.Background(), "payments-api", asked("vela-system.registry", `{"host":"HUNTER2"}`), dev, false)
	require.NoError(t, err)
	b, err := json.Marshal(out)
	require.NoError(t, err)
	require.NotContains(t, string(b), "HUNTER2", "the answer does not repeat them")
	cfg, secret := storedConfig(c)
	require.Nil(t, cfg.Spec.Properties)
	require.Equal(t, "db-properties", cfg.Spec.PropertiesFrom.SecretRef.Name)
	require.Equal(t, &configv1alpha1.ConfigTemplateReference{Namespace: "vela-system", Name: "registry"}, cfg.Spec.TemplateRef)
	require.JSONEq(t, `{"host":"HUNTER2"}`, string(secret.Data["properties"]))
	require.Equal(t, "nuala", cfg.Annotations[views.AnnotationRequestedBy])
	require.Equal(t, "nuala", secret.Annotations[views.AnnotationRequestedBy])
	require.Len(t, secret.OwnerReferences, 1, "it goes with its Config")
	require.Equal(t, "Config", secret.OwnerReferences[0].Kind)

	_, err = w.Write(context.Background(), "payments-api", asked("vela-system.registry", `{"host":"next"}`), dev, false)
	require.NoError(t, err)
	_, secret = storedConfig(c)
	require.JSONEq(t, `{"host":"next"}`, string(secret.Data["properties"]))
	require.Len(t, secret.OwnerReferences, 1)
}

func TestTheHubWritesNoConfigTheCallerMayNot(t *testing.T) {
	refusedWith := func(is func(error) bool, says string, w *views.ConfigWriter, c client.Client, in *api.Config) {
		t.Helper()
		_, err := w.Write(context.Background(), "payments-api", in, dev, false)
		require.Error(t, err)
		require.True(t, is(err), "%v", err)
		require.Contains(t, err.Error(), says)
		require.NotContains(t, err.Error(), "HUNTER2")
		cfg, secret := storedConfig(c)
		require.Nil(t, cfg)
		require.Nil(t, secret)
	}
	w, c := configWriter(t, nil)
	refusedWith(apierrors.IsForbidden, "nuala may not create Configs", w, c, asked("vela-system.registry", `{"host":"x"}`))
	w, c = configWriter(t, nil, "create", "update")
	refusedWith(apierrors.IsNotFound, "not found", w, c, asked("vela-system.hidden", `{"host":"x"}`))
	refusedWith(apierrors.IsNotFound, "not found", w, c, asked("vela-system.made-up", `{"host":"x"}`))
	refusedWith(apierrors.IsBadRequest, "not sensitive", w, c, asked("vela-system.open", `{"host":"x"}`))
	refusedWith(apierrors.IsBadRequest, "/host: value must be a string", w, c, asked("vela-system.registry", `{"host":{"a":"HUNTER2"}}`))
	refusedWith(apierrors.IsBadRequest, "properties", w, c, asked("vela-system.registry", `["HUNTER2"]`))
	refusedWith(apierrors.IsServiceUnavailable, "not read", w, c, asked("vela-system.unread", `{"host":"x"}`))
	unnamed := asked("vela-system.registry", `{"host":"x"}`)
	unnamed.Name = "No/Good"
	_, err := w.Write(context.Background(), "payments-api", unnamed, dev, false)
	require.True(t, apierrors.IsBadRequest(err), "%v", err)
}

func TestTheHubReplacesAConfigOnlyForWhoeverMayUpdateIt(t *testing.T) {
	w, c := configWriter(t, nil, "create")
	_, err := w.Write(context.Background(), "payments-api", asked("vela-system.registry", `{"host":"first"}`), dev, false)
	require.NoError(t, err)
	_, err = w.Write(context.Background(), "payments-api", asked("vela-system.registry", `{"host":"HUNTER2"}`), dev, false)
	require.True(t, apierrors.IsForbidden(err), "%v", err)
	_, secret := storedConfig(c)
	require.JSONEq(t, `{"host":"first"}`, string(secret.Data["properties"]))
}

func TestTheHubOverwritesNoSecretThatIsNotTheConfigs(t *testing.T) {
	w, c := configWriter(t, nil, "create", "update")
	theirs := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "db-properties"}, Data: map[string][]byte{"a": []byte("theirs")}}
	require.NoError(t, c.Create(context.Background(), theirs))
	_, err := w.Write(context.Background(), "payments-api", asked("vela-system.registry", `{"host":"x"}`), dev, false)
	require.True(t, apierrors.IsConflict(err), "%v", err)
	cfg, secret := storedConfig(c)
	require.Nil(t, cfg)
	require.Equal(t, "theirs", string(secret.Data["a"]))
}

func TestAConfigThatIsRefusedLeavesNoSecretBehind(t *testing.T) {
	for name, when := range map[string]bool{"at the dry run": true, "at the write": false} {
		t.Run(name, func(t *testing.T) {
			w, c := configWriter(t, func(dry bool) error {
				if dry == when {
					return errors.New("a webhook says no")
				}
				return nil
			}, "create", "update")
			_, err := w.Write(context.Background(), "payments-api", asked("vela-system.registry", `{"host":"x"}`), dev, false)
			require.ErrorContains(t, err, "a webhook says no")
			cfg, secret := storedConfig(c)
			require.Nil(t, cfg)
			require.Nil(t, secret)
		})
	}
	w, c := configWriter(t, nil, "create", "update")
	_, err := w.Write(context.Background(), "payments-api", asked("vela-system.registry", `{"host":"x"}`), dev, true)
	require.NoError(t, err)
	cfg, secret := storedConfig(c)
	require.Nil(t, cfg, "a dry run writes nothing")
	require.Nil(t, secret)
}
