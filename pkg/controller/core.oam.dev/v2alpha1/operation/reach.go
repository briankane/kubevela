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

package operation

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"k8s.io/klog/v2"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/auth"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// clusterCheck is why op's steps may not reach a joined cluster, whatever admission let through. Whoever invoked op needs
// operate on it, whether or not op runs there, and an Operation that nobody invoked is held to the clusters of the change it
// is for. An answer holds for as long as the check does, which is one reconcile. --access-mode=audit only logs a refusal, as
// it only warns of one when an Operation is created.
func (r *Reconciler) clusterCheck(op *v2alpha1.Operation) auth.ClusterCheck {
	var mu sync.Mutex
	answers := map[string]string{}
	return func(ctx context.Context, cluster string) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		if refusal, known := answers[cluster]; known {
			return refusal, nil
		}
		refusal, err := r.mayNotReach(ctx, op, cluster)
		if err != nil {
			return "", err
		}
		if refusal != "" && access.AccessMode == access.ModeAudit {
			klog.InfoS("--access-mode=enforce would refuse an Operation's step a cluster", "operation", klog.KObj(op), "cluster", cluster, "reason", refusal)
			refusal = ""
		}
		answers[cluster] = refusal
		return refusal, nil
	}
}

// mayNotReach is why a step of op may not reach cluster, or "".
func (r *Reconciler) mayNotReach(ctx context.Context, op *v2alpha1.Operation, cluster string) (string, error) {
	first, err := r.dispatchedFirst(ctx, op)
	if err != nil {
		return "", err
	}
	if opoperation.OfAChange(first) {
		// KubeVela chose where this one runs. Where a child runs is up to the template.
		if slices.Contains(first.Spec.Clusters, cluster) {
			return "", nil
		}
		in, err := opoperation.ClustersOfChange(ctx, r.Client, first)
		if err != nil || slices.Contains(in, cluster) {
			return "", err
		}
		return fmt.Sprintf("nobody started it, so it may not reach cluster %s, which what it changes is not in", cluster), nil
	}
	who := op.Spec.Invoker
	if who == nil {
		return "the Operation names no invoker", nil
	}
	ask, err := opoperation.AskerFor(ctx, r.Client, r.Decider, op.Namespace, access.Subject{User: who.User, Groups: who.Groups})
	if err != nil {
		return "", err
	}
	if ok, err := ask(access.VerbOperate, opoperation.ClusterResource, cluster); err != nil || ok {
		return "", err
	}
	return opoperation.NotOnCluster(who.User, cluster, op.Namespace), nil
}

// dispatchedFirst is the Operation that somebody, or a change, started, and that op came of: op itself unless another
// dispatched it. A child's own spec does not say that a change started it all.
func (r *Reconciler) dispatchedFirst(ctx context.Context, op *v2alpha1.Operation) (*v2alpha1.Operation, error) {
	for opoperation.IsChild(op) {
		parent, err := r.parentOf(ctx, op)
		if err != nil {
			return nil, fmt.Errorf("read the Operation that dispatched it: %w", err)
		}
		if parent == nil {
			return nil, errors.New("the Operation that dispatched it is not there")
		}
		op = parent
	}
	return op, nil
}
