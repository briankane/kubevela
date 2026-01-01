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
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"k8s.io/apiserver/pkg/endpoints/request"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/accessrules"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	pkgpolicy "github.com/oam-dev/kubevela/pkg/policy"
	"github.com/oam-dev/kubevela/pkg/scopeconfine"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// AppliedRules are what the Platform opens outside a project's own destinations.
type AppliedRules interface {
	// Opens reports whether an Application in the hub namespace app may write gk name on cluster: a cluster-scoped
	// object, or one in a namespace the Platform holds.
	Opens(ctx context.Context, app, cluster string, gk schema.GroupKind, namespace, name string) (bool, error)
}

// RulesInForce are the ones vela-core runs with, or nil where it runs with none.
func RulesInForce() AppliedRules {
	if accessrules.Default == nil || scopeconfine.Default == nil {
		return nil
	}
	return rulesInForce{}
}

type rulesInForce struct{}

func (rulesInForce) Opens(ctx context.Context, app, cluster string, gk schema.GroupKind, namespace, name string) (bool, error) {
	if namespace == "" {
		if namespaced, known := scopeconfine.Default.Namespaced(ctx, cluster, gk); known && namespaced {
			return true, nil // recorded with no namespace, so nothing is known against it
		}
		if ok, err := scopeconfine.Default.KindGranted(ctx, app, gk); ok || err != nil {
			return ok, err
		}
	}
	return accessrules.Default.Opens(ctx, renderscope.Namespace{Name: app}, cluster, gk, namespace, name), nil
}

// WithdrawnAccess lists what app uses that its project may no longer: definitions, places it deploys to, and objects
// the Platform's rules opened, each named as the Application names it. Admission refuses a new use of any of them;
// these are ones it let through before.
func WithdrawnAccess(ctx context.Context, cli client.Client, rules AppliedRules, app *v1beta1.Application) ([]string, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) || access.AccessMode == access.ModeOff && tenancy.Mode == tenancy.ProjectModeOff {
		return nil, nil
	}
	// Asked as KubeVela on the hub, whomever the Application runs as.
	ctx = multicluster.ContextWithClusterName(request.WithUser(ctx, nil), multicluster.ClusterLocalName)
	m, err := tenancy.Lookup(ctx, cli, app.Namespace)
	if err != nil {
		return nil, err
	}
	if !m.IsProject() || m.Retired || tenancy.ProjectTenant(m.Project) == tenancy.PlatformTenant() {
		return nil, nil
	}
	var out []string
	if access.AccessMode != access.ModeOff {
		if out, err = withdrawnDefinitions(ctx, cli, m, app); err != nil {
			return nil, err
		}
	}
	applied, err := withdrawnPlaces(ctx, cli, rules, m, app)
	return append(out, applied...), err
}

// reachOf are the <cluster>/<namespace> an Application in the project's hub namespace ns may use, ns itself among them.
func reachOf(m tenancy.Membership, ns string) map[string]bool {
	reach := map[string]bool{multicluster.ClusterLocalName + "/" + ns: true}
	for _, d := range m.Reach(ns) {
		reach[d] = true
	}
	return reach
}

// What LostPlace says.
const (
	LostClusterMessage   = "This project no longer has access to this cluster"
	LostNamespaceMessage = "This project no longer has access to this namespace"
)

// LostPlace says, for the person reading app's status, that its project may no longer use namespace on cluster, or ""
// where it may or projects are not held to their places. An empty namespace is app's own.
func LostPlace(ctx context.Context, cli client.Client, app *v1beta1.Application, cluster, namespace string) (string, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) || tenancy.Mode == tenancy.ProjectModeOff {
		return "", nil
	}
	ctx = multicluster.ContextWithClusterName(request.WithUser(ctx, nil), multicluster.ClusterLocalName)
	m, err := tenancy.Lookup(ctx, cli, app.Namespace)
	if err != nil {
		return "", err
	}
	if !m.IsProject() || m.Retired || tenancy.ProjectTenant(m.Project) == tenancy.PlatformTenant() {
		return "", nil
	}
	if cluster == "" {
		cluster = multicluster.ClusterLocalName
	}
	if namespace == "" {
		namespace = app.Namespace
	}
	reach := reachOf(m, app.Namespace)
	if reach[cluster+"/"+namespace] {
		return "", nil
	}
	for place := range reach {
		if strings.HasPrefix(place, cluster+"/") {
			return LostNamespaceMessage, nil
		}
	}
	return LostClusterMessage, nil
}

func withdrawnDefinitions(ctx context.Context, cli client.Client, m tenancy.Membership, app *v1beta1.Application) ([]string, error) {
	refusals, err := refusalsNow(ctx, cli, m, app)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, r := range refusals {
		if r.failed {
			return nil, r.err
		}
		if s := fmt.Sprintf("%s type %s", r.kind, r.uses); !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out, nil
}

func withdrawnPlaces(ctx context.Context, cli client.Client, rules AppliedRules, m tenancy.Membership, app *v1beta1.Application) ([]string, error) {
	var objects, places []string
	add := func(to *[]string, s string) {
		if !slices.Contains(*to, s) {
			*to = append(*to, s)
		}
	}
	reach := reachOf(m, app.Namespace)
	place := func(cluster, namespace string) string {
		return fmt.Sprintf("namespace %s on cluster %s", namespace, cluster)
	}
	if tenancy.Mode != tenancy.ProjectModeOff {
		for _, p := range app.Spec.Policies {
			if p.Type != v1alpha1.TopologyPolicyType {
				continue
			}
			placements, err := pkgpolicy.GetPlacementsFromTopologyPolicies(ctx, cli, app.Namespace, []v1beta1.AppPolicy{p}, true)
			if err != nil {
				continue // the deploy reports a topology that does not resolve
			}
			for _, pl := range placements {
				ns := pl.Namespace
				if ns == "" {
					ns = app.Namespace
				}
				if !reach[pl.Cluster+"/"+ns] {
					add(&places, place(pl.Cluster, ns))
				}
			}
		}
	}
	for _, o := range app.Status.AppliedResources {
		cluster := o.Cluster
		if cluster == "" {
			cluster = multicluster.ClusterLocalName
		}
		switch {
		case o.Namespace == "" && rules == nil,
			o.Namespace != "" && (tenancy.Mode == tenancy.ProjectModeOff || reach[cluster+"/"+o.Namespace]),
			// What the Platform's own definitions put in vela-system is theirs to answer for.
			o.Namespace == oam.SystemDefinitionNamespace && cluster == multicluster.ClusterLocalName:
			continue
		}
		if rules != nil {
			ok, err := rules.Opens(ctx, app.Namespace, cluster, o.GroupVersionKind().GroupKind(), o.Namespace, o.Name)
			if err != nil {
				return nil, err
			}
			if ok {
				continue
			}
		}
		if o.Namespace == "" {
			add(&objects, fmt.Sprintf("%s %s on cluster %s", o.Kind, o.Name, cluster))
		} else {
			add(&places, place(cluster, o.Namespace))
		}
	}
	return append(objects, places...), nil
}

// refusalsNow are what admission would refuse of app's definitions today.
func refusalsNow(ctx context.Context, cli client.Client, m tenancy.Membership, app *v1beta1.Application) ([]accessRefusal, error) {
	held, err := access.Local{Reader: cli}.Holding(ctx, m.Subject(), tenancy.ProjectNamespace(m.Project))
	if err != nil {
		return nil, err
	}
	refusals, _ := (&ValidatingHandler{Client: cli}).definitionRefusals(ctx, app, m, access.Checker{Decider: held})
	return refusals, nil
}

// LocalDefinitionsRefused is why app does not render: it uses definitions of its project's own, of kinds the project may
// no longer author (KEP-2.36, Local definitions). A grant taken away stops nothing running (WithdrawnAccess); this does,
// as the definition is the project's own to replace.
func LocalDefinitionsRefused(ctx context.Context, cli client.Client, app *v1beta1.Application) error {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) || access.AccessMode != access.ModeEnforce {
		return nil
	}
	// Asked as KubeVela on the hub, whomever the Application runs as.
	ctx = multicluster.ContextWithClusterName(request.WithUser(ctx, nil), multicluster.ClusterLocalName)
	m, err := tenancy.Lookup(ctx, cli, app.Namespace)
	if err != nil {
		return err
	}
	if !m.IsProject() || len(tenancy.LocalDefinitionKinds(m.Chain, m.Project)) == len(tenancy.AllLocalDefinitionKinds) {
		return nil
	}
	refusals, err := refusalsNow(ctx, cli, m, app)
	if err != nil {
		return err
	}
	var errs field.ErrorList
	for _, r := range refusals {
		if r.own {
			errs = append(errs, r.err)
		}
	}
	return errs.ToAggregate()
}
