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

package fleet

import (
	"context"
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/spokecluster/credential"
)

// CredentialProvider is what can sign the hub in to clusters.
type CredentialProvider struct {
	Name string
	// Schema is the JSON of the OpenAPI schema that it registered with, for what it takes.
	Schema []byte
}

// CredentialProviders is those registered with the hub. There are none to see for a caller who may not list Secrets.
func CredentialProviders(ctx context.Context, cli client.Reader) ([]CredentialProvider, error) {
	var registered corev1.SecretList
	if err := cli.List(ctx, &registered, client.InNamespace(multicluster.ClusterGatewaySecretNamespace), client.HasLabels{credential.LabelKeyProviderRegistration}); err != nil {
		if apierrors.IsForbidden(err) {
			return nil, nil
		}
		return nil, err
	}
	out := make([]CredentialProvider, 0, len(registered.Items))
	for _, r := range registered.Items {
		out = append(out, CredentialProvider{Name: r.Labels[credential.LabelKeyProviderRegistration], Schema: r.Data[credential.RegistrationKeySchema]})
	}
	slices.SortFunc(out, func(a, b CredentialProvider) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}
