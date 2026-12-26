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

package application

import (
	"context"
	"fmt"
	"maps"

	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/pkg/composition"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// LabelCompositionPath names the composition part a Secret was written for,
// beside the Application's name and namespace labels.
const LabelCompositionPath = "composition.oam.dev/path"

// compositionSecrets writes the Secrets compositions keep sensitive values
// in, straight to the placement's cluster: the ResourceTracker records every
// object it dispatches in full, so these never go through it.
type compositionSecrets struct {
	cli client.Client
}

var _ composition.Secrets = compositionSecrets{}

func secretLabels(owner composition.SecretOwner) map[string]string {
	// A label value may not hold "/", so the path is written with "." between
	// its parts, which component names never hold.
	path := []byte(owner.Path)
	for i := range path {
		if path[i] == '/' {
			path[i] = '.'
		}
	}
	return map[string]string{oam.LabelAppName: owner.App, oam.LabelAppNamespace: owner.AppNamespace, LabelCompositionPath: string(path)}
}

// secretOwnedBy is whether s was written for owner.
func secretOwnedBy(s *corev1.Secret, owner composition.SecretOwner) bool {
	for k, v := range secretLabels(owner) {
		if s.Labels[k] != v {
			return false
		}
	}
	return true
}

func (s compositionSecrets) Write(ctx context.Context, p composition.Placement, owner composition.SecretOwner, name string, data map[string]string) error {
	ctx = multicluster.ContextWithClusterName(ctx, p.Cluster)
	bytes := make(map[string][]byte, len(data))
	for k, v := range data {
		bytes[k] = []byte(v)
	}
	have := &corev1.Secret{}
	err := s.cli.Get(ctx, client.ObjectKey{Namespace: p.Namespace, Name: name}, have)
	if kerrors.IsNotFound(err) {
		return s.cli.Create(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: p.Namespace, Labels: secretLabels(owner)},
			Type:       corev1.SecretTypeOpaque,
			Data:       bytes,
		})
	}
	if err != nil {
		return err
	}
	if !secretOwnedBy(have, owner) {
		return fmt.Errorf("Secret %s/%s exists and was not written by %s of Application %s", p.Namespace, name, owner.Path, owner.App)
	}
	if maps.EqualFunc(have.Data, bytes, func(a, b []byte) bool { return string(a) == string(b) }) {
		return nil
	}
	have.Data = bytes
	return s.cli.Update(ctx, have)
}

func (s compositionSecrets) Delete(ctx context.Context, p composition.Placement, owner composition.SecretOwner, name string) error {
	ctx = multicluster.ContextWithClusterName(ctx, p.Cluster)
	have := &corev1.Secret{}
	err := s.cli.Get(ctx, client.ObjectKey{Namespace: p.Namespace, Name: name}, have)
	if kerrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !secretOwnedBy(have, owner) {
		// Someone else's by now: never delete what this part did not write.
		return nil
	}
	return client.IgnoreNotFound(s.cli.Delete(ctx, have))
}
