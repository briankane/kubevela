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
package clusterrollout

import (
	"maps"
	"slices"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/poolops"
)

func (f *fleet) runner() poolops.Runner {
	return poolops.Runner{Client: f.Client, Live: f.APIReader}
}

// poolOf is the pool sc is in, or nil.
func (f *fleet) poolOf(sc *v1beta1.SpokeCluster) (*v1beta1.ClusterPool, error) {
	name := sc.Labels[v1beta1.LabelClusterPool]
	if name == "" {
		return nil, nil
	}
	of := &v1beta1.ClusterPool{}
	if err := f.APIReader.Get(f.ctx, client.ObjectKey{Namespace: sc.Namespace, Name: name}, of); err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	if !metav1.IsControlledBy(sc, of) {
		return nil, nil
	}
	return of, nil
}

// beforeUpdate runs what the pool of sc has before an update, and says whether sc, which stands for c, may be moved. It has as
// long as it takes: the step's timeout is from when c is moved.
func (f *fleet) beforeUpdate(w *wave, c *v1beta1.ClusterRolloutCluster, sc *v1beta1.SpokeCluster) (bool, error) {
	pool, err := f.poolOf(sc)
	if err != nil || pool == nil {
		return err == nil, err
	}
	is, err := f.runner().BeforeUpdate(f.ctx, pool, sc, c.To)
	if err != nil {
		return false, err
	}
	if !is.Over {
		c.Status, c.Message, c.HeldSince = v1beta1.RolloutClusterWaiting, is.Says, nil
		w.waiting = append(w.waiting, c.Name+": "+is.Says)
		return false, nil
	}
	was := sc.DeepCopy()
	poolops.Updated(pool, sc)
	if maps.Equal(was.Annotations, sc.Annotations) {
		return true, nil
	}
	return true, clusterrequires.Patch(f.ctx, f.Client, sc, was, true)
}

// updated forgets what was run before sc was moved. It goes after the move, so that a move that has to be made again runs
// nothing again.
func (f *fleet) updated(sc *v1beta1.SpokeCluster) error {
	if sc.Annotations[v1beta1.AnnotationPoolMemberUpdating] == "" {
		return nil
	}
	was := sc.DeepCopy()
	delete(sc.Annotations, v1beta1.AnnotationPoolMemberUpdating)
	return clusterrequires.Patch(f.ctx, f.Client, sc, was, false)
}

// look sees whether sc, which stands for c, is good, and whether what its pool has after an update is over.
func (f *fleet) look(w *wave, c *v1beta1.ClusterRolloutCluster, sc *v1beta1.SpokeCluster) error {
	w.look(c, sc, c.To)
	if c.Status != v1beta1.RolloutClusterMoved || sc.Annotations[v1beta1.AnnotationPoolMemberUpdated] == "" {
		return nil
	}
	pool, err := f.poolOf(sc)
	if err != nil {
		return err
	}
	if pool == nil {
		return f.runner().Forget(f.ctx, sc)
	}
	is, err := f.runner().AfterUpdate(f.ctx, pool, sc)
	if err != nil || is.Over {
		return err
	}
	w.done = slices.DeleteFunc(w.done, func(n string) bool { return n == sc.Name })
	if is.Failed {
		w.bad(c, is.Says)
		return nil
	}
	c.Status, c.Message = v1beta1.RolloutClusterMoving, is.Says
	w.waiting = append(w.waiting, sc.Name+": "+is.Says)
	return nil
}
