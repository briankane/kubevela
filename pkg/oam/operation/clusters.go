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
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/cue/definition"
	"github.com/oam-dev/kubevela/pkg/multicluster"
)

// Placement is where a target is in one cluster.
type Placement struct {
	Cluster string
	// Recorded is the cluster as the Application's trackers write it, which may leave the hub blank.
	Recorded string
	// Namespaces the target Component is in there. Empty for an Application.
	Namespaces []string
}

// Namespace is the one namespace the target Component is in.
func (p Placement) Namespace() (string, error) {
	switch len(p.Namespaces) {
	case 0:
		return "", nil
	case 1:
		return p.Namespaces[0], nil
	}
	return "", fmt.Errorf("it is in more than one namespace of cluster %s (%s), and an Operation runs against one", p.Cluster, strings.Join(p.Namespaces, ", "))
}

// Placements are the clusters target is dispatched to, by name. They are read from what app's trackers record, since
// status.services is empty while app is being updated.
func Placements(ctx context.Context, cli client.Client, app *v1beta1.Application, target *v2alpha1.OperationTarget) ([]Placement, error) {
	trackers, err := appkeeper.NewAppResourceTracker(app).LoadTrackers(ctx, cli)
	if err != nil {
		return nil, fmt.Errorf("find where application %s is dispatched: %w", app.Name, err)
	}
	component := ""
	if target.Kind == v2alpha1.OperationTargetComponent {
		component = target.Name
	}
	found := map[string]*Placement{}
	at := func(recorded, namespace string) {
		cluster := clusterName(recorded)
		p := found[cluster]
		if p == nil {
			p = &Placement{Cluster: cluster}
			found[cluster] = p
		}
		p.Recorded = recorded
		if component != "" && namespace != "" && !slices.Contains(p.Namespaces, namespace) {
			p.Namespaces = append(p.Namespaces, namespace)
		}
	}
	for _, rt := range append(slices.Clone(trackers.History), trackers.Root, trackers.Current) {
		if rt == nil {
			continue
		}
		for _, mr := range rt.Spec.ManagedResources {
			// A trait's resource may be kept on the hub, away from its component.
			if mr.Deleted || mr.Component == "" || (component != "" && mr.Component != component) ||
				(mr.Trait != "" && mr.Trait != definition.AuxiliaryWorkload) {
				continue
			}
			at(mr.Cluster, mr.Namespace)
		}
		// A composition has no resource of its own, only an entry whose path is the component's name.
		for _, e := range rt.Spec.Compositions {
			if e.Orphan || e.Retired != "" || (component != "" && e.Path != component) {
				continue
			}
			at(e.Cluster, e.Namespace)
		}
	}
	out := make([]Placement, 0, len(found))
	for _, p := range found {
		// The status knows the namespace a component is placed in from those its objects choose for themselves.
		var placed []string
		for _, s := range app.Status.Services {
			if component != "" && s.Name == component && clusterName(s.Cluster) == p.Cluster && s.Namespace != "" && !slices.Contains(placed, s.Namespace) {
				placed = append(placed, s.Namespace)
			}
		}
		switch {
		case len(placed) > 0:
			p.Namespaces = placed
		case slices.Contains(p.Namespaces, app.Namespace):
			p.Namespaces = []string{app.Namespace}
		}
		slices.Sort(p.Namespaces)
		out = append(out, *p)
	}
	slices.SortFunc(out, func(a, b Placement) int { return strings.Compare(a.Cluster, b.Cluster) })
	return out, nil
}

func clusterName(recorded string) string {
	if recorded == "" {
		return multicluster.ClusterLocalName
	}
	return recorded
}

// ClusterNames are the clusters of placements.
func ClusterNames(placements []Placement) []string {
	out := make([]string, len(placements))
	for i, p := range placements {
		out[i] = p.Cluster
	}
	return out
}

// SelectClusters splits clusters into those selector allows and those it does not. One the hub does not know is not
// allowed by a selector, and is an error (multicluster.ErrClusterNotExists) without one.
func SelectClusters(ctx context.Context, cli client.Client, selector *metav1.LabelSelector, clusters []string) (allowed, excluded []string, err error) {
	s := labels.Everything()
	if selector != nil {
		if s, err = metav1.LabelSelectorAsSelector(selector); err != nil {
			return nil, nil, fmt.Errorf("invalid operation template clusterSelector: %w", err)
		}
	}
	for _, c := range clusters {
		vc, err := multicluster.GetVirtualCluster(ctx, cli, c)
		if errors.Is(err, multicluster.ErrClusterNotExists) && selector != nil {
			excluded = append(excluded, c)
			continue
		}
		if err != nil {
			return nil, nil, fmt.Errorf("cluster %s: %w", c, err)
		}
		if s.Matches(labels.Set(vc.Labels)) {
			allowed = append(allowed, c)
		} else {
			excluded = append(excluded, c)
		}
	}
	return allowed, excluded, nil
}

// DefaultClusters are where op, of a template with spec, runs when it names no clusters: wherever its target is that the
// template's clusterSelector allows, the target where that is a cluster, or the hub when it has no target or the template runs once. app is the target's Application, or nil.
func DefaultClusters(ctx context.Context, cli client.Client, app *v1beta1.Application, target *v2alpha1.OperationTarget, spec *v2alpha1.OperationTemplateSpec) (allowed, excluded []string, err error) {
	clusters := []string{multicluster.ClusterLocalName}
	if target != nil && target.Kind == v2alpha1.OperationTargetCluster {
		clusters = []string{target.Name}
	} else if target != nil && !spec.Attach.Once() {
		placements, err := Placements(ctx, cli, app, target)
		if err != nil {
			return nil, nil, err
		}
		clusters = ClusterNames(placements)
	}
	if spec.Attach.ClusterSelector == nil {
		return clusters, nil, nil
	}
	return SelectClusters(ctx, cli, spec.Attach.ClusterSelector, clusters)
}

// StepNames says refs in words. Where op runs in more than one cluster, each says in which.
func StepNames(op *v2alpha1.Operation, refs []v2alpha1.OperationStepRef) string {
	var names []string
	in := map[string][]string{}
	for _, r := range refs {
		if _, ok := in[r.Step]; !ok {
			names = append(names, r.Step)
		}
		in[r.Step] = append(in[r.Step], r.Cluster)
	}
	if len(op.Spec.Clusters) > 1 {
		for i, n := range names {
			names[i] = fmt.Sprintf("%s (%s)", n, strings.Join(in[n], ", "))
		}
	}
	return strings.Join(names, ", ")
}

// WorkflowOver reports whether ws has ended, one way or another.
func WorkflowOver(ws *v2alpha1.OperationWorkflowStatus) bool {
	return ws.Phase == workflowv1alpha1.WorkflowStateSucceeded || ws.Phase == workflowv1alpha1.WorkflowStateFailed || ws.Phase == workflowv1alpha1.WorkflowStateTerminated
}
