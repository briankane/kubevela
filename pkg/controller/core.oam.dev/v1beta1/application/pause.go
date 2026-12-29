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

package application

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"cuelang.org/go/cue"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// pauses are the Operations that have an Application leave their target as it is. What they pause is read from them each
// time, so nothing on the Application outlives a run. A rollout applies what they pause all the same.
type pauses []*v2alpha1.Operation

// findPauses reads which Operations pause something of the Application now. Whether a step has started is read past the
// cache, since the step doesn't wait for the cache to hear of it.
func (h *AppHandler) findPauses(ctx context.Context) (pauses, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		return nil, nil
	}
	ctx = multicluster.ContextWithClusterName(ctx, multicluster.ClusterLocalName)
	list := &v2alpha1.OperationList{}
	if err := h.Client.List(ctx, list, client.InNamespace(h.app.Namespace)); err != nil {
		return nil, fmt.Errorf("find the Operations that run on the Application: %w", err)
	}
	var out pauses
	for i := range list.Items {
		op := &list.Items[i]
		if !operation.MayPause(op, h.app) {
			continue
		}
		if h.apiReader != nil {
			live := &v2alpha1.Operation{}
			if err := h.apiReader.Get(ctx, client.ObjectKeyFromObject(op), live); client.IgnoreNotFound(err) != nil {
				return nil, fmt.Errorf("read Operation %s, which runs on the Application: %w", op.Name, err)
			} else if err != nil {
				continue
			}
			op = live
		}
		if len(operation.PausedIn(op)) > 0 {
			out = append(out, op)
		}
	}
	slices.SortFunc(out, func(a, b *v2alpha1.Operation) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// by is the Operation that pauses component in cluster, or nil.
func (p pauses) by(component, cluster string) *v2alpha1.Operation {
	for _, op := range p {
		if operation.Pauses(op, component, normaliseCluster(cluster)) {
			return op
		}
	}
	return nil
}

// has reports whether an Operation pauses what mr is part of.
func (p pauses) has(mr v1beta1.ManagedResource) bool { return p.by(mr.Component, mr.Cluster) != nil }

// withholding is apply, but for what is paused, which it leaves waiting.
func (p pauses) withholding(apply oamprovidertypes.ComponentApply) oamprovidertypes.ComponentApply {
	if len(p) == 0 {
		return apply
	}
	return func(ctx context.Context, comp common.ApplicationComponent, patcher *cue.Value, cluster, namespace string) (*unstructured.Unstructured, []*unstructured.Unstructured, bool, string, error) {
		if op := p.by(comp.Name, cluster); op != nil {
			return nil, nil, false, "left as it is until Operation " + op.Name + " is over", nil
		}
		return apply(ctx, comp, patcher, cluster, namespace)
	}
}

// report has status say what is paused, and for which Operations.
func (p pauses) report(status *common.AppStatus) {
	if len(p) == 0 {
		status.Conditions = slices.DeleteFunc(status.Conditions, func(c condition.Condition) bool { return c.Type == operation.ConditionTargetPaused })
		return
	}
	var says []string
	for _, op := range p {
		what := "the Application"
		if op.Spec.Target.Kind == v2alpha1.OperationTargetComponent {
			what = "component " + op.Spec.Target.Name
		}
		where := " in " + strings.Join(operation.PausedIn(op), ", ")
		if op.Status.Template.Spec.Attach.RunOnce {
			where = ""
		}
		says = append(says, fmt.Sprintf("%s%s is left as it is until Operation %s is over", what, where, op.Name))
	}
	status.SetConditions(condition.Condition{Type: operation.ConditionTargetPaused, Status: corev1.ConditionTrue, LastTransitionTime: metav1.Now(),
		Reason: "OperationRunning", Message: strings.Join(says, "; ")})
}
