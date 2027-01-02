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

package apptemplate

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	utilcommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func templateAt(version string) *v1alpha1.ApplicationTemplate {
	return &v1alpha1.ApplicationTemplate{ObjectMeta: metav1.ObjectMeta{Name: "redis", Namespace: oam.SystemDefinitionNamespace,
		Annotations: map[string]string{v1alpha1.AnnotationTemplateVersion: version}}, Spec: redis()}
}

func revisionOf(t *v1alpha1.ApplicationTemplate) *v1alpha1.ApplicationTemplateRevision {
	version := t.Annotations[v1alpha1.AnnotationTemplateVersion]
	return &v1alpha1.ApplicationTemplateRevision{ObjectMeta: metav1.ObjectMeta{Name: tenancy.RevisionName(t.Name, version), Namespace: t.Namespace},
		Spec: v1alpha1.ApplicationTemplateRevisionSpec{Version: version, Hash: tenancy.SpecHash(t.Spec)}}
}

func hubWith(objs ...client.Object) client.Client {
	return fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(objs...).WithStatusSubresource(&v1alpha1.ApplicationTemplate{}).Build()
}

func TestPublished(t *testing.T) {
	ctx, tpl := context.Background(), templateAt("1.0.0")
	rev, err := Published(ctx, hubWith(), tpl)
	require.NoError(t, err)
	require.Nil(t, rev)
	hub := hubWith(revisionOf(tpl))
	rev, err = Published(ctx, hub, tpl)
	require.NoError(t, err)
	require.Equal(t, "1.0.0", rev.Spec.Version)
	tpl.Spec.Title = "Another"
	_, err = Published(ctx, hub, tpl)
	require.Equal(t, OtherContent{"redis", "1.0.0"}, err)
}

func TestSendKeepsWhatElseIsOnIt(t *testing.T) {
	ctx, old := context.Background(), templateAt("1.0.0")
	old.Annotations["team"] = "data"
	hub, next := hubWith(old), templateAt("1.1.0")
	next.Spec.Title = "Redis"
	require.NoError(t, Send(ctx, hub, next))
	live := &v1alpha1.ApplicationTemplate{}
	require.NoError(t, hub.Get(ctx, client.ObjectKeyFromObject(next), live))
	require.Equal(t, map[string]string{"team": "data", v1alpha1.AnnotationTemplateVersion: "1.1.0"}, live.Annotations)
	require.Equal(t, "Redis", live.Spec.Title)
	require.NoError(t, Send(ctx, hubWith(), next))
}

func TestAnswer(t *testing.T) {
	ctx, tpl := context.Background(), templateAt("1.0.0")
	_, err := Answer(ctx, hubWith(tpl), tpl, time.Second)
	require.ErrorIs(t, err, ErrNoAnswer)

	refused := tpl.DeepCopy()
	meta.SetStatusCondition(&refused.Status.Conditions, metav1.Condition{Type: ConditionPublished, Status: metav1.ConditionFalse, Reason: "RequirementsNotMet", Message: "needs addon redis"})
	started := time.Now()
	_, err = Answer(ctx, hubWith(refused), tpl, time.Minute)
	require.Equal(t, Refused{"needs addon redis"}, err)
	require.Less(t, time.Since(started), 10*time.Second, "an answer is not waited out")

	// The answer about the version before is still there when this one is published.
	hub := hubWith(refused)
	time.AfterFunc(700*time.Millisecond, func() { _ = hub.Create(context.Background(), revisionOf(tpl)) })
	rev, err := Answer(ctx, hub, tpl, time.Minute)
	require.NoError(t, err)
	require.Equal(t, "1.0.0", rev.Spec.Version)

	stopped, stop := context.WithCancel(ctx)
	stop()
	_, err = Answer(stopped, hubWith(tpl), tpl, time.Minute)
	require.ErrorIs(t, err, context.Canceled)
}
