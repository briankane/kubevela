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
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	corev1alpha1 "github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// ErrAccessRefused is can-i's answer of no, so vela exits 1 after printing it.
var ErrAccessRefused = errors.New("refused")

// thingGroups is the API group of each resource a KubeVela check names.
var thingGroups = map[string]string{
	"componentdefinitions": roles.GroupCore, "traitdefinitions": roles.GroupCore, "policydefinitions": roles.GroupCore,
	"workflowstepdefinitions": roles.GroupCore, "sourcedefinitions": roles.GroupCore, "operationtemplates": roles.GroupCore,
	"tenantplanes": roles.GroupCore, "applicationtemplates": roles.GroupCore, "projects": roles.GroupCore, "applications": roles.GroupCore, "crates": roles.GroupCore,
	"virtualclusters": roles.GroupCluster, "envs": roles.GroupAccess, "destinations": roles.GroupAccess, "roles": roles.GroupAccess,
	"packages": roles.GroupCue,
}

// parseThing reads <resource>[.<group>]/<name>.
func parseThing(thing string) (group, resource, name string, err error) {
	resource, name, _ = strings.Cut(thing, "/")
	if r, g, ok := strings.Cut(resource, "."); ok {
		return g, r, name, nil
	}
	g, ok := thingGroups[resource]
	if !ok {
		return "", "", "", fmt.Errorf("%s is not a resource vela access knows; write it as <resource>.<group>/<name>", resource)
	}
	return g, resource, name, nil
}

type subjectFlags struct {
	project, as, namespace string
	asGroups               []string
	jsonOut                bool
}

func (sf *subjectFlags) add(cmd *cobra.Command) {
	cmd.Flags().StringVar(&sf.project, "project", "", "Ask as this project's identity, in its namespace: <tenant>/<project>, or the namespace.")
	cmd.Flags().StringVar(&sf.as, "as", "", "Ask as this user (a SubjectAccessReview, so no impersonation is needed).")
	cmd.Flags().StringSliceVar(&sf.asGroups, "as-group", nil, "Groups for --as.")
	cmd.Flags().StringVarP(&sf.namespace, "namespace", "n", "", "The namespace to ask in; the project's with --project.")
	cmd.Flags().BoolVar(&sf.jsonOut, "json", false, "Print JSON.")
}

// request builds the access request; a nil subject means the caller themselves.
func (sf *subjectFlags) request(ctx context.Context, c client.Client, verb, thing string) (*access.Request, error) {
	g, r, n, err := parseThing(thing)
	if err != nil {
		return nil, err
	}
	req := &access.Request{Verb: verb, Group: g, Resource: r, Name: n, Namespace: sf.namespace}
	switch {
	case sf.project != "":
		ns, err := projectNamespace(ctx, c, sf.project)
		if err != nil {
			return nil, err
		}
		sf.project = ns
		m, err := tenancy.Lookup(ctx, c, sf.project)
		if err != nil {
			return nil, err
		}
		if !m.IsProject() {
			return nil, fmt.Errorf("%s is not a live project", sf.project)
		}
		req.Subject = m.Subject()
		if req.Namespace == "" {
			req.Namespace = sf.project
		}
	case sf.as != "":
		who, err := tenancy.WithHubDefault(ctx, c, req.Namespace, access.Subject{User: sf.as, Groups: append(sf.asGroups, "system:authenticated")})
		if err != nil {
			return nil, err
		}
		req.Subject = who
	}
	return req, nil
}

func decide(ctx context.Context, c client.Client, req *access.Request) (bool, string, error) {
	if req.Subject.User == "" {
		ssar := &authzv1.SelfSubjectAccessReview{Spec: authzv1.SelfSubjectAccessReviewSpec{ResourceAttributes: &authzv1.ResourceAttributes{
			Namespace: req.Namespace, Verb: req.Verb, Group: req.Group, Resource: req.Resource, Name: req.Name}}}
		if err := c.Create(ctx, ssar); err != nil {
			return false, "", err
		}
		return ssar.Status.Allowed, ssar.Status.Reason, nil
	}
	d, err := access.Review{Client: c}.Decide(ctx, *req)
	return d.Allowed, d.Reason, err
}

// explain says why a use is not granted: whether the thing is privileged, and which projects hold it.
func explain(ctx context.Context, c client.Client, req *access.Request) (string, error) {
	var crs rbacv1.ClusterRoleList
	if err := c.List(ctx, &crs, client.MatchingLabels{roles.LabelManaged: "true"}); err != nil {
		return "", err
	}
	covering := map[string]bool{}
	var parts []string
	for _, cr := range crs.Items {
		for _, rule := range cr.Rules {
			if access.RuleAllows(rule, *req) {
				covering[cr.Name] = true
				if cr.Labels[roles.LabelPrivileged] == "true" && len(cr.Rules) == 1 {
					parts = append(parts, "not in "+roles.RoleDefinitionsStandard+" (privileged)")
				}
				break
			}
		}
	}
	var rbs rbacv1.RoleBindingList
	if err := c.List(ctx, &rbs, client.MatchingLabels{tenancy.LabelManaged: "true"}); err != nil {
		return "", err
	}
	held := map[string]bool{}
	for _, b := range rbs.Items {
		if !covering[b.RoleRef.Name] {
			continue
		}
		for _, s := range b.Subjects {
			if s.Kind == rbacv1.ServiceAccountKind && s.Name == "vela-project" && s.Namespace == b.Namespace {
				if m, err := tenancy.Lookup(ctx, c, b.Namespace); err == nil && m.IsProject() {
					held[m.Chain[len(m.Chain)-1].Name+"/"+b.Namespace] = true
				}
			}
		}
	}
	switch {
	case len(covering) == 0:
		parts = append(parts, "no role grants it")
	case len(held) == 0:
		parts = append(parts, "granted to no project")
	default:
		parts = append(parts, "granted to "+strings.Join(sortedSet(held), ", "))
	}
	return strings.Join(parts, "; "), nil
}

func sortedSet(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func newAccessCanICommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var sf subjectFlags
	cmd := &cobra.Command{
		Use:     "can-i <verb> <resource>/<name>",
		Short:   "Ask whether a project, a person or you may do something: yes or no, exit code 0 or 1.",
		Example: "  vela access can-i use componentdefinitions/vela-system.aws-rds --project payments/api",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			c, project := f.Client(), sf.project
			req, err := sf.request(ctx, c, args[0], args[1])
			var ok bool
			var reason, why string
			asked := strings.Join(args, " ") + " in " + project
			if err == nil {
				asked = req.String()
				ok, reason, err = decide(ctx, c, req)
			}
			if project != "" && apierrors.IsForbidden(err) {
				t, err := askAsMember(ctx, c, args[0], args[1], project)
				if err != nil {
					return err
				}
				if ok = t.allowed; ok {
					reason = t.why
				} else {
					why = t.why
				}
			} else if err != nil {
				return err
			} else if !ok && req.Verb == access.VerbUse {
				// Why is for somebody who may read the hub's roles. A project's member is told no, and nothing else.
				if why, err = explain(ctx, c, req); err != nil && !apierrors.IsForbidden(err) {
					return err
				}
			}
			switch {
			case sf.jsonOut:
				b, _ := json.Marshal(map[string]interface{}{"allowed": ok, "reason": reason, "explanation": why, "request": asked})
				streams.Info(string(b))
			case ok:
				streams.Info("yes")
			case why != "":
				streams.Info("no: " + why)
			default:
				streams.Info("no")
			}
			if !ok {
				cmd.SilenceErrors, cmd.SilenceUsage = true, true
				return ErrAccessRefused
			}
			return nil
		},
	}
	sf.add(cmd)
	return cmd
}

func newAccessWhyCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var sf subjectFlags
	cmd := &cobra.Command{
		Use:     "why <verb> <resource>/<name>",
		Short:   "Show the binding and role that decide a check, asking the API server and reading the bindings.",
		Example: "  vela access why use componentdefinitions/vela-system.webservice --project payments/api",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			c := f.Client()
			if sf.project == "" && sf.as == "" {
				return fmt.Errorf("why needs --project or --as")
			}
			project := sf.project
			req, err := sf.request(ctx, c, args[0], args[1])
			var api bool
			if err == nil {
				api, _, err = decide(ctx, c, req)
			}
			if project != "" && apierrors.IsForbidden(err) {
				t, err := askAsMember(ctx, c, args[0], args[1], project)
				switch {
				case err != nil:
					return err
				case sf.jsonOut:
					b, _ := json.Marshal(map[string]interface{}{"allowed": t.allowed, "role": t.role, "from": t.from, "explanation": t.why})
					streams.Info(string(b))
				case t.allowed:
					streams.Infof("yes: %s\n", t.why)
				default:
					streams.Infof("no: %s\n", t.why)
				}
				return nil
			}
			if err != nil {
				return err
			}
			local, err := access.Local{Reader: c}.Decide(ctx, *req)
			if err != nil {
				return err
			}
			if sf.jsonOut {
				b, _ := json.Marshal(map[string]interface{}{"allowed": api, "binding": local.Binding, "role": local.Role, "bindingsAgree": api == local.Allowed})
				streams.Info(string(b))
				return nil
			}
			switch {
			case api && local.Allowed:
				streams.Infof("yes: %s binds %s\n", local.Binding, local.Role)
			case api:
				streams.Info("yes, by the API server; no KubeVela binding grants it (another authoriser, or a binding outside the namespace)")
			default:
				why := ""
				if req.Verb == access.VerbUse {
					why, _ = explain(ctx, c, req)
				}
				if why == "" {
					why = "no binding grants it"
				}
				streams.Infof("no: %s\n", why)
			}
			if api != local.Allowed {
				streams.Infof("the bindings and the API server disagree: the API server says %v\n", api)
			}
			return nil
		},
	}
	sf.add(cmd)
	return cmd
}

// tierOf files a role under the tier vela access list shows it in.
func tierOf(role string) string {
	for _, t := range []struct{ prefix, tier string }{
		{"vela:definitions:", "definitions"}, {"vela:packages:", "packages"}, {"vela:crates:", "crates"},
		{"vela:operations:", "operations"}, {"vela:clusters:", "clusters"}, {"vela:tenant:", "clusters"},
		{"vela:envs:", "envs"}, {"vela:destinations:", "destinations"}, {"vela:projects:", "projects"}, {"vela:planes:", "planes"}, {"vela:templates:", "templates"},
		{"vela-project-", "people"},
	} {
		if strings.HasPrefix(role, t.prefix) {
			if strings.HasSuffix(role, ":operate") {
				return "operate"
			}
			return t.tier
		}
	}
	return "other"
}

func newAccessListCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var project, user, group, sa string
	var wildcards, jsonOut bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Show what a project holds by tier, what a person holds by project, or every wildcard holder.",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			c := f.Client()
			var out map[string][]string
			var err error
			switch {
			case wildcards:
				out, err = listWildcards(ctx, c)
			case project != "":
				if out, err = listProject(ctx, c, project); apierrors.IsForbidden(err) {
					out, err = listAsMember(ctx, c, project)
				}
			case user != "" || group != "" || sa != "":
				s := rbacv1.Subject{Kind: rbacv1.UserKind, Name: user}
				if group != "" {
					s = rbacv1.Subject{Kind: rbacv1.GroupKind, Name: group}
				} else if sa != "" {
					ns, n, _ := strings.Cut(sa, "/")
					s = rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Namespace: ns, Name: n}
				}
				out, err = listSubject(ctx, c, s)
			default:
				return fmt.Errorf("list needs --project, --user, --group, --serviceaccount or --wildcards")
			}
			if err != nil {
				return err
			}
			if jsonOut {
				b, _ := json.Marshal(out)
				streams.Info(string(b))
				return nil
			}
			for _, k := range sortedKeysOf(out) {
				streams.Infof("%s:\n", k)
				for _, v := range out[k] {
					streams.Infof("  %s\n", v)
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&project, "project", "", "A project's grants, people and destinations.")
	cmd.Flags().StringVar(&user, "user", "", "A person's project roles.")
	cmd.Flags().StringVar(&group, "group", "", "A group's project roles.")
	cmd.Flags().StringVar(&sa, "serviceaccount", "", "A ServiceAccount's project roles, <namespace>/<name>.")
	cmd.Flags().BoolVar(&wildcards, "wildcards", false, "Every subject holding use through a wildcard rule.")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Print JSON.")
	return cmd
}

func sortedKeysOf[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// projectNamespace is the hub namespace of a project named <tenant>/<project>, or ref itself.
func projectNamespace(ctx context.Context, c client.Client, ref string) (string, error) {
	if !strings.Contains(ref, "/") {
		return ref, nil
	}
	p, err := findProject(ctx, c, ref)
	if err != nil {
		return "", err
	}
	return tenancy.ProjectNamespace(p), nil
}

func listProject(ctx context.Context, c client.Client, project string) (map[string][]string, error) {
	project, err := projectNamespace(ctx, c, project)
	if err != nil {
		return nil, err
	}
	m, err := tenancy.Lookup(ctx, c, project)
	if err != nil {
		return nil, err
	}
	if !m.IsProject() {
		return nil, fmt.Errorf("%s is not a live project", project)
	}
	subj := m.Subject()
	out := map[string][]string{}
	add := func(tier, line string) {
		for _, x := range out[tier] {
			if x == line {
				return
			}
		}
		out[tier] = append(out[tier], line)
	}
	var rbs rbacv1.RoleBindingList
	if err := c.List(ctx, &rbs, client.InNamespace(project)); err != nil {
		return nil, err
	}
	for _, b := range rbs.Items {
		for _, s := range b.Subjects {
			if isProject(s, project) {
				add(tierOf(b.RoleRef.Name), b.RoleRef.Name)
			}
		}
	}
	if people := peopleIn(rbs.Items, project); len(people) > 0 {
		out["people"] = append(out["people"], people...)
	}
	var crbs rbacv1.ClusterRoleBindingList
	if err := c.List(ctx, &crbs); err != nil {
		return nil, err
	}
	for _, b := range crbs.Items {
		for _, s := range b.Subjects {
			if s.Kind == rbacv1.GroupKind && containsStr(subj.Groups, s.Name) && s.Name != "system:authenticated" && s.Name != access.DefaultGroup {
				add(tierOf(b.RoleRef.Name), b.RoleRef.Name+" (from "+strings.TrimPrefix(s.Name, "vela:tenant:")+")")
			}
			if s.Kind == rbacv1.GroupKind && s.Name == access.DefaultGroup && containsStr(subj.Groups, s.Name) {
				add(tierOf(b.RoleRef.Name), b.RoleRef.Name+" (hub default)")
			}
		}
	}
	for _, t := range m.Project.Status.Destinations {
		add("destinations now", t)
	}
	return out, nil
}

// isProject reports whether s is what the project in namespace acts as.
func isProject(s rbacv1.Subject, namespace string) bool {
	return s.Kind == rbacv1.ServiceAccountKind && s.Name == "vela-project" && s.Namespace == namespace
}

// projectPeople are who may do what in a project, for whoever may read its bindings.
func projectPeople(ctx context.Context, c client.Client, namespace string) ([]string, error) {
	var rbs rbacv1.RoleBindingList
	if err := c.List(ctx, &rbs, client.InNamespace(namespace)); err != nil {
		return nil, err
	}
	return peopleIn(rbs.Items, namespace), nil
}

func peopleIn(bindings []rbacv1.RoleBinding, namespace string) []string {
	people := map[string][]string{}
	for _, b := range bindings {
		tier := tierOf(b.RoleRef.Name)
		for _, s := range b.Subjects {
			if !isProject(s, namespace) && (tier == "people" || strings.HasPrefix(b.Name, "vela-ops:") || strings.HasPrefix(b.Name, "vela-operate:") || strings.HasPrefix(b.Name, "vela-role-") || strings.HasPrefix(b.Name, "vela-assume-")) {
				who := strings.ToLower(s.Kind) + " " + subjectName(s)
				people[who] = append(people[who], shortRole(b.RoleRef.Name))
			}
		}
	}
	out := make([]string, 0, len(people))
	for who, rs := range people {
		out = append(out, who+": "+strings.Join(foldImpacts(rs), ", "))
	}
	sort.Strings(out)
	return out
}

// foldImpacts writes a level's impact roles as one entry, "invoke module:postgres (safe, disruptive)".
func foldImpacts(rs []string) []string {
	impacts := map[string][]string{}
	var out []string
	for _, r := range rs {
		if level, i, ok := strings.Cut(r, ":impact:"); ok {
			if impacts[level] == nil {
				out = append(out, level)
			}
			impacts[level] = append(impacts[level], i)
			continue
		}
		out = append(out, r)
	}
	for n, r := range out {
		if is := impacts[r]; is != nil {
			sort.Slice(is, func(a, b int) bool {
				return roles.ImpactRank(corev1alpha1.OperationImpact(is[a])) < roles.ImpactRank(corev1alpha1.OperationImpact(is[b]))
			})
			out[n] = r + " (" + strings.Join(is, ", ") + ")"
		}
	}
	sort.Strings(out)
	return out
}

// shortRole names a role as vela access list shows it beside a person.
func shortRole(r string) string {
	switch {
	case strings.HasPrefix(r, tenancy.RoleProjectPrefix):
		return strings.TrimPrefix(r, tenancy.RoleProjectPrefix)
	case strings.HasPrefix(r, "vela-assume-"):
		return "may assume " + strings.TrimPrefix(r, "vela-assume-")
	case r == roles.RoleOperationsApprove:
		return "approve all"
	case r == roles.RoleOperationsSkip:
		return "skip all"
	case roles.Approves(r):
		return "approve " + strings.TrimPrefix(r, roles.RoleOperationsApprove+":")
	case strings.HasPrefix(r, "vela:operations:"):
		return "invoke " + strings.TrimPrefix(r, "vela:operations:")
	case strings.HasPrefix(r, "vela:clusters:") && strings.HasSuffix(r, ":operate"):
		return "operate " + strings.TrimSuffix(strings.TrimPrefix(r, "vela:clusters:"), ":operate")
	}
	return r
}

func subjectName(s rbacv1.Subject) string {
	if s.Kind == rbacv1.ServiceAccountKind {
		return s.Namespace + "/" + s.Name
	}
	return s.Name
}

func containsStr(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func listSubject(ctx context.Context, c client.Client, want rbacv1.Subject) (map[string][]string, error) {
	var rbs rbacv1.RoleBindingList
	if err := c.List(ctx, &rbs, client.MatchingLabels{tenancy.LabelManaged: "true"}); err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for _, b := range rbs.Items {
		for _, s := range b.Subjects {
			if s.Kind == want.Kind && s.Name == want.Name && (want.Kind != rbacv1.ServiceAccountKind || s.Namespace == want.Namespace) &&
				strings.HasPrefix(b.RoleRef.Name, tenancy.RoleProjectPrefix) {
				out[b.Namespace] = append(out[b.Namespace], strings.TrimPrefix(b.RoleRef.Name, tenancy.RoleProjectPrefix))
			}
		}
	}
	var ars accessv1alpha1.AccessRoleList
	if err := c.List(ctx, &ars); err == nil {
		for _, r := range ars.Items {
			for _, s := range r.Spec.AssumableBy {
				if s.Kind == want.Kind && s.Name == want.Name {
					out[r.Namespace] = append(out[r.Namespace], "may assume "+r.Name)
				}
			}
		}
	}
	return out, nil
}

func listWildcards(ctx context.Context, c client.Client) (map[string][]string, error) {
	ws, err := roles.WildcardHolders(ctx, c)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for _, w := range ws {
		out[w.Role] = w.Holders
	}
	return out, nil
}

func newAccessRolesCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var module, pkg, set string
	cmd := &cobra.Command{
		Use:     "roles",
		Short:   "List the generated roles there are to grant.",
		Example: "  vela access roles --module aws",
		RunE: func(cmd *cobra.Command, args []string) error {
			var crs rbacv1.ClusterRoleList
			if err := f.Client().List(cmd.Context(), &crs, client.MatchingLabels{roles.LabelManaged: "true"}); err != nil {
				return err
			}
			var rows [][]string
			for _, cr := range crs.Items {
				n := cr.Name
				switch {
				case module != "" && cr.Labels[roles.LabelModule] != module && cr.Labels[roles.LabelOperationModule] != module && !strings.Contains(n, ":module:"+module):
					continue
				case pkg != "" && !strings.HasPrefix(n, "vela:packages:"+roles.PackageRoleSegment(pkg)+":"):
					continue
				case set != "" && !strings.Contains(n, "set:"+set):
					continue
				}
				holds := ruleSummary(cr.Rules)
				if cr.AggregationRule != nil {
					var sel []string
					for _, s := range cr.AggregationRule.ClusterRoleSelectors {
						sel = append(sel, metav1.FormatLabelSelector(&s))
					}
					holds = "level: " + strings.Join(sel, " | ")
				}
				rows = append(rows, []string{n, holds})
				// A function's own role is written once something names it, so it is listed from the package's.
				if pkg != "" && n == "vela:packages:"+roles.PackageRoleSegment(pkg)+":all" {
					for _, r := range cr.Rules {
						for _, fn := range r.ResourceNames {
							if name, ok := strings.CutPrefix(fn, pkg+"."); ok {
								rows = append(rows, []string{roles.FunctionRole(pkg, name), "use " + fn})
							}
						}
					}
				}
			}
			sort.Slice(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })
			last := ""
			for _, r := range rows {
				if r[0] == last {
					continue
				}
				last = r[0]
				streams.Infof("%-60s %s\n", r[0], r[1])
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&module, "module", "", "Roles of one module (crate).")
	cmd.Flags().StringVar(&pkg, "package", "", "The role of one package, <namespace>/<name>.")
	cmd.Flags().StringVar(&set, "set", "", "The roles of one cluster set.")
	return cmd
}

func ruleSummary(rules []rbacv1.PolicyRule) string {
	var out []string
	for _, r := range rules {
		names := "*"
		if len(r.ResourceNames) > 0 {
			names = strings.Join(r.ResourceNames, ",")
			if len(names) > 60 {
				names = fmt.Sprintf("%d names", len(r.ResourceNames))
			}
		}
		out = append(out, strings.Join(r.Verbs, ",")+" "+strings.Join(r.Resources, ",")+"/"+names)
	}
	return strings.Join(out, "; ")
}

func newAccessSessionsCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var role, user, namespace string
	cmd := &cobra.Command{
		Use:   "sessions",
		Short: "List open sessions; sessions end <project>/<session> revokes one.",
		RunE: func(cmd *cobra.Command, args []string) error {
			var list accessv1alpha1.AccessSessionList
			opts := []client.ListOption{}
			if namespace != "" {
				opts = append(opts, client.InNamespace(namespace))
			}
			if err := f.Client().List(cmd.Context(), &list, opts...); err != nil {
				return err
			}
			streams.Infof("%-16s %-24s %-12s %-14s %-8s %-21s %s\n", "PROJECT", "SESSION", "ROLE", "USER", "PHASE", "EXPIRES", "REASON")
			for _, s := range list.Items {
				u := s.Annotations[sessions.AnnotationUser]
				if (role != "" && s.Spec.Role != role) || (user != "" && u != user) || s.Status.Phase != accessv1alpha1.SessionOpen {
					continue
				}
				exp := ""
				if s.Status.ExpiresAt != nil {
					exp = s.Status.ExpiresAt.UTC().Format("2006-01-02T15:04:05Z")
				}
				streams.Infof("%-16s %-24s %-12s %-14s %-8s %-21s %s\n", s.Namespace, s.Name, s.Spec.Role, u, s.Status.Phase, exp, s.Spec.Reason)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&role, "role", "", "Only sessions of this role.")
	cmd.Flags().StringVar(&user, "user", "", "Only sessions this user asked for.")
	cmd.Flags().StringVarP(&namespace, "namespace", "n", "", "Only sessions in this project.")
	cmd.AddCommand(&cobra.Command{
		Use:   "end <project>/<session>",
		Short: "Revoke a session: its token stops working within seconds.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ns, n, ok := strings.Cut(args[0], "/")
			if !ok {
				return fmt.Errorf("a session is <project>/<session>")
			}
			if err := endSession(cmd.Context(), f.Client(), ns, n); err != nil {
				return err
			}
			streams.Infof("Session %s/%s ended.\n", ns, n)
			return nil
		},
	})
	return cmd
}

// clientFactory is the part of velacmd.Factory the access commands use.
type clientFactory interface {
	Client() client.Client
}

// requestKey is a session waiting for an answer, as the approve and deny commands name it.
func requestKey(arg string) (client.ObjectKey, error) {
	ns, n, ok := strings.Cut(arg, "/")
	if !ok || ns == "" || n == "" {
		return client.ObjectKey{}, fmt.Errorf("a request is <project>/<session>, not %q", arg)
	}
	return client.ObjectKey{Namespace: ns, Name: n}, nil
}

func newAccessRequestsCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var namespace string
	cmd := &cobra.Command{
		Use:   "requests",
		Short: "List sessions waiting for you to approve: vela access approve or deny <project>/<session>.",
		RunE: func(cmd *cobra.Command, args []string) error {
			c := f.Client()
			var list accessv1alpha1.AccessSessionList
			opts := []client.ListOption{}
			if namespace != "" {
				opts = append(opts, client.InNamespace(namespace))
			}
			if err := c.List(cmd.Context(), &list, opts...); err != nil {
				return err
			}
			streams.Infof("%-16s %-24s %-12s %-14s %-10s %s\n", "PROJECT", "SESSION", "ROLE", "USER", "ASKS", "REASON")
			for _, s := range list.Items {
				if s.Status.Phase != accessv1alpha1.SessionPending {
					continue
				}
				verb, asks := access.VerbApprove, "approval"
				if s.Spec.Exemption {
					verb, asks = access.VerbExempt, "exemption"
				}
				review := &authzv1.SelfSubjectAccessReview{Spec: authzv1.SelfSubjectAccessReviewSpec{ResourceAttributes: &authzv1.ResourceAttributes{
					Namespace: s.Namespace, Verb: verb, Group: "access.oam.dev", Resource: "roles", Name: s.Spec.Role}}}
				if err := c.Create(cmd.Context(), review); err != nil || !review.Status.Allowed {
					continue
				}
				streams.Infof("%-16s %-24s %-12s %-14s %-10s %s\n", s.Namespace, s.Name, s.Spec.Role, s.Annotations[sessions.AnnotationUser], asks, s.Spec.Reason)
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&namespace, "namespace", "n", "", "Only requests in this project.")
	return cmd
}

func newAccessDecideCommand(f clientFactory, streams util.IOStreams, d accessv1alpha1.Decision) *cobra.Command {
	verb := strings.ToLower(string(d))
	return &cobra.Command{
		Use:   verb + " <project>/<session>",
		Short: string(d) + " a session waiting for approval; a requester never answers their own.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key, err := requestKey(args[0])
			if err != nil {
				return err
			}
			c := f.Client()
			who := &authnv1.SelfSubjectReview{}
			if err := c.Create(cmd.Context(), who); err != nil {
				return fmt.Errorf("asking the API server who you are: %w", err)
			}
			s := &accessv1alpha1.AccessSession{}
			if err := c.Get(cmd.Context(), key, s); err != nil {
				return err
			}
			if err := answerable(who.Status.UserInfo.Username, s); err != nil {
				return err
			}
			may := access.VerbApprove
			if s.Spec.Exemption {
				may = access.VerbExempt
			}
			review := &authzv1.SelfSubjectAccessReview{Spec: authzv1.SelfSubjectAccessReviewSpec{ResourceAttributes: &authzv1.ResourceAttributes{
				Namespace: s.Namespace, Verb: may, Group: "access.oam.dev", Resource: "roles", Name: s.Spec.Role}}}
			if err := c.Create(cmd.Context(), review); err != nil {
				return err
			}
			if !review.Status.Allowed {
				what := "approve " + s.Spec.Role
				if s.Spec.Exemption {
					what = "approve an exemption from " + s.Spec.Role + "'s limits"
				}
				return fmt.Errorf("you may not %s in %s", what, s.Namespace)
			}
			a := &accessv1alpha1.AccessApproval{ObjectMeta: metav1.ObjectMeta{Namespace: key.Namespace, GenerateName: key.Name + "-" + verb + "-",
				Annotations: sessions.Requester(who.Status.UserInfo)},
				Spec: accessv1alpha1.AccessApprovalSpec{Session: key.Name, Decision: d}}
			if err := c.Create(cmd.Context(), a); err != nil {
				return err
			}
			streams.Infof("%s %s/%s.\n", map[accessv1alpha1.Decision]string{accessv1alpha1.DecisionApprove: "Approved", accessv1alpha1.DecisionDeny: "Denied"}[d], key.Namespace, key.Name)
			return nil
		},
	}
}

// answerable refuses a session that is not waiting for approval, or that me asked for: a requester never answers
// their own. The hub refuses both too; this says so before anything is written.
func answerable(me string, s *accessv1alpha1.AccessSession) error {
	if s.Status.Phase != accessv1alpha1.SessionPending {
		return fmt.Errorf("session %s/%s is %s, not waiting for approval", s.Namespace, s.Name, s.Status.Phase)
	}
	if s.Annotations[sessions.AnnotationUser] == me {
		return fmt.Errorf("session %s/%s is your own: someone else answers it", s.Namespace, s.Name)
	}
	return nil
}
