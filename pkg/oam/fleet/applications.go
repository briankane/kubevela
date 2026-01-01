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

package fleet

import (
	"cmp"
	"context"
	"slices"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
)

// LabelMadeByPlane has the plane's name in the blueprint, on an Application that a plane is still to take over from.
const LabelMadeByPlane = "cluster.oam.dev/plane"

// ClusterApplicationHealth is how what an Application has on one cluster is.
type ClusterApplicationHealth string

// The healths of an Application on a cluster. Unknown is one with objects there and no component that says how it is.
const (
	ClusterApplicationHealthy     ClusterApplicationHealth = "Healthy"
	ClusterApplicationUnhealthy   ClusterApplicationHealth = "Unhealthy"
	ClusterApplicationProgressing ClusterApplicationHealth = "Progressing"
	ClusterApplicationUnknown     ClusterApplicationHealth = "Unknown"
)

// ClusterApplication is an Application, by what it has on a cluster.
type ClusterApplication struct {
	Namespace  string                        `json:"namespace"`
	Name       string                        `json:"name"`
	Health     ClusterApplicationHealth      `json:"health"`
	Components []ClusterApplicationComponent `json:"components"`
	// AlsoOn are the other clusters it is on.
	AlsoOn []string `json:"alsoOn"`
	// DeployedAt is when its last workflow started.
	DeployedAt *metav1.Time `json:"deployedAt,omitempty"`
}

// ClusterApplicationComponent is a component on the cluster. Message is what one that is not healthy says.
type ClusterApplicationComponent struct {
	Name    string `json:"name"`
	Message string `json:"message,omitempty"`
}

// ApplicationsOn is the Applications with anything on cluster, without those that planes are set up by.
func ApplicationsOn(ctx context.Context, cli client.Reader, cluster string) ([]ClusterApplication, error) {
	var all v1beta1.ApplicationList
	if err := cli.List(ctx, &all); err != nil {
		return nil, err
	}
	out := []ClusterApplication{}
	for i := range all.Items {
		if all.Items[i].Labels[LabelMadeByPlane] != "" {
			continue
		}
		if on := OnCluster(&all.Items[i], cluster); on != nil {
			out = append(out, *on)
		}
	}
	slices.SortFunc(out, func(a, b ClusterApplication) int {
		return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.Namespace, b.Namespace))
	})
	return out, nil
}

// OnCluster is what app has on cluster, or nil where that is nothing. Its health is that of its components there alone.
func OnCluster(app *v1beta1.Application, cluster string) *ClusterApplication {
	out := &ClusterApplication{Namespace: app.Namespace, Name: app.Name, Health: ClusterApplicationUnknown, Components: []ClusterApplicationComponent{}, AlsoOn: []string{}}
	here, healthy := false, true
	at := func(name string) bool {
		name = cmp.Or(name, multicluster.ClusterLocalName)
		if name == cluster {
			here = true
			return true
		}
		if !slices.Contains(out.AlsoOn, name) {
			out.AlsoOn = append(out.AlsoOn, name)
		}
		return false
	}
	for _, r := range app.Status.AppliedResources {
		at(r.Cluster)
	}
	for _, c := range app.Status.Services {
		if !at(c.Cluster) {
			continue
		}
		shown := ClusterApplicationComponent{Name: c.Name}
		if !c.Healthy {
			healthy = false
			shown.Message = cmp.Or(c.Message, traitMessage(c.Traits))
		}
		out.Components = append(out.Components, shown)
	}
	if !here {
		return nil
	}
	slices.Sort(out.AlsoOn)
	switch {
	case len(out.Components) > 0 && healthy:
		out.Health = ClusterApplicationHealthy
	case beingDeployed(app.Status.Phase):
		out.Health = ClusterApplicationProgressing
	case !healthy:
		out.Health = ClusterApplicationUnhealthy
	}
	out.DeployedAt = app.CreationTimestamp.DeepCopy()
	if w := app.Status.Workflow; w != nil && !w.StartTime.IsZero() {
		out.DeployedAt = w.StartTime.DeepCopy()
	}
	return out
}

// traitMessage is what the first trait that is not healthy says.
func traitMessage(traits []common.ApplicationTraitStatus) string {
	for _, t := range traits {
		if !t.Healthy {
			return strings.TrimSuffix(t.Type+": "+t.Message, ": ")
		}
	}
	return ""
}

func beingDeployed(phase common.ApplicationPhase) bool {
	switch phase { //nolint:exhaustive // the rest have stopped, or wait for somebody
	case "", common.ApplicationStarting, common.ApplicationRendering, common.ApplicationPolicyGenerating, common.ApplicationRunningWorkflow:
		return true
	}
	return false
}
