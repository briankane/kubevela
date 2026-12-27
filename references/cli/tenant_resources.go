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
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access/assume"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

var resourceTrackers = v1beta1.SchemeGroupVersion.WithResource("resourcetrackers")

// oneResource is how long one object is waited for: its cluster may not answer.
const oneResource = 10 * time.Second

// The states of an object a plane made.
const (
	resourceThere   = "there"
	resourceMissing = "missing"
	resourceUnread  = "not known"
)

// tenantResourceView is an object a plane made for a Tenant.
type tenantResourceView struct {
	Plane      string `json:"plane"`
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	Cluster    string `json:"cluster"`
	Namespace  string `json:"namespace,omitempty"`
	State      string `json:"state"`
}

func newTenantResourcesCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var format string
	who := &acting{}
	cmd := &cobra.Command{
		Use: "resources <tenant>", Args: cobra.ExactArgs(1),
		Short: "Show the objects the Platform made for a Tenant and its projects, and any that is missing. A hub admin's.",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, u := cmd.Context(), NewUI(streams)
			f, _, err := who.as(cmd, args, u, f, common.Args{Schema: common.Scheme}, onTenant("get", args[0]),
				assume.Need{Verb: "list", Group: resourceTrackers.Group, Resource: resourceTrackers.Resource})
			if err != nil {
				return err
			}
			if _, err := readTenant(ctx, f.Client(), args[0]); err != nil {
				return err
			}
			all, err := tenantResources(ctx, f.Client(), args[0])
			if err != nil {
				return err
			}
			table := ui.Table{Columns: []string{"PLANE", "KIND", "NAME", "WHERE", "STATE"}, Empty: "The Platform has made nothing for Tenant " + args[0] + "."}
			for _, r := range all {
				where := r.Cluster
				if r.Namespace != "" {
					where += "/" + r.Namespace
				}
				table.Rows = append(table.Rows, []string{r.Plane, r.Kind, r.Name, where, r.State})
			}
			return u.Print(format, all, table)
		},
	}
	who.addFlags(cmd)
	addOutputFlag(cmd, &format)
	return cmd
}

// tenantResources are the objects KubeVela recorded making for a Tenant, and whether each is there now.
func tenantResources(ctx context.Context, c client.Client, tenant string) ([]tenantResourceView, error) {
	var trackers v1beta1.ResourceTrackerList
	if err := c.List(ctx, &trackers, client.MatchingLabels{oam.LabelOwnerKind: "Tenant", oam.LabelOwnerName: tenant}); err != nil {
		return nil, err
	}
	out := []tenantResourceView{}
	for _, rt := range trackers.Items {
		for _, mr := range rt.Spec.ManagedResources {
			if mr.Deleted {
				continue
			}
			r := tenantResourceView{APIVersion: mr.APIVersion, Kind: mr.Kind, Name: mr.Name, Namespace: mr.Namespace, Cluster: cmp.Or(mr.Cluster, multicluster.ClusterLocalName)}
			if o, err := mr.ToUnstructuredWithData(); err == nil {
				_, r.Plane, _ = strings.Cut(o.GetLabels()[tenancy.LabelPlane], ".")
			}
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b tenantResourceView) int {
		return cmp.Or(strings.Compare(a.Plane, b.Plane), strings.Compare(a.Cluster, b.Cluster), strings.Compare(a.Namespace, b.Namespace), strings.Compare(a.Kind, b.Kind), strings.Compare(a.Name, b.Name))
	})
	unanswered := map[string]bool{}
	for i := range out {
		out[i].State = resourceState(ctx, c, out[i], unanswered)
	}
	return out, nil
}

// resourceState reads r where it is. A cluster in unanswered is not asked again.
func resourceState(ctx context.Context, c client.Client, r tenantResourceView, unanswered map[string]bool) string {
	if unanswered[r.Cluster] {
		return resourceUnread
	}
	ctx, cancel := context.WithTimeout(multicluster.ContextWithClusterName(ctx, r.Cluster), oneResource)
	defer cancel()
	o := &unstructured.Unstructured{}
	o.SetGroupVersionKind(schema.FromAPIVersionAndKind(r.APIVersion, r.Kind))
	switch err := c.Get(ctx, client.ObjectKey{Namespace: r.Namespace, Name: r.Name}, o); {
	case err == nil:
		return resourceThere
	case apierrors.IsNotFound(err):
		return resourceMissing
	default:
		unanswered[r.Cluster] = ctx.Err() != nil
		return resourceUnread
	}
}
