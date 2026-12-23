/*
Copyright 2023 The KubeVela Authors.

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
	"encoding/json"
	"fmt"
	"slices"

	jsonpatch "github.com/evanphx/json-patch/v5"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// MaxOperationStatus is how many bytes an Application's status.operationStatus may take. The Application's controller
// writes the whole status, so one too large to be stored would stop it.
const MaxOperationStatus = 64 << 10

// RecordStatus merges patch, a JSON merge patch, into what operation and those before it recorded about component in
// cluster, in the status of the Application at key. Done again, as after a stop, it writes nothing. live reads past the
// cache, so that a conflict is tried again on what is there.
func RecordStatus(ctx context.Context, live client.Reader, cli client.Client, key client.ObjectKey, component, cluster, operation string, patch []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(patch, &fields); err != nil || fields == nil {
		return fmt.Errorf("patch is not an object: %s", patch)
	}
	return retry.RetryOnConflict(retry.DefaultBackoff, func() error {
		app := &v1beta1.Application{}
		if err := live.Get(ctx, key, app); err != nil {
			return err
		}
		was := app.DeepCopy()
		at := slices.IndexFunc(app.Status.OperationStatus, func(e common.ApplicationOperationStatus) bool {
			return e.Component == component && e.Cluster == cluster
		})
		if at < 0 {
			at = len(app.Status.OperationStatus)
			app.Status.OperationStatus = append(app.Status.OperationStatus, common.ApplicationOperationStatus{Component: component, Cluster: cluster})
		}
		entry, before := &app.Status.OperationStatus[at], []byte("{}")
		if entry.Values != nil {
			before = entry.Values.Raw
		}
		after, err := jsonpatch.MergePatch(before, patch)
		if err != nil {
			return fmt.Errorf("merge patch: %w", err)
		}
		if entry.Operation == operation && jsonpatch.Equal(before, after) {
			return nil
		}
		entry.Operation, entry.Time, entry.Values = operation, metav1.Now(), &runtime.RawExtension{Raw: after}
		if size, err := json.Marshal(app.Status.OperationStatus); err != nil {
			return err
		} else if len(size) > MaxOperationStatus {
			return fmt.Errorf("status.operationStatus of Application %s would take %d bytes, and may take %d", app.Name, len(size), MaxOperationStatus)
		}
		return cli.Status().Patch(ctx, app, client.MergeFromWithOptions(was, client.MergeFromWithOptimisticLock{}))
	})
}
