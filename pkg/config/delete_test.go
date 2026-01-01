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
package config

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// A project's developer writes Configs and reads no Secrets.
func TestDeletingAConfigWithoutReadingSecrets(t *testing.T) {
	ctx := context.Background()
	for name, c := range map[string]struct {
		change func(*configv1alpha1.Config)
		kept   bool
	}{
		"one with nothing in a Secret": {func(*configv1alpha1.Config) {}, false},
		"one the hub wrote for them, whose Secret goes with it": {func(c *configv1alpha1.Config) {
			c.Spec.PropertiesFrom = &configv1alpha1.PropertiesReference{}
			c.Annotations = map[string]string{AnnotationRequestedBy: "ann"}
		}, false},
		"one somebody else wrote, whose Secret stays": {func(c *configv1alpha1.Config) {
			c.Spec.PropertiesFrom = &configv1alpha1.PropertiesReference{}
		}, true},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "ns", Name: "db"}}
			c.change(cfg)
			cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(cfg).WithInterceptorFuncs(interceptor.Funcs{
				Get: func(ctx context.Context, w client.WithWatch, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
					if _, ok := o.(*corev1.Secret); ok {
						return apierrors.NewForbidden(corev1.Resource("secrets"), key.Name, nil)
					}
					return w.Get(ctx, key, o, opts...)
				}}).Build()
			err := NewConfigFactory(cli).DeleteConfig(ctx, "ns", "db")
			if c.kept {
				require.ErrorIs(t, err, ErrPropertiesSecretKept)
				require.ErrorContains(t, err, "ns/db-properties")
			} else {
				require.NoError(t, err)
			}
			require.True(t, apierrors.IsNotFound(cli.Get(ctx, client.ObjectKeyFromObject(cfg), &configv1alpha1.Config{})), "the Config is gone either way")
		})
	}
}
