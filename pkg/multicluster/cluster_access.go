/*
Copyright 2021 The KubeVela Authors.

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

package multicluster

import (
	"context"
	"fmt"
	"time"

	pkgmulticluster "github.com/kubevela/pkg/multicluster"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	// LabelClusterAccess is on each ClusterRole and ClusterRoleBinding that KubeVela keeps on a joined cluster for the
	// platform's people. They go when the cluster is detached.
	LabelClusterAccess = "access.oam.dev/cluster-access"
	// AnnotationDetaching is "true" on the credential Secret of a cluster that is being detached. Nothing more is to be given
	// on the cluster.
	AnnotationDetaching = "access.oam.dev/detaching"

	// accessRemovalTimeout is how long a detach waits for the cluster.
	accessRemovalTimeout = 10 * time.Second
)

// accessSettles is how long a write that was under way when the cluster was marked may take to land.
var accessSettles = 2 * time.Second

// DetachClusterAccessOption has a detach first take off the cluster the access that KubeVela keeps there.
type DetachClusterAccessOption struct {
	// Client must reach the cluster that the context names. One that reads or writes the hub whatever the context says, as a
	// manager's does, would take the access away from the hub.
	Client client.Client
	// Left is told why any of it is still there. The detach goes on.
	Left func(error)
}

// ApplyToArgs apply to args
func (op DetachClusterAccessOption) ApplyToArgs(args *DetachClusterArgs) {
	args.access = op
}

// takeAccess takes KubeVela's access off the cluster that secret registers, where it was asked to, and marks secret as going.
// undo takes the mark off again, for a cluster that stays registered.
func (op DetachClusterAccessOption) takeAccess(ctx context.Context, hub client.Client, secret *corev1.Secret) (undo func()) {
	if op.Client == nil {
		return func() {}
	}
	mark := func(going bool) error {
		was := secret.DeepCopy()
		if going {
			metav1.SetMetaDataAnnotation(&secret.ObjectMeta, AnnotationDetaching, "true")
		} else {
			delete(secret.Annotations, AnnotationDetaching)
		}
		return hub.Patch(ctx, secret, client.MergeFrom(was))
	}
	err := mark(true)
	if err == nil {
		err = removeAccess(ctx, op.Client, secret.Name)
	}
	if err != nil {
		klog.InfoS("Access that KubeVela keeps on a cluster may still be there after it is detached", "cluster", secret.Name, "err", err)
		if op.Left != nil {
			op.Left(err)
		}
	}
	return func() {
		if err := mark(false); err != nil {
			klog.InfoS("A cluster that was not detached is still marked as going", "cluster", secret.Name, "err", err)
		}
	}
}

func removeAccess(ctx context.Context, on client.Client, cluster string) error {
	ctx, cancel := context.WithTimeout(pkgmulticluster.WithCluster(ctx, cluster), accessRemovalTimeout)
	defer cancel()
	remove := func() error {
		// Bindings go first, so that nothing is left bound to a role that is gone.
		for _, o := range []client.Object{&rbacv1.ClusterRoleBinding{}, &rbacv1.ClusterRole{}} {
			if err := on.DeleteAllOf(ctx, o, client.MatchingLabels{LabelClusterAccess: "true"}); err != nil {
				return fmt.Errorf("removing access from cluster %s: %w", cluster, err)
			}
		}
		return nil
	}
	if err := remove(); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(accessSettles):
	}
	return remove()
}
