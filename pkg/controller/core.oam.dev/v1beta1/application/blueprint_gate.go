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
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/klog/v2"

	pkgmulticluster "github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// blueprintCondition is False while a placement waits for what the Platform sets up there first (KEP-2.36, Before
// workloads).
const blueprintCondition = "Blueprint"

const reasonWaitingForBlueprint condition.ConditionReason = "WaitingForBlueprint"

// blueprintGates are the placements of this reconcile that wait. Placements run from parallel workflow steps, so they are
// kept under a lock.
type blueprintGates struct {
	mu      sync.Mutex
	checked bool
	waiting map[string]string
}

// blueprintWaiting returns why a placement may not be dispatched yet: the project's blueprint has not been ready there
// once. One it may be, it makes the namespace first where there is none yet.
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
	key := cluster + "/" + namespace
	wait := func(msg string) string {
		h.blueprintGates.mu.Lock()
		defer h.blueprintGates.mu.Unlock()
		h.blueprintGates.checked = true
		if msg != "" {
			if h.blueprintGates.waiting == nil {
				h.blueprintGates.waiting = map[string]string{}
			}
			h.blueprintGates.waiting[key] = msg
		}
		return msg
	}
	own := key == multicluster.ClusterLocalName+"/"+tenancy.ProjectNamespace(m.Project)
	// Anywhere else it may not deploy to, and the check of that says so.
	if (own || slices.Contains(m.Project.Status.Destinations, key)) && !slices.Contains(m.Project.Status.SetUp, key) {
		def, err := tenancy.DefaultBlueprint(multicluster.ContextWithClusterName(ctx, multicluster.ClusterLocalName), h.Client)
		if err != nil {
			return wait(fmt.Sprintf("waiting to know what is set up on %s first: %v", key, err))
		}
		if f := tenancy.Follow(m.Chain, def); f != nil {
			msg := fmt.Sprintf("waiting for blueprint %s to be set up on %s first", f.Ref.Name, key)
			if on := planesWaiting(m.Chain, key); on != "" {
				msg += ": " + on
			}
			return wait(msg)
		}
	}
	wait("")
	if err := h.makeDestination(ctx, m, cluster, namespace); err != nil {
		klog.ErrorS(err, "making the namespace a project first deploys to", "app", klog.KObj(h.app), "cluster", cluster, "namespace", namespace)
		return fmt.Sprintf("%s is not ready to deploy to: %v", key, err)
	}
	return ""
}

// planesWaiting are the planes the project's Tenant reports as not healthy at place.
func planesWaiting(chain []*v1alpha1.Tenant, place string) string {
	if len(chain) == 0 || chain[len(chain)-1].Status.Blueprint == nil {
		return ""
	}
	var out []string
	for _, p := range chain[len(chain)-1].Status.Blueprint.Planes {
		// What the plane keeps from them is not named to them.
		if !p.Hidden && !slices.Contains(out, p.Name) && slices.ContainsFunc(p.Unhealthy, func(u v1alpha1.UnhealthyPlace) bool { return u.Place == place }) {
			out = append(out, p.Name)
		}
	}
	return strings.Join(out, ", ")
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

// reportBlueprintGates sets blueprintCondition once the workflow's steps have returned, or puts it back to True on a run
// that checked a placement and found none waiting.
func (h *AppHandler) reportBlueprintGates(status *common.AppStatus) {
	g := &h.blueprintGates
	g.mu.Lock()
	defer g.mu.Unlock()
	cond := condition.Condition{Type: blueprintCondition, LastTransitionTime: metav1.NewTime(time.Now())}
	switch {
	case len(g.waiting) > 0:
		cond.Status, cond.Reason, cond.Message = corev1.ConditionFalse, reasonWaitingForBlueprint, joinSorted(g.waiting)
	case g.checked && status.GetCondition(blueprintCondition).Status == corev1.ConditionFalse:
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
