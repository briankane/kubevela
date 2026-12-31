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

package apptrigger

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/kubevela/kube-trigger/pkg/engine"
	pkgmulticluster "github.com/kubevela/pkg/multicluster"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/auth"
)

// RestartedAtAnnotation is the pod template annotation kubectl rollout restart
// sets. The Application's apply merges with what it last applied, so a key it
// never set is kept.
const RestartedAtAnnotation = "kubectl.kubernetes.io/restartedAt"

// restartable are the kinds whose pods a new pod template annotation rolls.
var restartable = map[schema.GroupKind]bool{
	{Group: "apps", Kind: "Deployment"}:  true,
	{Group: "apps", Kind: "StatefulSet"}: true,
	{Group: "apps", Kind: "DaemonSet"}:   true,
}

// RestartComponent rolls the pods of one component's Deployments,
// StatefulSets and DaemonSets, in every cluster the current revision put
// them in, as kubectl rollout restart does, acting as the Application.
type RestartComponent struct {
	Client    client.Client
	Component string
}

// Run stamps each workload, refused if the Application was deleted and made
// again or the component runs none.
func (a RestartComponent) Run(ctx context.Context, ev engine.Event) error {
	app := &v1beta1.Application{}
	if err := a.Client.Get(ctx, types.NamespacedName{Namespace: ev.Owner.Namespace, Name: ev.Owner.Name}, app); err != nil {
		return err
	}
	if ev.Owner.UID != "" && app.UID != ev.Owner.UID {
		return fmt.Errorf("the Application was deleted and made again since the trigger was synced")
	}
	if !hasComponent(app, a.Component) {
		return fmt.Errorf("the Application has no component %q", a.Component)
	}
	_, current, _, _, err := appkeeper.ListApplicationResourceTrackers(ctx, a.Client, app)
	if err != nil {
		return err
	}
	// The event's time, so a retry after one cluster failed writes what the
	// others already have and rolls them no further.
	stamp, _ := ev.Context["timestamp"].(string)
	if stamp == "" {
		stamp = time.Now().UTC().Format(time.RFC3339)
	}
	patch, err := json.Marshal(map[string]interface{}{"spec": map[string]interface{}{"template": map[string]interface{}{
		"metadata": map[string]interface{}{"annotations": map[string]string{RestartedAtAnnotation: stamp}}}}})
	if err != nil {
		return err
	}
	// The workloads are written as the Application writes them when it applies.
	auth.DropUnboundIdentity(app)
	asApp := auth.ContextWithUserInfo(ctx, app)
	stamped := 0
	if current != nil {
		for _, mr := range current.Spec.ManagedResources {
			gvk := schema.FromAPIVersionAndKind(mr.APIVersion, mr.Kind)
			if mr.Deleted || mr.Component != a.Component || !restartable[gvk.GroupKind()] {
				continue
			}
			obj := &unstructured.Unstructured{}
			obj.SetGroupVersionKind(gvk)
			obj.SetNamespace(mr.Namespace)
			obj.SetName(mr.Name)
			if err := a.Client.Patch(pkgmulticluster.WithCluster(asApp, mr.Cluster), obj, client.RawPatch(types.MergePatchType, patch)); err != nil {
				return fmt.Errorf("restart %s %s in cluster %s: %w", mr.Kind, mr.Name, clusterName(mr.Cluster), err)
			}
			stamped++
		}
	}
	if stamped == 0 {
		return fmt.Errorf("component %q runs no Deployment, StatefulSet or DaemonSet in the current revision", a.Component)
	}
	return nil
}

func clusterName(c string) string {
	if c == "" {
		return pkgmulticluster.Local
	}
	return c
}
