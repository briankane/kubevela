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

// Package clusterpool has what says that a member of a ClusterPool is on its way out.
package clusterpool

import (
	"context"
	"strconv"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// AnnotationJoined marks a member's Application once the member had a SpokeCluster.
const AnnotationJoined = "clusterpool.core.oam.dev/joined"

// Leaving says whether a member is on its way out: it was picked, or a part of it went already. app and spoke are nil where
// they are not there.
func Leaving(app *v1beta1.Application, spoke *v1beta1.SpokeCluster) bool {
	switch {
	case app == nil, app.DeletionTimestamp != nil:
		return true
	case spoke == nil:
		return app.Annotations[AnnotationJoined] != "" || app.Annotations[v1beta1.AnnotationPoolMemberLeaving] != ""
	}
	return spoke.DeletionTimestamp != nil || spoke.Annotations[v1beta1.AnnotationPoolMemberLeaving] != ""
}

// Leave marks a member to go.
func Leave(ctx context.Context, cli client.Client, app *v1beta1.Application, spoke *v1beta1.SpokeCluster) error {
	var o client.Object = app
	if spoke != nil {
		o = spoke
	}
	return Annotate(ctx, cli, o, v1beta1.AnnotationPoolMemberLeaving, metav1.Now().UTC().Format(time.RFC3339))
}

// Annotate sets one annotation of o, and writes nothing else.
func Annotate(ctx context.Context, cli client.Client, o client.Object, key, value string) error {
	was := o.DeepCopyObject().(client.Object)
	a := o.GetAnnotations()
	if a == nil {
		a = map[string]string{}
	}
	a[key] = value
	o.SetAnnotations(a)
	return cli.Patch(ctx, o, client.MergeFrom(was))
}

// Index is the number of the member that o is of, or nil.
func Index(o client.Object) *int32 {
	i, err := strconv.ParseInt(o.GetLabels()[v1beta1.LabelClusterPoolIndex], 10, 32)
	if err != nil || i < 0 {
		return nil
	}
	return ptr.To(int32(i))
}
