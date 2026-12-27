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
)

// Record is what cluster-gateway knows a cluster by, whose labels topologies select on. It is nil for one it does not know.
func Record(ctx context.Context, cli client.Reader, cluster string) (*corev1.Secret, error) {
	s := &corev1.Secret{}
	if err := cli.Get(ctx, client.ObjectKey{Namespace: multicluster.ClusterGatewaySecretNamespace, Name: cluster}, s); err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	return s, nil
}

// Selects says whether a topology of app picks a cluster with these labels.
func Selects(app *v1beta1.Application, of map[string]string) bool {
	for _, p := range app.Spec.Policies {
		if p.Type != v1alpha1.TopologyPolicyType || p.Properties == nil {
			continue
		}
		var place v1alpha1.Placement
		if json.Unmarshal(p.Properties.Raw, &place) == nil && place.ClusterLabelSelector != nil && labels.SelectorFromSet(place.ClusterLabelSelector).Matches(labels.Set(of)) {
			return true
		}
	}
	return false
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
