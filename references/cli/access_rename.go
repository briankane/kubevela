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
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func newAccessRenameCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var file string
	var finish, dryRun bool
	cmd := &cobra.Command{
		Use:   "rename <old> <new>",
		Short: "Give people's grants to the username they are moving to, keeping the old one until --finish.",
		Long: "Adds each new username beside the old one wherever a Tenant, a Project or an AccessRole names it, so nobody is locked out while " +
			"they move, such as before VelaUX acts under the names the hub knows (its hubIdentity setting). Run again with --finish to " +
			"take the old names away; an old name whose new one is not there is left. Groups are not changed.",
		Example: "  vela access rename ann oidc:ann@acme.com\n" +
			"  vela access rename -f names.yaml --dry-run    # each line \"old: new\"\n" +
			"  vela access rename -f names.yaml --finish",
		Args: cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			names, err := renames(args, file)
			if err != nil {
				return err
			}
			return renamePeople(cmd.Context(), f.Client(), names, finish, dryRun, streams)
		},
	}
	cmd.Flags().StringVarP(&file, "file", "f", "", "A YAML file of usernames, each \"old: new\".")
	cmd.Flags().BoolVar(&finish, "finish", false, "Take the old usernames away where the new ones are there.")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Say what would change, and change nothing.")
	return cmd
}

func renames(args []string, file string) (map[string]string, error) {
	names := map[string]string{}
	switch {
	case file != "" && len(args) == 0:
		b, err := os.ReadFile(file) //nolint:gosec // the file the caller names
		if err != nil {
			return nil, err
		}
		if err := yaml.UnmarshalStrict(b, &names); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	case file == "" && len(args) == 2:
		names[args[0]] = args[1]
	default:
		return nil, errors.New("give an old and a new username, or -f with a file of them")
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("%s names nobody", file)
	}
	to := map[string]string{}
	for old, now := range names {
		if old == "" || now == "" || old == now {
			return nil, fmt.Errorf("%q to %q is not a rename", old, now)
		}
		if _, chained := names[now]; chained {
			return nil, fmt.Errorf("%s is both an old and a new username", now)
		}
		if to[now] != "" {
			return nil, fmt.Errorf("%s and %s would both become %s", to[now], old, now)
		}
		to[now] = old
	}
	return names, nil
}

func renamePeople(ctx context.Context, c client.Client, names map[string]string, finish, dryRun bool, streams util.IOStreams) error {
	var tenants v1alpha1.TenantList
	var projects v1alpha1.ProjectList
	var accessRoles accessv1alpha1.AccessRoleList
	for _, l := range []client.ObjectList{&tenants, &projects, &accessRoles} {
		if err := c.List(ctx, l); err != nil {
			return err
		}
	}
	type named struct {
		what string
		obj  client.Object
	}
	var all []named
	for i := range tenants.Items {
		all = append(all, named{"Tenant " + tenants.Items[i].Name, &tenants.Items[i]})
	}
	for i := range projects.Items {
		all = append(all, named{"Project " + tenancy.ProjectRef(&projects.Items[i]), &projects.Items[i]})
	}
	for i := range accessRoles.Items {
		all = append(all, named{"AccessRole " + accessRoles.Items[i].Namespace + "/" + accessRoles.Items[i].Name, &accessRoles.Items[i]})
	}
	changed, failed := 0, 0
	for _, x := range all {
		would, err := tenancy.Rename(x.obj.DeepCopyObject().(client.Object), names, finish)
		if err == nil && would && !dryRun {
			err = retry.RetryOnConflict(retry.DefaultRetry, func() error {
				if err := c.Get(ctx, client.ObjectKeyFromObject(x.obj), x.obj); err != nil {
					return err
				}
				if again, err := tenancy.Rename(x.obj, names, finish); err != nil || !again {
					return err
				}
				return c.Update(ctx, x.obj)
			})
		}
		switch {
		case err != nil:
			failed++
			streams.Errorf("%s: %v\n", x.what, err)
		case would:
			changed++
			streams.Infof("%s\n", x.what)
		}
	}
	done := "changed"
	if dryRun {
		done = "would change"
	}
	streams.Infof("%d %s, %d failed\n", changed, done, failed)
	if failed > 0 {
		return fmt.Errorf("%d could not be changed", failed)
	}
	return nil
}
