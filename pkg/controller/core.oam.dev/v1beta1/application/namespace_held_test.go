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
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	common2 "github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestNamespaceNotHeld(t *testing.T) {
	ns := func(name string, l map[string]string) *corev1.Namespace {
		return &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name, Labels: l}}
	}
	cli := fake.NewClientBuilder().WithScheme(common2.Scheme).WithObjects(
		ns("plain", nil),
		ns("retired", map[string]string{tenancy.LabelRetired: "true", tenancy.LabelProject: "old"}),
		ns("unheld", map[string]string{tenancy.LabelProject: "new"}),
		ns("legacy", nil),
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-shop", Name: "web"}, Spec: v1alpha1.ProjectSpec{Namespace: "legacy"}},
		ns("held", map[string]string{tenancy.LabelProject: "api"}),
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-shop", Name: "api"},
			Status: v1alpha1.ProjectStatus{Namespace: "held", Phase: v1alpha1.NamespaceReady}},
	).Build()
	was := access.AccessMode
	t.Cleanup(func() { access.AccessMode = was })
	for _, tc := range []struct {
		ns   string
		mode access.Mode
		off  bool
		want string
	}{
		{ns: "plain", mode: access.ModeEnforce},
		{ns: "held", mode: access.ModeEnforce},
		{ns: "retired", mode: access.ModeEnforce, want: "NamespaceRetired"},
		{ns: "retired", mode: access.ModeOff, want: "NamespaceRetired"},
		{ns: "retired", mode: access.ModeEnforce, off: true},
		{ns: "unheld", mode: access.ModeEnforce, want: "ProjectNotReady"},
		// Applications act as KubeVela there whether the project holds the namespace or not.
		{ns: "unheld", mode: access.ModeAudit},
		// What ran there before the project came goes on until the project holds it.
		{ns: "legacy", mode: access.ModeEnforce},
	} {
		t.Run(tc.ns+"/"+string(tc.mode), func(t *testing.T) {
			featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, !tc.off)
			access.AccessMode = tc.mode
			reason, err := namespaceNotHeld(context.Background(), cli, &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: tc.ns}})
			require.Equal(t, tc.want, string(reason))
			require.Equal(t, tc.want != "", err != nil)
		})
	}
}
