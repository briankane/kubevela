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

package cli

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
)

// placementPolicy is the name of the policy that says where an install goes.
const placementPolicy = "placement"

// installDestinations are where the project in ns may deploy, or none where the hub does not say.
func installDestinations(ctx context.Context, f velacmd.Factory, ns string) ([]views.DestinationSpec, error) {
	dc, _, err := hubViews(f)
	if errors.Is(err, errViewsNotServed) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	list, err := dc.Resource(viewsGroupVersion.WithResource("destinations")).Namespace(ns).List(ctx, metav1.ListOptions{})
	if apierrors.IsForbidden(err) || apierrors.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]views.DestinationSpec, len(list.Items))
	for i := range list.Items {
		var d views.Destination
		if err := runtime.DefaultUnstructuredConverter.FromUnstructured(list.Items[i].Object, &d); err != nil {
			return nil, err
		}
		out[i] = d.Spec
	}
	return out, nil
}

func destinationName(d views.DestinationSpec) string { return d.Cluster + "." + d.Env }

// destination is the one to names: as the hub does, <cluster>.<namespace>, or a cluster by its name or alias. One the hub
// does not list is taken as it is written, <cluster>/<namespace> or a cluster, for admission to judge.
func destination(known []views.DestinationSpec, ns, to string) (views.DestinationSpec, error) {
	var on []views.DestinationSpec
	for _, d := range known {
		if destinationName(d) == to || d.Cluster+"/"+d.Env == to {
			return d, nil
		}
		if d.Cluster == to || d.Alias == to {
			on = append(on, d)
		}
	}
	if i := slices.IndexFunc(on, func(d views.DestinationSpec) bool { return d.Env == ns }); i >= 0 {
		return on[i], nil
	}
	switch len(on) {
	case 0:
		cluster, env, ok := strings.Cut(to, "/")
		if !ok {
			env = ns
		}
		if cluster == "" || env == "" {
			return views.DestinationSpec{}, ui.Usagef("--to %q is not a destination: name a cluster, or <cluster>/<namespace>", to)
		}
		return views.DestinationSpec{Cluster: cluster, Env: env}, nil
	case 1:
		return on[0], nil
	}
	names := make([]string, len(on))
	for i, d := range on {
		names[i] = destinationName(d)
	}
	return views.DestinationSpec{}, ui.Usagef("--to %s could be any of %s", to, strings.Join(names, ", "))
}

// placementPolicies are the policies that send an Application of ns to each destination: one for each namespace it goes to.
func placementPolicies(ns string, to []views.DestinationSpec) ([]v1beta1.AppPolicy, error) {
	clusters := map[string][]string{}
	var order []string
	for _, d := range to {
		if clusters[d.Env] == nil {
			order = append(order, d.Env)
		}
		if !slices.Contains(clusters[d.Env], d.Cluster) {
			clusters[d.Env] = append(clusters[d.Env], d.Cluster)
		}
	}
	var out []v1beta1.AppPolicy
	for _, env := range order {
		name, spec := placementPolicy, v1alpha1.TopologyPolicySpec{Placement: v1alpha1.Placement{Clusters: clusters[env]}}
		if env != ns {
			name, spec.Namespace = placementPolicy+"-"+env, env
		}
		raw, err := json.Marshal(spec)
		if err != nil {
			return nil, err
		}
		out = append(out, v1beta1.AppPolicy{Name: name, Type: v1alpha1.TopologyPolicyType, Properties: &runtime.RawExtension{Raw: raw}})
	}
	return out, nil
}

// goTo is placementPolicies for destinations as --to names them.
func goTo(ctx context.Context, f velacmd.Factory, ns string, to []string) ([]v1beta1.AppPolicy, error) {
	if len(to) == 0 {
		return nil, nil
	}
	known, err := installDestinations(ctx, f, ns)
	if err != nil {
		return nil, err
	}
	out := make([]views.DestinationSpec, len(to))
	for i, name := range to {
		if out[i], err = destination(known, ns, name); err != nil {
			return nil, err
		}
	}
	return placementPolicies(ns, out)
}
