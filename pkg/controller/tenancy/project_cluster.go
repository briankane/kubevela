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

package tenancy

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// reasonWaitingForCluster is the reason of a Project's Ready condition while it is removed and its own cluster is still there.
const reasonWaitingForCluster = "WaitingForCluster"

func isSpokeCluster(mr v1beta1.ManagedResource) bool {
	return mr.GroupVersionKind().GroupKind() == spokeClusterGVK.GroupKind()
}

// clustersFirst are what a tracker has with the SpokeClusters ahead of the rest, which may be what they run on.
func clustersFirst(all []v1beta1.ManagedResource) []v1beta1.ManagedResource {
	out := slices.Clone(all)
	slices.SortStableFunc(out, func(a, b v1beta1.ManagedResource) int {
		switch x, y := isSpokeCluster(a), isSpokeCluster(b); {
		case x == y:
			return 0
		case x:
			return -1
		}
		return 1
	})
	return out
}

// The annotations of a SpokeCluster that let it be deleted though something is in the way. Nobody may write them on a
// project's own, so what says to is not passed on.
const (
	annotationClusterDeleteData = "cluster.oam.dev/delete-data"
	overriddenBy                = ": the annotation "
)

// waitsForCluster reports whether a cluster made for p, which is being removed from t, is still there, and says so on p.
// One that is let go of is no longer p's. Whoever agreed on p or t to lose its data agreed for the cluster.
func (r *Reconciler) waitsForCluster(ctx context.Context, p *v1alpha1.Project, t *v1alpha1.Tenant) (bool, error) {
	spokes, err := tenancy.SpokeClusters(ctx, r.Client)
	if err != nil {
		return false, err
	}
	agreed := p.Annotations[tenancy.AnnotationDeleteData] == "true" || t != nil && t.DeletionTimestamp != nil && t.Annotations[tenancy.AnnotationDeleteData] == "true"
	var says []string
	for i := range spokes {
		sc := &spokes[i]
		if tenancy.ClusterProject(sc) != tenancy.ProjectNamespace(p) {
			continue
		}
		if agreed && endPolicy(p, t) == v1alpha1.DeletionPolicyDelete && sc.GetAnnotations()[annotationClusterDeleteData] != "true" {
			next := sc.DeepCopy()
			notes := next.GetAnnotations()
			if notes == nil {
				notes = map[string]string{}
			}
			notes[annotationClusterDeleteData] = "true"
			next.SetAnnotations(notes)
			if err := r.Client.Patch(ctx, next, client.MergeFrom(sc)); client.IgnoreNotFound(err) != nil {
				return true, fmt.Errorf("agreeing to lose the data on cluster %s: %w", sc.GetName(), err)
			}
		}
		says = append(says, sc.GetName()+holding(sc, agreed))
	}
	if len(says) == 0 {
		return false, nil
	}
	slices.Sort(says)
	return true, r.sayWaiting(ctx, p, reasonWaitingForCluster, "waiting for "+strings.Join(says, ", ")+" to be removed")
}

// holding is what a SpokeCluster being deleted says is in the way, as far as its project may be told: what is on it is the
// project's, and anything else may be somebody else's.
func holding(sc *unstructured.Unstructured, agreed bool) string {
	message, _, _ := unstructured.NestedString(sc.Object, "status", "health", "message")
	why, blocked := strings.CutPrefix(message, "deletion blocked: ")
	switch {
	case sc.GetDeletionTimestamp() == nil || !blocked:
		return ""
	case strings.Contains(message, annotationClusterDeleteData):
		if agreed {
			return ""
		}
		why, _, _ = strings.Cut(why, overriddenBy)
		return fmt.Sprintf(" (%s; a Tenant's admin agrees to that with the annotation %s: \"true\" on the Project)", why, tenancy.AnnotationDeleteData)
	case held(sc):
		return " (an Operation that runs before it is removed has not let it go)"
	case letGoSince(sc):
		return ""
	}
	return " (something else holds it: a hub admin can see what on the SpokeCluster)"
}

// removalHeld is the condition of sc that says whether an Operation holds its removal, nil where none ever did.
func removalHeld(sc *unstructured.Unstructured) map[string]interface{} {
	conditions, _, _ := unstructured.NestedSlice(sc.Object, "status", "conditions")
	for _, c := range conditions {
		if m, _ := c.(map[string]interface{}); m["type"] == string(tenancy.ConditionRemovalHeld) {
			return m
		}
	}
	return nil
}

func held(sc *unstructured.Unstructured) bool {
	return removalHeld(sc)["status"] == "True"
}

// letGoSince reports whether the Operation that held sc has let it go since sc last said what is in the way: nothing takes
// that message off until the removal has more to say.
func letGoSince(sc *unstructured.Unstructured) bool {
	c := removalHeld(sc)
	if c["status"] != "False" {
		return false
	}
	changed, _ := c["lastTransitionTime"].(string)
	said, _, _ := unstructured.NestedString(sc.Object, "status", "health", "lastPulledAt")
	letGo, err := time.Parse(time.RFC3339, changed)
	if err != nil {
		return false
	}
	at, err := time.Parse(time.RFC3339, said)
	return err == nil && !at.After(letGo)
}
