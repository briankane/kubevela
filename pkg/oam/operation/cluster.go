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
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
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

// SpokeClusterContextSchema types what fleet.SpokeClusterContext gives.
const SpokeClusterContextSchema = `close({
	name: string, namespace: string, labels: [string]: string
	kubernetesVersion: string, platform: string, region: string
	blueprint: close({name: string, version: string})
	planes: [string]: close({outputs: [string]: string})
	applications: [...close({name: string, namespace: string})]
})`
