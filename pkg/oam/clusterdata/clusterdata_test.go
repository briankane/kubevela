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

package clusterdata

import (
	"context"
	"errors"
	"testing"

	pkgmulticluster "github.com/kubevela/pkg/multicluster"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestWhatIsOnAClusterThatWouldGoWithIt(t *testing.T) {
	disposable := map[string]string{v1beta1.AnnotationDisposableData: "true"}
	claim := func(ns, name string, phase corev1.PersistentVolumeClaimPhase, annotations map[string]string) client.Object {
		return &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name, Annotations: annotations}, Status: corev1.PersistentVolumeClaimStatus{Phase: phase}}
	}
	for name, c := range map[string]struct {
		there  []client.Object
		denied string
		want   string
	}{
		"nothing":                       {},
		"a bound claim":                 {there: []client.Object{claim("team", "pg-1", corev1.ClaimBound, nil)}, want: "eu (team/pg-1)"},
		"a pending claim":               {there: []client.Object{claim("team", "pg-1", corev1.ClaimPending, nil)}},
		"a disposable claim":            {there: []client.Object{claim("team", "cache", corev1.ClaimBound, disposable)}},
		"a disposable namespace":        {there: []client.Object{claim("cache", "a", corev1.ClaimBound, nil), claim("team", "pg-1", corev1.ClaimBound, nil)}, want: "eu (team/pg-1)"},
		"many":                          {there: []client.Object{claim("t", "e", corev1.ClaimBound, nil), claim("t", "a", corev1.ClaimBound, nil), claim("t", "b", corev1.ClaimBound, nil), claim("t", "c", corev1.ClaimBound, nil), claim("t", "d", corev1.ClaimBound, nil)}, want: "eu (t/a, t/b, t/c and 2 more)"},
		"claims that can't be read":     {denied: "claims", want: "eu (can't tell: no answer)"},
		"namespaces that can't be read": {there: []client.Object{claim("cache", "a", corev1.ClaimBound, nil)}, denied: "namespaces", want: "eu (cache/a)"},
	} {
		t.Run(name, func(t *testing.T) {
			cache := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "cache", Annotations: disposable}}
			cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(append(c.there, cache)...).WithInterceptorFuncs(interceptor.Funcs{
				List: func(ctx context.Context, w client.WithWatch, l client.ObjectList, opts ...client.ListOption) error {
					at, _ := pkgmulticluster.ClusterFrom(ctx)
					require.Equal(t, "eu", at)
					_, claims := l.(*corev1.PersistentVolumeClaimList)
					if c.denied == "claims" && claims || c.denied == "namespaces" && !claims {
						return errors.New("no answer")
					}
					return w.List(ctx, l, opts...)
				}}).Build()
			sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Name: "eu"}}
			require.Equal(t, c.want, Says(Kept(context.Background(), cli, []*v1beta1.SpokeCluster{sc})))
			sc.Annotations = map[string]string{v1beta1.AnnotationDeleteData: "true"}
			require.Empty(t, Kept(context.Background(), cli, []*v1beta1.SpokeCluster{sc}))
		})
	}
}

func TestNeverReached(t *testing.T) {
	sc := &v1beta1.SpokeCluster{}
	sc.Status.Planes = []v1beta1.SpokeClusterPlane{{Stage: v1beta1.ClusterPlaneProvision, Run: &v1beta1.SpokeClusterPlaneRun{}}}
	require.True(t, NeverReached(sc))
	was := sc.DeepCopy()
	was.Status.ClusterInfo = &v1beta1.SpokeClusterInfo{}
	require.False(t, NeverReached(was), "it was once")
	sc.Status.Connection = v1beta1.ConnectionStateConnected
	require.False(t, NeverReached(sc))
}
