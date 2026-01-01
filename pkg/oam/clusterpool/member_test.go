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
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func TestWhatAMemberWaitsFor(t *testing.T) {
	const failed, done, running = v1beta1.PoolOperationFailed, v1beta1.PoolOperationSucceeded, v1beta1.PoolOperationRunning
	op := func(name string, when v1beta1.ClusterPoolOperationWhen, change string, r v1beta1.PoolOperationResult) v1beta1.SpokeClusterPoolOperation {
		return v1beta1.SpokeClusterPoolOperation{Operation: name, When: when, For: change, Result: r}
	}
	placed := map[string]string{v1beta1.AnnotationPoolMemberPlaced: "1"}
	with := func(key, value string) map[string]string {
		return map[string]string{v1beta1.AnnotationPoolMemberPlaced: "1", key: value}
	}
	for name, tc := range map[string]struct {
		marks map[string]string
		ops   []v1beta1.SpokeClusterPoolOperation
		want  string
	}{
		"nothing":                       {},
		"what it joins with":            {ops: []v1beta1.SpokeClusterPoolOperation{op("a", v1beta1.PoolJoin, "join", done), op("b", v1beta1.PoolJoin, "join", running)}, want: "b"},
		"one it joined without":         {marks: placed, ops: []v1beta1.SpokeClusterPoolOperation{op("a", v1beta1.PoolJoin, "join", failed)}},
		"one that failed as it goes":    {marks: with(v1beta1.AnnotationPoolMemberGoing, "5"), ops: []v1beta1.SpokeClusterPoolOperation{op("a", v1beta1.PoolBeforeRemove, "5", failed)}, want: "a"},
		"one of a removal called off":   {marks: placed, ops: []v1beta1.SpokeClusterPoolOperation{op("a", v1beta1.PoolBeforeRemove, "5", failed)}},
		"one of an earlier removal":     {marks: with(v1beta1.AnnotationPoolMemberGoing, "6"), ops: []v1beta1.SpokeClusterPoolOperation{op("a", v1beta1.PoolBeforeRemove, "5", failed)}},
		"before an update":              {marks: with(v1beta1.AnnotationPoolMemberUpdating, "5 to"), ops: []v1beta1.SpokeClusterPoolOperation{op("a", v1beta1.PoolBeforeUpdate, "5", running)}, want: "a"},
		"after an update":               {marks: with(v1beta1.AnnotationPoolMemberUpdated, "5"), ops: []v1beta1.SpokeClusterPoolOperation{op("a", v1beta1.PoolAfterUpdate, "5", failed)}, want: "a"},
		"the one in place of a failure": {ops: []v1beta1.SpokeClusterPoolOperation{op("a", v1beta1.PoolJoin, "join", failed), op("b", v1beta1.PoolJoin, "join", done)}},
		"none, once it goes":            {marks: map[string]string{v1beta1.AnnotationPoolMemberLeaving: "1"}, ops: []v1beta1.SpokeClusterPoolOperation{op("a", v1beta1.PoolJoin, "join", failed)}},
	} {
		t.Run(name, func(t *testing.T) {
			sc := &v1beta1.SpokeCluster{}
			sc.Annotations, sc.Status.PoolOperations = tc.marks, tc.ops
			got := ""
			if is := WaitsFor(sc); is != nil {
				got = is.Operation
			}
			require.Equal(t, tc.want, got)
		})
	}
}
