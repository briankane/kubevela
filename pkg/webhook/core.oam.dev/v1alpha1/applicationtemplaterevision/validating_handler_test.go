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

package applicationtemplaterevision

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	utilcommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestAVersionInUseIsNotDeleted(t *testing.T) {
	app := func(ns, version string) client.Object {
		return &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "cache"},
			Spec: v1beta1.ApplicationSpec{Template: &v1beta1.ApplicationTemplateRef{Name: "redis", Version: version}}}
	}
	leaving := app("leaving", "1.4.0")
	now := metav1.NewTime(time.Now())
	leaving.SetDeletionTimestamp(&now)
	leaving.SetFinalizers([]string{"x/y"})
	v := &Validator{Reader: fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(leaving, app("e", "1.3.0"), app("d", "1.3.0"),
		app("c", "1.3.0"), app("b", "v1.3.0"), app("a", "1.2.0"), &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "a", Name: "plain"}}).Build()}
	del := func(ns, name string) (bool, string) {
		res := v.Handle(context.Background(), admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{
			Operation: admissionv1.Delete, Namespace: ns, Name: name}})
		return res.Allowed, res.Result.Message
	}
	ok, why := del("vela-system", "redis-v1.3.0")
	require.False(t, ok)
	require.Equal(t, "redis-v1.3.0 is in use by b/cache, c/cache, d/cache and 1 more: move them to another version first", why)
	ok, why = del("vela-system", "redis-v1.2.0")
	require.False(t, ok)
	require.Contains(t, why, "in use by a/cache:")
	for name, ns := range map[string]string{"redis-v1.4.0": "vela-system", "redis-v9.0.0": "vela-system", "redis-v1.3.0": "elsewhere"} {
		ok, _ = del(ns, name)
		require.True(t, ok, name)
	}
}
