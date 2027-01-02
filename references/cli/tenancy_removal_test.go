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

package cli

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	authnv1 "k8s.io/api/authentication/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func TestRestartUpgrade(t *testing.T) {
	now := metav1.Now()
	for name, tc := range map[string]struct {
		going, held     bool
		reason, message string
		refused         string
	}{
		"failed":              {held: true, reason: tenancy.RemovalOperationFailed},
		"refused before":      {held: true, reason: tenancy.RemovalRestartRefused},
		"nothing held":        {refused: "nothing holds the upgrade of Tenant acme"},
		"still running":       {held: true, reason: tenancy.RemovalWaitingForOperation, message: "waits for Operation x", refused: "has not failed: waits for Operation x"},
		"it is being removed": {going: true, held: true, reason: tenancy.RemovalOperationFailed, refused: "vela tenant restart-removal acme"},
	} {
		t.Run(name, func(t *testing.T) {
			acme := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}}
			if tc.going {
				acme.DeletionTimestamp, acme.Finalizers = &now, []string{tenancy.Finalizer}
			}
			if tc.held {
				acme.Status.Conditions = []metav1.Condition{{Type: tenancy.ConditionUpgradeHeld, Status: metav1.ConditionTrue, Reason: tc.reason, Message: tc.message}}
			}
			c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(acme).WithInterceptorFuncs(interceptor.Funcs{
				Create: func(_ context.Context, _ client.WithWatch, o client.Object, _ ...client.CreateOption) error {
					o.(*authnv1.SelfSubjectReview).Status.UserInfo.Username = "lee"
					return nil
				}}).Build()
			out := &bytes.Buffer{}
			cmd := TenantCommandGroup(oneClient{c}, "", util.IOStreams{Out: out, ErrOut: out})
			cmd.SetArgs([]string{"restart-upgrade", "acme"})
			err := cmd.Execute()
			require.NoError(t, c.Get(context.Background(), client.ObjectKeyFromObject(acme), acme))
			if tc.refused != "" {
				require.ErrorContains(t, err, tc.refused)
				require.Empty(t, acme.Annotations)
				return
			}
			require.NoError(t, err)
			require.Contains(t, out.String(), "restart the upgrade of Tenant acme")
			require.Equal(t, map[string]string{tenancy.AnnotationRestartUpgrade: "lee"}, acme.Annotations)
		})
	}
}

func TestRestartRemoval(t *testing.T) {
	now := metav1.Now()
	leaving := func(ns, name string, deleted bool) metav1.ObjectMeta {
		m := metav1.ObjectMeta{Namespace: ns, Name: name, Finalizers: []string{tenancy.Finalizer}}
		if deleted {
			m.DeletionTimestamp = &now
		}
		return m
	}
	conditions := func(reason, message string) []metav1.Condition {
		if reason == "" {
			return nil
		}
		is := metav1.ConditionTrue
		if reason == tenancy.RemovalReleased {
			is = metav1.ConditionFalse
		}
		return []metav1.Condition{{Type: tenancy.ConditionRemovalHeld, Status: is, Reason: reason, Message: message}}
	}
	for name, tc := range map[string]struct {
		live            bool
		reason, message string
		refused         string
	}{
		"failed":               {reason: tenancy.RemovalOperationFailed},
		"refused before":       {reason: tenancy.RemovalRestartRefused},
		"not deleted":          {live: true, refused: "is not being removed"},
		"not looked at yet":    {refused: "nothing holds"},
		"let go":               {reason: tenancy.RemovalReleased, refused: "nothing holds"},
		"still running":        {reason: tenancy.RemovalWaitingForOperation, message: "waits for Operation x", refused: "has not failed: waits for Operation x"},
		"waits for one before": {reason: tenancy.RemovalWaitingForOthers, message: "waits for Tenant b", refused: "has not failed: waits for Tenant b"},
	} {
		t.Run(name, func(t *testing.T) {
			tenant := &v1alpha1.Tenant{ObjectMeta: leaving("", "acme", !tc.live), Status: v1alpha1.TenantStatus{Conditions: conditions(tc.reason, tc.message)}}
			project := &v1alpha1.Project{ObjectMeta: leaving("vela-tenant-acme", "api", !tc.live), Status: v1alpha1.ProjectStatus{Conditions: conditions(tc.reason, tc.message)}}
			c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(tenant, project).WithInterceptorFuncs(interceptor.Funcs{
				Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
					who, ok := o.(*authnv1.SelfSubjectReview)
					require.True(t, ok)
					who.Status.UserInfo.Username = "lee"
					return nil
				}}).Build()
			out := &bytes.Buffer{}
			streams := util.IOStreams{Out: out, ErrOut: out}
			for _, one := range []struct {
				called string
				o      client.Object
				run    func() error
			}{
				{"Tenant acme", tenant, func() error {
					cmd := TenantCommandGroup(oneClient{c}, "", streams)
					cmd.SetArgs([]string{"restart-removal", "acme"})
					return cmd.Execute()
				}},
				{"project acme/api", project, func() error {
					cmd := ProjectCommandGroup(velacmd.NewTestFactory(&rest.Config{}, c), common.Args{}, "", streams)
					cmd.SetArgs([]string{"restart-removal", "acme/api"})
					return cmd.Execute()
				}},
			} {
				out.Reset()
				err := one.run()
				require.NoError(t, c.Get(context.Background(), client.ObjectKeyFromObject(one.o), one.o))
				if tc.refused != "" {
					require.ErrorContains(t, err, one.called)
					require.ErrorContains(t, err, tc.refused)
					require.Empty(t, one.o.GetAnnotations())
					continue
				}
				require.NoError(t, err)
				require.Contains(t, out.String(), one.called)
				require.Equal(t, "lee", one.o.GetAnnotations()[tenancy.AnnotationRestartRemoval])
			}
		})
	}
}
