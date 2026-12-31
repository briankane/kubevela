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
	"sort"
	"strings"
	"time"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"
	"github.com/spf13/cobra"
	authzv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	velaaccess "github.com/oam-dev/kubevela/pkg/controller/access"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/env"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// TenantCommandGroup is vela tenant (KEP-2.36).
func TenantCommandGroup(f velacmd.Factory, order string, streams util.IOStreams) *cobra.Command {
	cmd := &cobra.Command{Use: "tenant", Short: "Make and change Tenants, their people and what is set up for them.",
		Annotations: map[string]string{types.TagCommandType: types.TypePlatform, types.TagCommandOrder: order}}
	cmd.AddCommand(newTenantListCommand(f, streams), newTenantShowCommand(f, streams), newTenantCreateCommand(f, streams), newTenantEditCommand(f, streams),
		newTenantDeleteCommand(f, streams), newTenantMembersCommand(f, streams), newTenantLimitCommand(f, streams), newTenantOperatorsCommand(f, streams),
		newTenantSessionsCommand(f, streams), newTenantDestinationsCommand(f, streams), newTenantResourcesCommand(f, streams))
	var tenant, as string
	adopt := &cobra.Command{
		Use:   "adopt <namespace> --tenant <tenant>",
		Short: "Bring an existing namespace into a Tenant as a project. A hub admin's: it hands the Tenant whatever runs there.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := as
			if name == "" {
				name = strings.TrimPrefix(args[0], tenant+"-")
			}
			p := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: tenancy.TenantNamespace(tenant), Name: name},
				Spec: v1alpha1.ProjectSpec{Namespace: args[0]}}
			if err := f.Client().Create(cmd.Context(), p); err != nil {
				return err
			}
			streams.Infof("Project %s created, adopting namespace %s.\n", tenancy.ProjectRef(p), args[0])
			return nil
		},
	}
	adopt.Flags().StringVar(&tenant, "tenant", "", "The Tenant to adopt it into.")
	adopt.Flags().StringVar(&as, "as", "", "The project's name in the Tenant; the namespace without the Tenant's prefix by default.")
	_ = adopt.MarkFlagRequired("tenant")
	cmd.AddCommand(adopt, &cobra.Command{
		Use:   "restart-removal <tenant>",
		Short: "Run the failed Operation again that a Tenant's removal waits for, from the step that failed.",
		Long: "Run the failed Operation again that a Tenant's removal waits for, from the step that failed. Whoever may delete the Tenant may, " +
			"without access to the Operation. The Tenant's RemovalHeld condition says how it goes on.",
		Example: "  vela tenant restart-removal acme",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			t := &v1alpha1.Tenant{}
			if err := f.Client().Get(cmd.Context(), client.ObjectKey{Name: args[0]}, t); err != nil {
				return err
			}
			return restartRemoval(cmd.Context(), f.Client(), t, "Tenant "+t.Name, streams)
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "restart-upgrade <tenant>",
		Short: "Run the failed Operation again that a Tenant's upgrade waits for, from the step that failed.",
		Long: "Run the failed Operation again that a Tenant's move to a new version of its blueprint waits for, from the step that failed. " +
			"Whoever may change the Tenant may, without access to the Operation. The Tenant's UpgradeHeld condition says how it goes on.",
		Example: "  vela tenant restart-upgrade acme",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			t := &v1alpha1.Tenant{}
			if err := f.Client().Get(cmd.Context(), client.ObjectKey{Name: args[0]}, t); err != nil {
				return err
			}
			if t.DeletionTimestamp != nil {
				return fmt.Errorf("Tenant %s is being removed: vela tenant restart-removal %s restarts what that waits for", t.Name, t.Name)
			}
			return restartHeld(t.Status.Conditions, tenancy.ConditionUpgradeHeld, "upgrade of Tenant "+t.Name, streams, func() error {
				return tenancy.RestartUpgrade(cmd.Context(), f.Client(), t)
			})
		},
	}, newTenantBlueprintCommand(f, streams))
	return cmd
}

// ProjectCommandGroup is vela project (KEP-2.36).
func ProjectCommandGroup(f velacmd.Factory, c common.Args, order string, streams util.IOStreams) *cobra.Command {
	cmd := &cobra.Command{Use: "project", Short: "Make and change projects and their people, and choose the current one.",
		Annotations: map[string]string{types.TagCommandType: types.TypePlatform, types.TagCommandOrder: order}}
	cmd.AddCommand(newProjectListCommand(f, streams), newProjectShowCommand(f, streams), newProjectCreateCommand(f, streams), newProjectEditCommand(f, streams),
		newProjectDeleteCommand(f, streams), newProjectMembersCommand(f, streams), newProjectOperatorsCommand(f, streams), &cobra.Command{
			Use:   "use <tenant>/<project>",
			Short: "Make a project current: vela commands that follow the current env follow it.",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				p, err := projectSeen(cmd.Context(), f.Client(), args[0])
				if err != nil {
					return err
				}
				if err := env.SetCurrentEnv(&types.EnvMeta{Name: p.Namespace, Namespace: p.Namespace}); err != nil {
					return err
				}
				streams.Infof("Now using project %s (namespace %s).\n", p.Name, p.Namespace)
				return nil
			},
		}, newProjectMoveCommand(f, streams), &cobra.Command{
			Use:   "restart-removal <tenant>/<project>",
			Short: "Run the failed Operation again that a project's removal waits for, from the step that failed.",
			Long: "Run the failed Operation again that a project's removal waits for, from the step that failed. Whoever may delete the project may, " +
				"without access to the Operation. The Project's RemovalHeld condition says how it goes on.",
			Example: "  vela project restart-removal acme/api",
			Args:    cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				p, err := findProject(cmd.Context(), f.Client(), args[0])
				if err != nil {
					return err
				}
				return restartRemoval(cmd.Context(), f.Client(), p, "project "+tenancy.ProjectRef(p), streams)
			},
		})
	cmd.AddCommand(newProjectViewCommands(c, streams)...)
	return cmd
}

func newProjectMoveCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var to, as string
	var dryRun bool
	cmd := &cobra.Command{
		Use:     "move <tenant>/<project> --to <tenant>",
		Short:   "Move a project to another Tenant, keeping its namespace; --dry-run lists what does not fit and which Applications would re-render.",
		Example: "  vela project move payments/api --to risk --dry-run",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			c, u := f.Client(), NewUI(streams)
			st, err := loadTenancyState(ctx, c)
			if apierrors.IsForbidden(err) {
				return moveAsTenantAdmin(ctx, u, c, args[0], to, as, dryRun)
			}
			if err != nil {
				return err
			}
			p, err := findProject(ctx, c, args[0])
			if err != nil {
				return err
			}
			if _, ok := st.Tenants[to]; !ok {
				return fmt.Errorf("no Tenant %s", to)
			}
			from, ns := tenancy.ProjectTenant(p), tenancy.ProjectNamespace(p)
			before := tenancy.Compute(st)
			moved := movedProject(p, to, as)
			st.Projects[ns] = moved
			st.Bound[ns] = []string{to}
			after := tenancy.Compute(st)

			var problems []string
			var existing v1alpha1.Project
			if err := c.Get(ctx, client.ObjectKeyFromObject(moved), &existing); err == nil {
				problems = append(problems, fmt.Sprintf("Tenant %s already has a project %s: pass --as <name>", to, moved.Name))
			}
			for _, pr := range tenancy.MoveProblems(st, before, after, ns, from) {
				problems = append(problems, fmt.Sprintf("%s %s: %s", pr.Kind, pr.Name, pr.Reason))
			}
			for _, t := range []string{from, to} {
				if !mayUpdateTenant(ctx, c, t) {
					problems = append(problems, "you may not update Tenant "+t+": a move is decided by an admin of both, or a hub admin")
				}
			}
			lost := minus(before.Projects[ns].Destinations, after.Projects[ns].Destinations)
			var apps v1beta1.ApplicationList
			if err := c.List(ctx, &apps, client.InNamespace(ns)); err != nil {
				return err
			}
			streams.Infof("Moving %s to %s, keeping namespace %s.\n", tenancy.ProjectRef(p), tenancy.ProjectRef(moved), ns)
			if len(problems) == 0 {
				streams.Info("Fits the new Tenant.")
			} else {
				streams.Info("Does not fit:")
				for _, x := range problems {
					streams.Infof("  %s\n", x)
				}
			}
			if len(lost) > 0 {
				streams.Infof("Destinations it would lose: %s\n", strings.Join(lost, ", "))
			}
			streams.Infof("Applications that would re-render (context.tenant changes): %d\n", len(apps.Items))
			for _, a := range apps.Items {
				streams.Infof("  %s\n", a.Name)
			}
			if dryRun {
				return nil
			}
			if len(problems) > 0 {
				return fmt.Errorf("not moved: %d problems", len(problems))
			}
			return moveMade(ctx, u, c, moved)
		},
	}
	cmd.Flags().StringVar(&to, "to", "", "The Tenant to move it to.")
	cmd.Flags().StringVar(&as, "as", "", "Its name in the new Tenant, if that Tenant already has a project of the same name.")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Only report.")
	_ = cmd.MarkFlagRequired("to")
	return cmd
}

// restartRemoval has the failed Operation run again that the removal of o, called name, waits for.
func restartRemoval(ctx context.Context, c client.Client, o client.Object, name string, streams util.IOStreams) error {
	if o.GetDeletionTimestamp() == nil {
		return fmt.Errorf("%s is not being removed", name)
	}
	return restartHeld(*tenancy.RemovalConditions(o), tenancy.ConditionRemovalHeld, "removal of "+name, streams, func() error { return tenancy.RestartRemoval(ctx, c, o) })
}

// restartHeld has ask restart the Operation that holds what, such as "removal of Tenant acme", if condition says that it failed.
func restartHeld(conditions []metav1.Condition, condition, what string, streams util.IOStreams, ask func() error) error {
	held := meta.FindStatusCondition(conditions, condition)
	switch {
	case held == nil || held.Status != metav1.ConditionTrue:
		return fmt.Errorf("nothing holds the %s", what)
	case held.Reason != tenancy.RemovalOperationFailed && held.Reason != tenancy.RemovalRestartRefused:
		return fmt.Errorf("the %s has not failed: %s", what, held.Message)
	}
	if err := ask(); err != nil {
		return err
	}
	streams.Infof("KubeVela will restart the %s. Its %s condition says how it goes on.\n", what, condition)
	return nil
}

// moveAsTenantAdmin moves a project for an admin of both Tenants, who may not read all that says whether it fits. The hub
// says so instead, and leaves the project where it is if it does not.
func moveAsTenantAdmin(ctx context.Context, u *ui.UI, c client.Client, ref, to, as string, dryRun bool) error {
	tenant, name, err := splitProject(ctx, c, ref)
	if err != nil {
		return err
	}
	for _, t := range []string{tenant, to} {
		if !mayUpdateTenant(ctx, c, t) {
			return fmt.Errorf("you may not move %s/%s to Tenant %s: that takes an admin of both Tenants, or a hub admin, and you are not an admin of %s", tenant, name, to, t)
		}
	}
	if dryRun {
		return fmt.Errorf("only a hub admin can check a move first. Without --dry-run the hub checks it, and %s/%s stays where it is if it does not fit", tenant, name)
	}
	var p v1alpha1.Project
	if err := c.Get(ctx, client.ObjectKey{Namespace: tenancy.TenantNamespace(tenant), Name: name}, &p); err != nil {
		return err
	}
	if err := u.Confirm(ctx, fmt.Sprintf("Move project %s/%s to Tenant %s?", tenant, name, to),
		fmt.Sprintf("It keeps its namespace, %s, and loses what it has from Tenant %s. It stays where it is if it does not fit.", tenancy.ProjectNamespace(&p), tenant)); err != nil {
		return err
	}
	return moveMade(ctx, u, c, movedProject(&p, to, as))
}

// moveMade writes a moved project and says how it came out. The controller binds both Tenants' people, moves the
// namespace's label, then removes the old Project. One it refuses is taken back.
func moveMade(ctx context.Context, u *ui.UI, c client.Client, moved *v1alpha1.Project) error {
	ref := tenancy.ProjectRef(moved)
	if err := c.Create(ctx, moved); err != nil {
		if apierrors.IsAlreadyExists(err) {
			return fmt.Errorf("there is a project %s already: pass --as <name>", ref)
		}
		return err
	}
	for until := time.Now().Add(madeWait); time.Now().Before(until); {
		if err := c.Get(ctx, client.ObjectKeyFromObject(moved), moved); err != nil {
			return err
		}
		if moved.Status.Phase == v1alpha1.NamespaceReady {
			u.Notef("Project %s has moved. It is still in namespace %s.", ref, moved.Status.Namespace)
			return nil
		}
		if state, message := tenancy.Readiness(moved, moved.Status.Conditions); state == tenancy.ReasonMoveRefused {
			if err := c.Delete(ctx, moved); client.IgnoreNotFound(err) != nil {
				return fmt.Errorf("%s. Delete project %s, which is what is left of the move: %w", message, ref, err)
			}
			return errors.New(message)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	u.Notef("Project %s is still moving: vela project show %s says how it stands.", ref, ref)
	return nil
}

// movedProject is p written into Tenant to, holding its namespace.
func movedProject(p *v1alpha1.Project, to, as string) *v1alpha1.Project {
	name := as
	if name == "" {
		name = p.Name
	}
	return &v1alpha1.Project{
		ObjectMeta: metav1.ObjectMeta{Namespace: tenancy.TenantNamespace(to), Name: name, Labels: p.Labels,
			Annotations: map[string]string{tenancy.AnnotationMovedFrom: tenancy.ProjectTenant(p)}},
		Spec: func() v1alpha1.ProjectSpec {
			s := *p.Spec.DeepCopy()
			s.Namespace = tenancy.ProjectNamespace(p)
			// Its environments keep their namespaces too, whatever the new Tenant is called.
			for i, e := range s.Environments {
				if e.Name != "" && e.Name != v1alpha1.DefaultEnvironment {
					s.Environments[i].Namespace = access.EnvironmentNamespace(p, e)
				}
			}
			return s
		}(),
	}
}

// lookupRefused says what to write instead, and is still the refusal it came from.
type lookupRefused struct {
	say   string
	cause error
}

func (e lookupRefused) Error() string { return e.say }
func (e lookupRefused) Unwrap() error { return e.cause }

// findProject finds a project by <tenant>/<project>, or by its hub namespace.
func findProject(ctx context.Context, c client.Client, ref string) (*v1alpha1.Project, error) {
	if t, name, ok := strings.Cut(ref, "/"); ok {
		var p v1alpha1.Project
		if err := c.Get(ctx, client.ObjectKey{Namespace: tenancy.TenantNamespace(t), Name: name}, &p); err != nil {
			if apierrors.IsForbidden(err) {
				// Its members may not read it there, and one that adopted a namespace is not in the usual one.
				return nil, lookupRefused{fmt.Sprintf("you may not look up projects in Tenant %s: name the project by its namespace, which is %s-%s unless it adopted another", t, t, name), err}
			}
			return nil, err
		}
		return &p, nil
	}
	var pl v1alpha1.ProjectList
	if err := c.List(ctx, &pl); err != nil {
		return nil, err
	}
	for i := range pl.Items {
		if tenancy.ProjectNamespace(&pl.Items[i]) == ref {
			return &pl.Items[i], nil
		}
	}
	return nil, fmt.Errorf("no project %s: name it <tenant>/<project>, or by its namespace", ref)
}

func mayUpdateTenant(ctx context.Context, c client.Client, tenant string) bool {
	ssar := &authzv1.SelfSubjectAccessReview{Spec: authzv1.SelfSubjectAccessReviewSpec{ResourceAttributes: &authzv1.ResourceAttributes{
		Verb: "update", Group: roles.GroupCore, Resource: "tenants", Name: tenant}}}
	return c.Create(ctx, ssar) == nil && ssar.Status.Allowed
}

func minus(a, b []string) []string {
	var out []string
	for _, x := range a {
		if !containsStr(b, x) {
			out = append(out, x)
		}
	}
	return out
}

// loadTenancyState reads what the Tenant controller plans from, as the caller sees it.
func loadTenancyState(ctx context.Context, c client.Client) (tenancy.State, error) {
	st := tenancy.State{Tenants: map[string]*v1alpha1.Tenant{}, Projects: map[string]*v1alpha1.Project{}, Bound: map[string][]string{},
		SharedNamespaces: map[string]string{}, Environments: map[string][]v1alpha1.EnvironmentStatus{}}
	var tl v1alpha1.TenantList
	if err := c.List(ctx, &tl); err != nil {
		return st, err
	}
	for i := range tl.Items {
		st.Tenants[tl.Items[i].Name] = &tl.Items[i]
		st.SharedNamespaces[tl.Items[i].Name] = tenancy.SharedNamespace(&tl.Items[i])
	}
	var pl v1alpha1.ProjectList
	if err := c.List(ctx, &pl); err != nil {
		return st, err
	}
	for i := range pl.Items {
		p := &pl.Items[i]
		st.Projects[tenancy.ProjectNamespace(p)] = p
		st.Bound[tenancy.ProjectNamespace(p)] = []string{tenancy.ProjectTenant(p)}
		st.Environments[tenancy.ProjectNamespace(p)] = p.Status.Environments
	}
	st.Clusters = []roles.Cluster{{Name: multicluster.ClusterLocalName}}
	var secrets corev1.SecretList
	if err := c.List(ctx, &secrets, client.InNamespace(multicluster.ClusterGatewaySecretNamespace), client.HasLabels{clustercommon.LabelKeyClusterCredentialType}); err != nil {
		return st, err
	}
	for _, s := range secrets.Items {
		st.Clusters = append(st.Clusters, roles.Cluster{Name: s.Name, Labels: s.Labels})
	}
	var crs rbacv1.ClusterRoleList
	if err := c.List(ctx, &crs); err != nil {
		return st, err
	}
	byName := map[string]rbacv1.ClusterRole{}
	for _, r := range crs.Items {
		byName[r.Name] = r
	}
	st.Roles = func(n string) (rbacv1.ClusterRole, bool) { r, ok := byName[n]; return r, ok }
	var err error
	if st.LocalDefinitions, err = tenancy.LocalDefinitions(ctx, c); err != nil {
		return st, err
	}
	st.Config = (&velaaccess.ConfigSource{Client: c, SystemNamespace: oam.SystemDefinitionNamespace}).Get(ctx)
	return st, nil
}

func sortedSetKeys(m map[string]map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
