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

package clusterpool

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	autoscalingv1 "k8s.io/api/autoscaling/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/webhook/core.oam.dev/v1beta1/clusterplane"
)

// web is a pool of 2, with one of its clusters there.
func web() (*v1beta1.ClusterPool, *v1beta1.SpokeCluster) {
	pool := &v1beta1.ClusterPool{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "web", UID: "web"}, Spec: v1beta1.ClusterPoolSpec{Replicas: ptr.To(int32(2))}}
	pool.Spec.Template.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: "std"}
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "web-a",
		OwnerReferences: []metav1.OwnerReference{{APIVersion: v1beta1.SchemeGroupVersion.String(), Kind: fleet.PoolKind, Name: "web", UID: "web", Controller: ptr.To(true)}}}}
	return pool, sc
}

func TestWhoDeletesClustersThroughAPoolMayDeleteThem(t *testing.T) {
	scale := func(n int32) func(*v1beta1.ClusterPool) {
		return func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(n) }
	}
	for name, tc := range map[string]struct {
		op      admissionv1.Operation
		change  func(*v1beta1.ClusterPool)
		empty   bool
		deletes bool
	}{
		"create":                   {op: admissionv1.Create},
		"more":                     {op: admissionv1.Update, change: scale(3)},
		"fewer":                    {op: admissionv1.Update, change: scale(1), deletes: true},
		"another blueprint":        {op: admissionv1.Update, change: func(p *v1beta1.ClusterPool) { p.Spec.Template.Spec.BlueprintRef.Name = "gpu" }, deletes: true},
		"with their data":          {op: admissionv1.Update, change: func(p *v1beta1.ClusterPool) { p.Spec.DeleteData = true }, deletes: true},
		"a finalizer":              {op: admissionv1.Update, change: func(p *v1beta1.ClusterPool) { p.Finalizers = []string{"a/b"} }},
		"delete":                   {op: admissionv1.Delete, deletes: true},
		"delete with none of them": {op: admissionv1.Delete, empty: true},
	} {
		t.Run(name, func(t *testing.T) {
			was, sc := web()
			var there []client.Object
			if !tc.empty {
				there = append(there, sc)
			}
			next := was.DeepCopy()
			if tc.change != nil {
				tc.change(next)
			}
			for _, who := range []string{"ann", "bea"} {
				answer := ask(t, tc.op, who, was, next, nil, there...)
				if who == "ann" || !tc.deletes {
					require.True(t, answer.Allowed, answer.Result)
					continue
				}
				require.False(t, answer.Allowed)
				require.Equal(t, int32(http.StatusForbidden), answer.Result.Code)
				require.Contains(t, answer.Result.Message, "bea may not delete spokeclusters in infra")
			}
		})
	}
}

// The scale subresource sends the pool's Scale, not the pool.
func TestAPoolScaledDownThroughItsScaleIsAskedToo(t *testing.T) {
	pool, sc := web()
	for who, replicas := range map[string][]int32{"ann": {1, 2, 3}, "bea": {2, 3}} {
		for _, n := range replicas {
			require.True(t, askScale(t, who, n, pool, sc).Allowed, "%s to %d", who, n)
		}
	}
	answer := askScale(t, "bea", 1, pool, sc)
	require.False(t, answer.Allowed)
	require.Contains(t, answer.Result.Message, "bea may not delete spokeclusters in infra")
}

func TestAPoolWithDataIsNotDeleted(t *testing.T) {
	pool, sc := web()
	claim := &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "pg-1"}, Status: corev1.PersistentVolumeClaimStatus{Phase: corev1.ClaimBound}}
	require.True(t, ask(t, admissionv1.Delete, "ann", pool, nil, nil, sc, claim).Allowed, "it was never open to Applications")
	sc.Annotations = map[string]string{v1beta1.AnnotationPoolMemberPlaced: "2026-12-28T00:00:00Z"}
	require.True(t, ask(t, admissionv1.Delete, "ann", pool, nil, nil, sc).Allowed)
	answer := ask(t, admissionv1.Delete, "ann", pool, nil, nil, sc, claim)
	require.False(t, answer.Allowed)
	require.Contains(t, answer.Result.Message, "deleting pool web would lose data: web-a (team/pg-1). Set spec.deleteData to override")
	going := sc.DeepCopy()
	going.DeletionTimestamp, going.Finalizers = ptr.To(metav1.Now()), []string{"a/b"}
	require.False(t, ask(t, admissionv1.Delete, "ann", pool, nil, nil, going, claim).Allowed, "its pool has not looked at it yet")
	going.Annotations[v1beta1.AnnotationPoolMemberDrained] = "2026-12-28T00:00:00Z"
	require.True(t, ask(t, admissionv1.Delete, "ann", pool, nil, nil, going, claim).Allowed, "it is being taken down")
	pool.Spec.DeleteData = true
	require.True(t, ask(t, admissionv1.Delete, "ann", pool, nil, nil, sc, claim).Allowed)
}

func TestWhatCannotBeAskedIsRefused(t *testing.T) {
	was, sc := web()
	next := was.DeepCopy()
	next.Spec.Replicas = ptr.To(int32(1))
	require.False(t, ask(t, admissionv1.Update, "ann", was, next, errors.New("down"), sc).Allowed)
}

func ask(t *testing.T, op admissionv1.Operation, who string, was, next *v1beta1.ClusterPool, fails error, there ...client.Object) admission.Response {
	t.Helper()
	req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: op, Namespace: "infra", UserInfo: authnv1.UserInfo{Username: who}}}
	var err error
	if op != admissionv1.Create {
		req.OldObject.Raw, err = json.Marshal(was)
		require.NoError(t, err)
	}
	if op != admissionv1.Delete {
		req.Object.Raw, err = json.Marshal(next)
		require.NoError(t, err)
	}
	cli := answering(t, fails, there...)
	return Validator{Client: cli, Reader: cli, Runs: &clusterplane.Validator{Client: cli, Decider: annInvokes{}}}.Handle(context.Background(), req)
}

func askScale(t *testing.T, who string, replicas int32, there ...client.Object) admission.Response {
	t.Helper()
	scale := func(n int32) (out runtime.RawExtension) {
		var err error
		out.Raw, err = json.Marshal(&autoscalingv1.Scale{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "web"}, Spec: autoscalingv1.ScaleSpec{Replicas: n}})
		require.NoError(t, err)
		return out
	}
	req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: admissionv1.Update, Namespace: "infra", Name: "web", SubResource: "scale",
		UserInfo: authnv1.UserInfo{Username: who}, OldObject: scale(2), Object: scale(replicas)}}
	cli := answering(t, nil, there...)
	return Validator{Client: cli, Reader: cli, Runs: &clusterplane.Validator{Client: cli, Decider: annInvokes{}}}.Handle(context.Background(), req)
}

// answering is a hub where ann may delete clusters in infra and nobody else may. A review fails with fails.
func answering(t *testing.T, fails error, there ...client.Object) client.Client {
	return interceptor.NewClient(fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(there...).Build(), interceptor.Funcs{
		Create: func(_ context.Context, _ client.WithWatch, o client.Object, _ ...client.CreateOption) error {
			r := o.(*authzv1.SubjectAccessReview)
			if r.Spec.ResourceAttributes.Verb == access.VerbUse {
				require.Equal(t, authzv1.ResourceAttributes{Verb: "use", Version: "v1", Resource: "serviceaccounts", Namespace: "infra", Name: "ops"}, *r.Spec.ResourceAttributes)
				r.Status.Allowed = r.Spec.User == "ann" || r.Spec.User == "cat"
				return fails
			}
			require.Equal(t, authzv1.ResourceAttributes{Verb: "delete", Group: "core.oam.dev", Resource: "spokeclusters", Namespace: "infra"}, *r.Spec.ResourceAttributes)
			r.Status.Allowed = r.Spec.User == "ann"
			return fails
		}})
}

// annInvokes lets ann invoke every template, and nobody else.
type annInvokes struct{}

func (annInvokes) Decide(_ context.Context, r access.Request) (access.Decision, error) {
	return access.Decision{Allowed: r.Subject.User == "ann" && r.Verb == access.VerbInvoke}, nil
}

func TestWhoHasAPoolRunAnOperationMayRunItThemselves(t *testing.T) {
	tmpl := func(name string, scope v2alpha1.OperationAttachScope) client.Object {
		return &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: name}, Spec: v2alpha1.OperationTemplateSpec{Attach: v2alpha1.OperationAttach{Scope: scope}}}
	}
	there := []client.Object{tmpl("smoke", v2alpha1.OperationAttachScopeNone), tmpl("of-app", v2alpha1.OperationAttachScopeApplication), tmpl("of-cluster", v2alpha1.OperationAttachScopeCluster)}
	with := func(names ...string) *v1beta1.ClusterPool {
		pool, _ := web()
		for _, n := range names {
			pool.Spec.Operations = append(pool.Spec.Operations, v1beta1.ClusterPoolOperation{When: v1beta1.PoolJoin, Template: n, ServiceAccountName: "ops"})
		}
		return pool
	}
	bigger := with("smoke")
	bigger.Spec.Replicas = ptr.To(int32(9))
	later := with("smoke")
	later.Spec.Operations[0].When = v1beta1.PoolBeforeRemove
	for name, tc := range map[string]struct {
		who, refused string
		was, next    *v1beta1.ClusterPool
	}{
		"who may do both":                 {who: "ann", next: with("smoke")},
		"who may not invoke it":           {who: "cat", next: with("smoke"), refused: "spec.operations[0].template: Forbidden: cat may not invoke OperationTemplate infra/smoke"},
		"who may not use the account":     {who: "bea", next: with("smoke"), refused: "bea may not use ServiceAccount infra/ops"},
		"one added":                       {who: "bea", was: with(), next: with("smoke"), refused: "may not use"},
		"one run at another point":        {who: "bea", was: with("smoke"), next: later, refused: "may not use"},
		"more clusters":                   {who: "bea", was: with("smoke"), next: bigger},
		"one taken out":                   {who: "bea", was: with("smoke"), next: with()},
		"a template that is not there":    {who: "ann", next: with("gone"), refused: "Not found"},
		"a template for Applications":     {who: "ann", next: with("of-app"), refused: "attach.scope Cluster or None"},
		"a template for clusters":         {who: "ann", next: with("of-cluster")},
		"another, beside one it had then": {who: "ann", was: with("smoke"), next: with("smoke", "of-app"), refused: "spec.operations[1].template"},
	} {
		t.Run(name, func(t *testing.T) {
			op := admissionv1.Create
			if tc.was != nil {
				op = admissionv1.Update
			}
			answer := ask(t, op, tc.who, tc.was, tc.next, nil, there...)
			require.Equal(t, tc.refused == "", answer.Allowed, answer.Result)
			if tc.refused != "" {
				require.Contains(t, answer.Result.Message, tc.refused)
			}
		})
	}
}
