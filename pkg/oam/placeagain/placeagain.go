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

// Package placeagain has Applications look again at which clusters they go to, which they do only as their workflow runs.
package placeagain

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/policy"
)

// Record is what cluster-gateway knows a cluster by, whose labels topologies select on. It is nil for one it does not know.
func Record(ctx context.Context, cli client.Reader, cluster string) (*corev1.Secret, error) {
	s := &corev1.Secret{}
	if err := cli.Get(ctx, client.ObjectKey{Namespace: multicluster.ClusterGatewaySecretNamespace, Name: cluster}, s); err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	return s, nil
}

// Selects says whether a topology of app picks the cluster that record is of, by its labels, or as one of an environment or
// target of its project.
func Selects(ctx context.Context, cli client.Client, app *v1beta1.Application, record *corev1.Secret) bool {
	return slices.ContainsFunc(app.Spec.Policies, func(p v1beta1.AppPolicy) bool {
		spec := finds(p)
		switch {
		case spec == nil:
			return false
		case !ByProject(spec):
			return labels.SelectorFromSet(policy.GetClusterLabelSelectorInTopology(spec)).Matches(labels.Set(record.Labels))
		}
		at, err := policy.ComesTo(ctx, cli, app.Namespace, p)
		return err == nil && slices.ContainsFunc(at, func(place string) bool { return ClusterOf(place) == record.Name })
	})
}

// AsksProject says whether a topology of app goes by its project's environments or targets, which follow a cluster's labels a
// little later than the cluster has them.
func AsksProject(app *v1beta1.Application) bool {
	return slices.ContainsFunc(app.Spec.Policies, func(p v1beta1.AppPolicy) bool {
		spec := finds(p)
		return spec != nil && ByProject(spec)
	})
}

// ByProject says whether spec goes by a project's environments or targets.
func ByProject(spec *v1alpha1.TopologyPolicySpec) bool {
	return spec.Environment != "" || spec.Targets != nil
}

// finds is p's topology if it finds its clusters by itself, and nil otherwise.
func finds(p v1beta1.AppPolicy) *v1alpha1.TopologyPolicySpec {
	spec := &v1alpha1.TopologyPolicySpec{}
	if p.Type != v1alpha1.TopologyPolicyType || p.Properties == nil || json.Unmarshal(p.Properties.Raw, spec) != nil || !policy.Finds(spec) {
		return nil
	}
	return spec
}

// ClusterOf is the cluster of one of a TopologyPlaces' places.
func ClusterOf(place string) string {
	cluster, _, _ := strings.Cut(place, "/")
	return cluster
}

// Changed says whether a topology of app comes to other places now than when a step last deployed by it. A cluster that it
// comes to since counts if joins says so, and one that it no longer comes to if leaves does. One that comes to nothing now is
// passed over: there is nowhere for its components to go.
func Changed(ctx context.Context, cli client.Client, app *v1beta1.Application, joins, leaves func(cluster string, byProject bool) bool) bool {
	return slices.ContainsFunc(app.Status.Topologies, func(was common.TopologyPlaces) bool {
		i := slices.IndexFunc(app.Spec.Policies, func(p v1beta1.AppPolicy) bool { return p.Name == was.Name })
		if i < 0 {
			return false
		}
		spec := finds(app.Spec.Policies[i])
		if spec == nil {
			return false
		}
		now, err := policy.ComesTo(ctx, cli, app.Namespace, app.Spec.Policies[i])
		if err != nil || len(now) == 0 {
			return false
		}
		other := func(a, b []string, counts func(string, bool) bool) bool {
			return slices.ContainsFunc(a, func(place string) bool {
				return !slices.Contains(b, place) && counts(ClusterOf(place), ByProject(spec))
			})
		}
		return other(now, was.Places, joins) || other(was.Places, now, leaves)
	})
}

// StartedSince says whether run started after at.
func StartedSince(run *common.WorkflowStatus, at time.Time) bool { return run.StartTime.After(at) }

// Run has the Applications which picks run their workflow, unless they have since at.
func Run(ctx context.Context, cli client.Client, at time.Time, which func(*v1beta1.Application) bool) error {
	var apps v1beta1.ApplicationList
	if err := cli.List(ctx, &apps); err != nil {
		return err
	}
	for i := range apps.Items {
		app := &apps.Items[i]
		if app.DeletionTimestamp != nil || !which(app) {
			continue
		}
		was := app.DeepCopy()
		if !runAgain(app, at) {
			continue
		}
		if err := cli.Status().Patch(ctx, app, client.MergeFromWithOptions(was, client.MergeFromWithOptimisticLock{})); client.IgnoreNotFound(err) != nil {
			return fmt.Errorf("having Application %s/%s place again: %w", app.Namespace, app.Name, err)
		}
	}
	return nil
}

// runAgain has app's workflow run again, unless it has started since at, and says whether that changed app. A run that
// is not over is followed by another. This is all in its status, since a publishVersion would pin it.
func runAgain(app *v1beta1.Application, at time.Time) bool {
	run := app.Status.Workflow
	switch {
	case run == nil || StartedSince(run, at):
		return false
	case run.Finished:
		app.Status.Workflow = nil
		return true
	case app.Status.WorkflowRestartScheduledAt == nil:
		app.Status.WorkflowRestartScheduledAt = ptr.To(metav1.Now())
		return true
	}
	return false
}
