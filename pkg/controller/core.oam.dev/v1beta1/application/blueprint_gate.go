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
	"strings"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	pkgmulticluster "github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// blueprintsCondition is False while a placement waits for its blueprint stamp (KEP-2.36, Before workloads) or
// dispatches beside a stamp that has degraded since it was first healthy.
const blueprintsCondition = "Blueprints"

const (
	reasonWaitingForBlueprint condition.ConditionReason = "WaitingForBlueprint"
	reasonBlueprintDegraded   condition.ConditionReason = "BlueprintDegraded"
)

// blueprintGates are the placements of this reconcile that wait for, or run beside a degraded, stamp. Placements
// run from parallel workflow steps, so they are kept under a lock.
type blueprintGates struct {
	mu       sync.Mutex
	checked  bool
	waiting  map[string]string
	degraded map[string]string
}

func (g *blueprintGates) note(m *map[string]string, key, msg string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if *m == nil {
		*m = map[string]string{}
	}
	(*m)[key] = msg
}

// blueprintWaiting returns why a placement may not be dispatched yet: a stamp for it that has never been healthy.
// One it may be, it makes the namespace first where there is none yet.
// The project's own namespace on the hub waits on its project stamps, an env on its destination stamps.
func (h *AppHandler) blueprintWaiting(ctx context.Context, cluster, namespace string) string {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) {
		return ""
	}
	m, err := tenancy.LookupOnHub(ctx, h.Client, h.app.Namespace)
	if err != nil || !m.IsProject() {
		return ""
	}
	if cluster == "" {
		cluster = multicluster.ClusterLocalName
	}
	if namespace == "" {
		namespace = h.app.Namespace
	}
	selector := client.MatchingLabels{tenancy.LabelProject: tenancy.ProjectNamespace(m.Project), tenancy.LabelScope: "destination", tenancy.LabelDestination: cluster + "." + namespace}
	if cluster == multicluster.ClusterLocalName && namespace == tenancy.ProjectNamespace(m.Project) {
		selector = client.MatchingLabels{tenancy.LabelProject: tenancy.ProjectNamespace(m.Project), tenancy.LabelScope: "project"}
	}
	var stamps v1beta1.ApplicationList
	if err := h.Client.List(multicluster.ContextWithClusterName(ctx, multicluster.ClusterLocalName), &stamps, selector); err != nil {
		klog.ErrorS(err, "listing blueprint stamps; dispatching without waiting", "app", klog.KObj(h.app))
		return ""
	}
	g := &h.blueprintGates
	g.mu.Lock()
	g.checked = true
	g.mu.Unlock()
	key := cluster + "/" + namespace
	var waiting, degraded []string
	for i := range stamps.Items {
		s := &stamps.Items[i]
		name := s.Labels[tenancy.LabelBlueprint]
		switch {
		case s.Annotations[tenancy.AnnotationFirstHealthy] == "":
			waiting = append(waiting, name)
		case !tenancy.StampHealthy(s):
			degraded = append(degraded, name)
		}
	}
	if len(degraded) > 0 {
		h.blueprintGates.note(&h.blueprintGates.degraded, key, fmt.Sprintf("%s: blueprint %s has degraded; its stamp is reconciling it", key, strings.Join(degraded, ", ")))
	}
	if len(waiting) == 0 {
		if err := h.makeDestination(ctx, m, cluster, namespace); err != nil {
			klog.ErrorS(err, "making the namespace a project first deploys to", "app", klog.KObj(h.app), "cluster", cluster, "namespace", namespace)
			return fmt.Sprintf("%s is not ready to deploy to: %v", key, err)
		}
		return ""
	}
	msg := fmt.Sprintf("waiting for blueprint %s to set up %s first", strings.Join(waiting, ", "), key)
	h.blueprintGates.note(&h.blueprintGates.waiting, key, msg)
	return msg
}

// makeDestination makes, once a reconcile, the namespace a project deploys to where there is none yet.
func (h *AppHandler) makeDestination(ctx context.Context, m tenancy.Membership, cluster, namespace string) error {
	key := cluster + "/" + namespace
	if _, done := h.madeDestinations.Load(key); done {
		return nil
	}
	if err := tenancy.MakeDestination(ctx, h.Client, m, cluster, namespace); err != nil {
		return err
	}
	h.madeDestinations.Store(key, true)
	return nil
}

// makeDestinations does so for everything a dispatch writes, since a workflow step may write to an environment before
// any component does.
func (h *AppHandler) makeDestinations(ctx context.Context, manifests []*unstructured.Unstructured) error {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) {
		return nil
	}
	var m *tenancy.Membership
	for _, mf := range manifests {
		if mf == nil || mf.GetNamespace() == "" || mf.GetNamespace() == h.app.Namespace && pkgmulticluster.IsLocal(oam.GetCluster(mf)) {
			continue
		}
		if m == nil {
			found, err := tenancy.LookupOnHub(ctx, h.Client, h.app.Namespace)
			if err != nil {
				return err
			}
			m = &found
		}
		if !m.IsProject() {
			return nil
		}
		cluster := oam.GetCluster(mf)
		if cluster == "" {
			cluster = multicluster.ClusterLocalName
		}
		if err := h.makeDestination(ctx, *m, cluster, mf.GetNamespace()); err != nil {
			return err
		}
	}
	return nil
}

// reportBlueprintGates sets blueprintsCondition once the workflow's steps have returned: waiting first, then
// degraded, or back to True on a run that checked a placement and found neither.
func (h *AppHandler) reportBlueprintGates(status *common.AppStatus) {
	g := &h.blueprintGates
	g.mu.Lock()
	defer g.mu.Unlock()
	cond := condition.Condition{Type: blueprintsCondition, LastTransitionTime: metav1.NewTime(time.Now())}
	switch {
	case len(g.waiting) > 0:
		cond.Status, cond.Reason, cond.Message = corev1.ConditionFalse, reasonWaitingForBlueprint, joinSorted(g.waiting)
	case len(g.degraded) > 0:
		cond.Status, cond.Reason, cond.Message = corev1.ConditionFalse, reasonBlueprintDegraded, joinSorted(g.degraded)
	case g.checked && status.GetCondition(blueprintsCondition).Status == corev1.ConditionFalse:
		cond.Status, cond.Reason = corev1.ConditionTrue, "Ready"
	default:
		return
	}
	status.SetConditions(cond)
}

func joinSorted(m map[string]string) string {
	var out []string
	for _, k := range sortedClusters(m) {
		out = append(out, m[k])
	}
	return strings.Join(out, "; ")
}
