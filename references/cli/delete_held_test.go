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
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

func TestDeleteSaysWhatAnApplicationWaitsFor(t *testing.T) {
	was := removalSaid
	removalSaid = 300 * time.Millisecond
	defer func() { removalSaid = was }()
	backup := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "last-backup"}}
	backup.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeApplication, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
	other := backup.DeepCopy()
	other.Name, other.Spec.Attach.Selector = "of-others", &metav1.LabelSelector{MatchLabels: map[string]string{"tier": "dev"}}
	const waits = "waits for Operation team/remove-shop"
	for name, tc := range map[string]struct {
		there          []client.Object
		held           corev1.ConditionStatus
		phase          common.ApplicationPhase
		orphan, unread bool
		gone, without  bool
		leaving        corev1.ConditionStatus
		want           string
	}{
		"held for a component":                            {there: []client.Object{componentRemovalOf("dump", "postgres")}, phase: common.ApplicationDeleting, leaving: corev1.ConditionTrue, want: "db is still in cluster local"},
		"with nothing to run for others":                  {there: []client.Object{componentRemovalOf("dump", "redis")}},
		"KubeVela has not seen, with one for a component": {there: []client.Object{componentRemovalOf("dump", "postgres")}, want: "OperationTemplate dump runs first, and KubeVela has not started it"},
		"held":                        {there: []client.Object{backup}, held: corev1.ConditionTrue, want: waits},
		"let go":                      {there: []client.Object{backup}, held: corev1.ConditionFalse},
		"gone already":                {there: []client.Object{backup}, gone: true},
		"going, with Operations off":  {there: []client.Object{backup}, phase: common.ApplicationDeleting},
		"that KubeVela has not seen":  {there: []client.Object{backup}, want: "OperationTemplate last-backup runs first, and KubeVela has not started it"},
		"for which there is none":     {there: []client.Object{other}},
		"whose workloads stay":        {there: []client.Object{backup}, orphan: true},
		"on a hub with no Operations": {without: true},
		"by who may not read, held":   {unread: true, held: corev1.ConditionTrue, want: waits},
		"by who may not read, let go": {unread: true, phase: common.ApplicationDeleting},
	} {
		t.Run(name, func(t *testing.T) {
			app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "shop"}}
			app.Spec.Components = []common.ApplicationComponent{{Name: "db", Type: "postgres@v1"}}
			app.Status.Phase = tc.phase
			if tc.leaving != "" {
				app.Status.SetConditions(condition.Condition{Type: tenancy.ConditionComponentRemovalHeld, Status: tc.leaving, Message: "db is still in cluster local"})
			}
			if tc.held != "" {
				app.Status.SetConditions(condition.Condition{Type: tenancy.ConditionRemovalHeld, Status: tc.held, Message: waits})
			}
			if tc.orphan {
				app.Finalizers = []string{oam.FinalizerOrphanResource}
			}
			if !tc.gone {
				tc.there = append(tc.there, app)
			}
			hub := removalClient(tc.there...)
			cli := client.Client(hub)
			if tc.without {
				cli = withoutOperations(hub)
			}
			if tc.unread {
				cli = interceptor.NewClient(hub, interceptor.Funcs{List: func(context.Context, client.WithWatch, client.ObjectList, ...client.ListOption) error {
					return kerrors.NewForbidden(v2alpha1.Resource("operationtemplates"), "", nil)
				}})
			}
			got, err := removalWaits(context.Background(), cli, app)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}
