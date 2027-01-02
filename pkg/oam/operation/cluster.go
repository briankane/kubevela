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
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

// TargetCluster reads the SpokeCluster name in namespace. The error is ErrNoTarget where there is none.
func TargetCluster(ctx context.Context, cli client.Reader, namespace, name string) (*v1beta1.SpokeCluster, error) {
	sc := &v1beta1.SpokeCluster{}
	err := cli.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, sc)
	if apierrors.IsNotFound(err) {
		return nil, fmt.Errorf("no SpokeCluster %s in %s%w", name, namespace, ErrNoTarget)
	}
	if err != nil {
		return nil, fmt.Errorf("read SpokeCluster %s: %w", name, err)
	}
	return sc, nil
}

// MatchesCluster is whether the clusterSelector of attach, if it has one, selects sc.
func MatchesCluster(sc *v1beta1.SpokeCluster, attach *v2alpha1.OperationAttach) (bool, error) {
	if attach.ClusterSelector == nil {
		return true, nil
	}
	selector, err := metav1.LabelSelectorAsSelector(attach.ClusterSelector)
	if err != nil {
		return false, fmt.Errorf("invalid clusterSelector: %w", err)
	}
	return selector.Matches(labels.Set(sc.Labels)), nil
}

// SpokeClusterContextSchema types what SpokeClusterContext gives.
const SpokeClusterContextSchema = `close({
	name: string, namespace: string, labels: [string]: string
	kubernetesVersion: string, platform: string, region: string
	blueprint: close({name: string, version: string})
	planes: [string]: close({outputs: [string]: string})
	applications: [...close({name: string, namespace: string})]
})`

// SpokeClusterContext is what a step reads of the cluster name, whose SpokeCluster is in namespace, as context.spokeCluster.
// Every field is there, so that no step has to ask.
func SpokeClusterContext(name, namespace string, of *v2alpha1.OperationCluster) map[string]interface{} {
	planes := make(map[string]interface{}, len(of.PlaneOutputs))
	for plane, outputs := range of.PlaneOutputs {
		planes[plane] = map[string]interface{}{"outputs": mapOf(outputs)}
	}
	apps := make([]interface{}, len(of.Applications))
	for i, a := range of.Applications {
		apps[i] = map[string]interface{}{"name": a.Name, "namespace": a.Namespace}
	}
	var blueprint v2alpha1.OperationClusterBlueprint
	if of.Blueprint != nil {
		blueprint = *of.Blueprint
	}
	return map[string]interface{}{"name": name, "namespace": namespace, "labels": mapOf(of.Labels),
		"kubernetesVersion": of.KubernetesVersion, "platform": of.Platform, "region": of.Region,
		"blueprint": map[string]interface{}{"name": blueprint.Name, "version": blueprint.Version}, "planes": planes, "applications": apps}
}

func mapOf(of map[string]string) map[string]interface{} {
	out := make(map[string]interface{}, len(of))
	for k, v := range of {
		out[k] = v
	}
	return out
}
