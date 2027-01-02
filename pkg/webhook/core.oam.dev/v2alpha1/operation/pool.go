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
	"slices"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apiserver/pkg/authentication/serviceaccount"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

// pool is why the pool that op says waits for it does not. KubeVela creates one as the ServiceAccount that the pool names,
// so it is the pool that tells whether op is for it, and not who asks.
func (v *Validator) pool(ctx context.Context, req admission.Request, op *v2alpha1.Operation) (string, error) {
	is, pool, sc := op.Spec.Pool, &v1beta1.ClusterPool{}, &v1beta1.SpokeCluster{}
	for name, o := range map[string]client.Object{is.Name: pool, is.Cluster: sc} {
		if err := v.Live.Get(ctx, client.ObjectKey{Namespace: req.Namespace, Name: name}, o); apierrors.IsNotFound(err) {
			return fmt.Sprintf("pool %s has no cluster %s", is.Name, is.Cluster), nil
		} else if err != nil {
			return "", err
		}
	}
	switch {
	case !metav1.IsControlledBy(sc, pool):
		return fmt.Sprintf("pool %s has no cluster %s", is.Name, is.Cluster), nil
	case !slices.Equal(op.Spec.Clusters, []string{is.Cluster}):
		return "it runs on the cluster it is for, and on no other", nil
	case !slices.ContainsFunc(pool.Spec.Operations, func(o v1beta1.ClusterPoolOperation) bool {
		return string(o.When) == is.When && o.Template == op.Spec.Template && serviceaccount.MakeUsername(req.Namespace, o.ServiceAccountName) == req.UserInfo.Username
	}):
		return fmt.Sprintf("pool %s has no such Operation at %s: KubeVela writes this, for those in the pool's spec.operations", is.Name, is.When), nil
	}
	return "", nil
}
