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

package oam

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
)

func TestRecordOwner(t *testing.T) {
	own := metav1.OwnerReference{Kind: "Application", Name: "web", UID: "a", Controller: ptr.To(true)}
	require.Equal(t, own, RecordOwner(context.Background(), own))

	ctx := WithRecordOwner(context.Background(), metav1.OwnerReference{Kind: "SpokeCluster", Name: "eu", UID: "c"})
	require.Equal(t, metav1.OwnerReference{Kind: "SpokeCluster", Name: "eu", UID: "c", Controller: ptr.To(true)}, RecordOwner(ctx, own))
	require.Nil(t, RecordOwner(ctx, metav1.OwnerReference{}).Controller, "the reference is as strong as the Application's would be")
}
