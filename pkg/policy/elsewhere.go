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

package policy

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"k8s.io/apimachinery/pkg/api/meta"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam/minclusters"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	"github.com/oam-dev/kubevela/pkg/utils"
)

const (
	// Never has a component wait for its cluster however long that doesn't answer.
	Never = "never"
	// elsewhereAfter is how long it waits unless its topology says, as Kubernetes does with the Pods of a node.
	elsewhereAfter = 5 * time.Minute
	// leastElsewhere is the shortest it can be told to.
	leastElsewhere = time.Minute
)

// checkElsewhere refuses a time to start elsewhere after that can't be kept to.
func checkElsewhere(spec *v1alpha1.TopologyPolicySpec) error {
	check := func(whose, after string, counts bool) error {
		if after == "" {
			return nil
		}
		if !counts {
			return fmt.Errorf("startElsewhereAfter%s goes with maxClusters: without that, a component is on every cluster already", whose)
		}
		if after == Never {
			return nil
		}
		if d, err := time.ParseDuration(after); err != nil || d < leastElsewhere {
			return fmt.Errorf("startElsewhereAfter%s has to be %s or longer, such as 10m, or %s", whose, "1m", Never)
		}
		return nil
	}
	if err := check("", spec.StartElsewhereAfter, spec.MaxClusters != nil ||
		slices.ContainsFunc(spec.Components, func(c v1alpha1.ComponentClusters) bool { return c.MaxClusters != nil })); err != nil {
		return err
	}
	for _, c := range spec.Components {
		if err := check(" of component "+c.Name, c.StartElsewhereAfter, maxClusters(spec, c.Name) > 0); err != nil {
			return err
		}
	}
	return nil
}

// waits is how long component stays on a cluster that doesn't answer, and whether it ever starts elsewhere.
func waits(spec *v1alpha1.TopologyPolicySpec, component string) (time.Duration, bool) {
	after := cmp.Or(entryOf(spec, component).StartElsewhereAfter, spec.StartElsewhereAfter)
	if maxClusters(spec, component) == 0 || after == Never {
		return 0, false
	}
	if d, err := time.ParseDuration(after); err == nil && d >= leastElsewhere {
		return d, true
	}
	return elsewhereAfter, true
}

// givenUpAt is when a component that is where was says may start elsewhere for want of an answer from cluster. It may not where
// it could have data there.
func givenUpAt(spec *v1alpha1.TopologyPolicySpec, was *common.ComponentPlacement, cluster string, members planeneeds.Clusters) (time.Time, bool) {
	after, ever := waits(spec, was.Component)
	sc := members[cluster]
	if !ever || sc == nil || sc.Status.UnansweredSince == nil || !slices.Contains(was.WithoutData, cluster) {
		return time.Time{}, false
	}
	return sc.Status.UnansweredSince.Add(after), true
}

// takes is whether a component can start on cluster in place of one that doesn't answer: it has to be known to be up.
func takes(cluster string, members planeneeds.Clusters) bool {
	return cluster == multicluster.ClusterLocalName || members[cluster] != nil && minclusters.Ready(members[cluster])
}

// StartsElsewhere is when app is to be placed again since cluster doesn't answer: once a component of its has waited for as long
// as it does, and there is another cluster to take it.
func StartsElsewhere(app *v1beta1.Application, cluster string, members planeneeds.Clusters) (at time.Time, is bool) {
	for _, t := range app.Spec.Policies {
		spec := &v1alpha1.TopologyPolicySpec{}
		if t.Type != v1alpha1.TopologyPolicyType || t.Properties == nil || utils.StrictUnmarshal(t.Properties.Raw, spec) != nil {
			continue
		}
		for i := range app.Status.Placements {
			was := &app.Status.Placements[i]
			if was.Topology != t.Name || !slices.Contains(was.Clusters, cluster) {
				continue
			}
			due, may := givenUpAt(spec, was, cluster, members)
			if !may {
				continue
			}
			var up time.Time
			found := false
			for _, c := range was.Suitable {
				if slices.Contains(was.Clusters, c) || !takes(c, members) {
					continue
				}
				var since time.Time
				if sc := members[c]; sc != nil {
					if on := meta.FindStatusCondition(sc.Status.Conditions, v1beta1.SpokeClusterConditionConnected); on != nil {
						since = on.LastTransitionTime.Time
					}
				}
				if !found || since.Before(up) {
					up, found = since, true
				}
			}
			if !found {
				continue
			}
			if up.After(due) {
				due = up
			}
			if !is || due.Before(at) {
				at, is = due, true
			}
		}
	}
	return at, is
}

// MayStartElsewhere is whether component, by the topology policy t, ever starts elsewhere.
func MayStartElsewhere(t v1beta1.AppPolicy, component string) bool {
	spec := &v1alpha1.TopologyPolicySpec{}
	if t.Type != v1alpha1.TopologyPolicyType || t.Properties == nil || utils.StrictUnmarshal(t.Properties.Raw, spec) != nil {
		return false
	}
	_, ever := waits(spec, component)
	return ever
}
