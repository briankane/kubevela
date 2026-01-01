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
	"slices"
	"strings"

	admissionv1 "k8s.io/api/admissionregistration/v1"
	corev1 "k8s.io/api/core/v1"
	crdv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"

	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/multicluster"
)

// SpokeClusterGVK is a joined cluster as the hub keeps it. A hub may have none, so they are read without their Go type.
var SpokeClusterGVK = schema.GroupVersionKind{Group: "core.oam.dev", Version: "v1beta1", Kind: "SpokeCluster"}

const (
	// AnnotationSpokeOwner, on a credential Secret, is the <namespace>/<name> of the SpokeCluster that registered it.
	AnnotationSpokeOwner = "spokecluster.core.oam.dev/owner"
	// annotationSpokePolicy, on a credential Secret, is what becomes of it once its SpokeCluster is deleted.
	annotationSpokePolicy = "spokecluster.core.oam.dev/deletion-policy"
	// SpokePolicyOrphan is the deletionPolicy that leaves a cluster registered with no SpokeCluster.
	SpokePolicyOrphan = "orphan"
)

// SpokeClusters are the hub's SpokeClusters, none where it does not have the kind.
func SpokeClusters(ctx context.Context, c client.Reader) ([]unstructured.Unstructured, error) {
	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(SpokeClusterGVK.GroupVersion().WithKind("SpokeClusterList"))
	if err := c.List(ctx, list); err != nil && !meta.IsNoMatchError(err) {
		return nil, err
	}
	return list.Items, nil
}

// ClusterProject is the project a SpokeCluster was made for, by its hub namespace. It is roles.NoProject for one a plane
// made and was told to leave, and empty for one no plane made.
func ClusterProject(sc *unstructured.Unstructured) string {
	// Only KubeVela writes to what has a plane's label, so the project there is its word.
	if l := sc.GetLabels(); l[LabelPlane] != "" && l[LabelProject] != "" {
		return l[LabelProject]
	}
	if sc.GetAnnotations()[AnnotationLeftBy] != "" {
		return roles.NoProject
	}
	return ""
}

// JoinedClusters are the hub and the clusters joined to it by name, each with the project it is for.
func JoinedClusters(ctx context.Context, c client.Reader) ([]roles.Cluster, error) {
	var secrets corev1.SecretList
	if err := c.List(ctx, &secrets, client.InNamespace(multicluster.ClusterGatewaySecretNamespace), client.HasLabels{clustercommon.LabelKeyClusterCredentialType}); err != nil {
		return nil, err
	}
	// The cache lists them in any order, and statuses list destinations in the clusters'.
	slices.SortFunc(secrets.Items, func(a, b corev1.Secret) int { return strings.Compare(a.Name, b.Name) })
	whose := map[string]string{}
	if slices.ContainsFunc(secrets.Items, func(s corev1.Secret) bool { return s.Annotations[AnnotationSpokeOwner] != "" }) {
		spokes, err := SpokeClusters(ctx, c)
		if err != nil {
			return nil, err
		}
		for i := range spokes {
			whose[client.ObjectKeyFromObject(&spokes[i]).String()] = ClusterProject(&spokes[i])
		}
	}
	out := []roles.Cluster{{Name: multicluster.ClusterLocalName}}
	for _, s := range secrets.Items {
		cluster := roles.Cluster{Name: s.Name, Labels: s.Labels}
		if by := s.Annotations[AnnotationSpokeOwner]; by != "" {
			project, found := whose[by]
			if !found && s.Annotations[annotationSpokePolicy] != SpokePolicyOrphan {
				// Whose it is cannot be told.
				project = roles.NoProject
			}
			cluster.Project = project
		}
		out = append(out, cluster)
	}
	return out, nil
}

// ownHubPolicy is a policy KubeVela writes on a hub with Tenants, and never on a cluster joined to one.
const ownHubPolicy = "vela-tenancy-managed-rbac"

// RunsItsOwnTenants reports whether the cluster ctx names is itself a hub with Tenants. It has their CRD and the policy: the
// CRD alone comes with KubeVela whether or not it has Tenants. Turning Tenants off removes neither, so such a cluster still
// counts as a hub until its policies are deleted.
func RunsItsOwnTenants(ctx context.Context, c client.Reader) (bool, error) {
	if err := c.Get(ctx, client.ObjectKey{Name: ownHubPolicy}, &admissionv1.ValidatingAdmissionPolicy{}); err != nil {
		return false, client.IgnoreNotFound(err)
	}
	if err := c.Get(ctx, client.ObjectKey{Name: "tenants.core.oam.dev"}, &crdv1.CustomResourceDefinition{}); err != nil {
		return false, client.IgnoreNotFound(err)
	}
	return true, nil
}
