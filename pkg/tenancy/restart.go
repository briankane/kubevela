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
	"encoding/json"
	"fmt"

	authnv1 "k8s.io/api/authentication/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

// RestartRemoval asks, as whoever cli acts as, for the failed Operation that the removal of o waits for to run again. o is a
// Tenant or a Project. Admission lets whoever may delete it, who need not be able to see the Operation.
func RestartRemoval(ctx context.Context, cli client.Client, o client.Object) error {
	return askFor(ctx, cli, o, AnnotationRestartRemoval)
}

// RestartUpgrade asks, as whoever cli acts as, for the failed Operation that the upgrade of t waits for to run again.
// Admission lets whoever may change t, who need not be able to see the Operation.
func RestartUpgrade(ctx context.Context, cli client.Client, t *v1alpha1.Tenant) error {
	return askFor(ctx, cli, t, AnnotationRestartUpgrade)
}

// askFor puts the name of whoever cli acts as in annotation on o.
func askFor(ctx context.Context, cli client.Client, o client.Object, annotation string) error {
	who := &authnv1.SelfSubjectReview{}
	if err := cli.Create(ctx, who); err != nil {
		return fmt.Errorf("find who is asking: %w", err)
	}
	raw, err := json.Marshal(map[string]interface{}{"metadata": map[string]interface{}{
		"annotations": map[string]string{annotation: who.Status.UserInfo.Username}}})
	if err != nil {
		return err
	}
	return cli.Patch(ctx, o, client.RawPatch(types.MergePatchType, raw))
}
