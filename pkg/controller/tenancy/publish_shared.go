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
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// Publication is a template to make a revision of at the version its annotation names.
type Publication struct {
	Object client.Object
	Status *v1alpha1.PublishedStatus
	// Version is the one asked for, or empty for a draft, and Hash that of the spec as written.
	Version, Hash string
	// Published are the hashes of the revisions there are, by version.
	Published map[string]string
	// Create writes the revision. A Refused error says it cannot be published as written, a WaitsFor one that it names
	// something not there yet.
	Create func(at metav1.ObjectMeta, version, hash string) error
}

// Publish makes p's revision where its version has none, and says in status what is published. It reports whether p waits
// for something it names.
func Publish(ctx context.Context, cli client.Client, p Publication) (bool, error) {
	versions, byName := make([]string, 0, len(p.Published)), map[string]string{}
	for version, hash := range p.Published {
		versions = append(versions, version)
		byName[tenancy.RevisionName(p.Object.GetName(), version)] = hash
	}
	return (&Publisher{Client: cli}).publish(ctx, p.Object, p.Status, p.Version, p.Hash, versions,
		func(name string) string { return byName[name] }, p.Create)
}

// Refused is an error for something that cannot be published as it is written.
func Refused(err error) error { return refusedError{err} }

// WaitsFor is an error for something to publish that names what is not there yet.
func WaitsFor(format string, args ...any) error {
	return fmt.Errorf("%w: %s", errWaiting, fmt.Sprintf(format, args...))
}

// Pinned is components with each component and trait type at the revision its definition has now, looked up from namespace.
func Pinned(ctx context.Context, cli client.Client, namespace string, components []common.ApplicationComponent) ([]common.ApplicationComponent, error) {
	spec, err := (&Publisher{Client: cli}).pinned(ctx, &v1alpha1.TenantPlane{ObjectMeta: metav1.ObjectMeta{Namespace: namespace},
		Spec: v1alpha1.TenantPlaneSpec{Scopes: v1alpha1.PlaneScopes{Tenant: &v1alpha1.PlaneScope{Components: components}}}})
	if err != nil {
		return nil, err
	}
	return spec.Scopes.Tenant.Components, nil
}
