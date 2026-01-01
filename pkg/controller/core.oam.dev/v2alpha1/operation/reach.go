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
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// asking is what op's steps may use, as the clients and vela/access both ask, so that they agree. Whoever invoked op needs
// the role for it, whether or not op runs there, and an Operation that nobody invoked is held to the change it is for. An
// answer holds for as long as the asking does, which is one reconcile. --access-mode=audit only logs a refusal, as it only
// warns of one when an Operation is created.
type asking struct {
	*Reconciler
	op      *v2alpha1.Operation
	mu      sync.Mutex
	answers map[oamprovidertypes.AccessTo]string
}

func (r *Reconciler) asks(op *v2alpha1.Operation) *asking {
	return &asking{Reconciler: r, op: op, answers: map[oamprovidertypes.AccessTo]string{}}
}

// aboutCluster is why op's steps may not reach a joined cluster, whatever admission let through, or "".
func (a *asking) aboutCluster(ctx context.Context, cluster string) (string, error) {
	return a.about(ctx, oamprovidertypes.AccessTo{Kind: oamprovidertypes.AccessToCluster, Name: cluster})
}

// about is why op's steps may not use what, or "". ctx is KubeVela's own.
func (a *asking) about(ctx context.Context, what oamprovidertypes.AccessTo) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if refusal, known := a.answers[what]; known {
		return refusal, nil
	}
	refusal, err := a.mayNotUse(ctx, a.op, what)
	if err != nil {
		return "", err
	}
	if refusal != "" && access.AccessMode == access.ModeAudit {
		klog.InfoS("--access-mode=enforce would refuse an Operation's step", "operation", klog.KObj(a.op), "kind", what.Kind, "namespace", what.Namespace, "name", what.Name, "reason", refusal)
		refusal = ""
	}
	a.answers[what] = refusal
	return refusal, nil
}

// mayNotUse is why a step of op may not use what, or "".
func (r *Reconciler) mayNotUse(ctx context.Context, op *v2alpha1.Operation, what oamprovidertypes.AccessTo) (string, error) {
	first, err := r.dispatchedFirst(ctx, op)
	if err != nil {
		return "", err
	}
	if opoperation.OfAChange(first) {
		return r.outsideChange(ctx, op, first, what)
	}
	who, ns := op.CurrentInvoker(), op.Namespace
	if who == nil {
		return "the Operation names no invoker", nil
	}
	var verb, resource, refusal string
	name := what.Name
	switch what.Kind {
	case oamprovidertypes.AccessToCluster:
		verb, resource, refusal = access.VerbOperate, opoperation.ClusterResource, opoperation.NotOnCluster(who.User, name, ns)
	case oamprovidertypes.AccessToApplication:
		verb, resource, refusal = access.VerbOperate, "applications", fmt.Sprintf("%s may not operate on Application %s in %s", who.User, name, ns)
	case oamprovidertypes.AccessToOperationTemplate:
		verb, resource, refusal = access.VerbInvoke, "operationtemplates", fmt.Sprintf("%s may not run OperationTemplate %s/%s for %s", who.User, what.Namespace, name, ns)
		name = access.QualifiedName(what.Namespace, name)
	default:
		return "", fmt.Errorf("nobody can be asked about a %s", what.Kind)
	}
	ask, err := opoperation.AskerFor(ctx, r.Client, r.Decider, ns, access.Subject{User: who.User, Groups: who.Groups})
	if err != nil {
		return "", err
	}
	if ok, err := ask(verb, resource, name); err != nil || ok {
		return "", err
	}
	return refusal, nil
}

// outsideChange is why a step of op, which a change came to through first, may not use what, or "".
func (r *Reconciler) outsideChange(ctx context.Context, op, first *v2alpha1.Operation, what oamprovidertypes.AccessTo) (string, error) {
	switch what.Kind {
	case oamprovidertypes.AccessToCluster:
		// KubeVela chose where first runs. Where a child runs is up to the template.
		if slices.Contains(first.Spec.Clusters, what.Name) {
			return "", nil
		}
		in, err := opoperation.ClustersOfChange(ctx, r.Client, first)
		if err != nil || slices.Contains(in, what.Name) {
			return "", err
		}
		return fmt.Sprintf("nobody started it, so it may not reach cluster %s, which what it changes is not in", what.Name), nil
	case oamprovidertypes.AccessToApplication:
		if first.Spec.Target != nil && first.Spec.Target.ApplicationName() == what.Name {
			return "", nil
		}
		return fmt.Sprintf("nobody started it, so it may not operate on Application %s, which it does not change", what.Name), nil
	case oamprovidertypes.AccessToOperationTemplate:
		if slices.ContainsFunc(op.Status.ChildTemplates, func(t v2alpha1.OperationTemplateSnapshot) bool {
			return t.Namespace == what.Namespace && t.Name == what.Name
		}) {
			return "", nil
		}
		return fmt.Sprintf("nobody started it, so it may not run OperationTemplate %s/%s, which its own does not dispatch", what.Namespace, what.Name), nil
	}
	return "", fmt.Errorf("nobody can be asked about a %s", what.Kind)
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
