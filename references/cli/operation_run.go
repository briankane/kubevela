/*
 Copyright 2026. The KubeVela Authors.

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
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	"helm.sh/helm/v3/pkg/strvals"
	authzv1 "k8s.io/api/authorization/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/assume"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	viewspkg "github.com/oam-dev/kubevela/pkg/apiserver/views"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

func addOperationTargetFlags(cmd *cobra.Command) {
	cmd.Flags().StringP(App, "a", "", "the Application to run against, or that the component is in")
	cmd.Flags().StringP(FlagComponent, "C", "", "the component to run against, by its name in the Application")
}

// operationTarget is what --app and --component name, or nil for neither.
func operationTarget(cmd *cobra.Command) (*v2alpha1.OperationTarget, error) {
	app, err := cmd.Flags().GetString(App)
	if err != nil {
		return nil, err
	}
	component, err := cmd.Flags().GetString(FlagComponent)
	if err != nil {
		return nil, err
	}
	// One given empty, as from an unset variable, would otherwise run against something else.
	for flag, value := range map[string]string{App: app, FlagComponent: component} {
		if cmd.Flags().Changed(flag) && value == "" {
			return nil, fmt.Errorf("--%s must not be empty", flag)
		}
	}
	switch {
	case component != "" && app == "":
		return nil, fmt.Errorf("--component %s needs --app, the Application it is in", component)
	case component != "":
		return &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: app, Name: component}, nil
	case app != "":
		return &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: app}, nil
	}
	return nil, nil
}

// checkOperationTarget says which flags a template that attaches so takes when target is not what they give.
func checkOperationTarget(template string, attach *v2alpha1.OperationAttach, target *v2alpha1.OperationTarget) error {
	scope := opoperation.Scope(attach)
	if opoperation.CheckTargetKind(scope, target) == nil {
		return nil
	}
	switch scope {
	case v2alpha1.OperationAttachScopeApplication:
		return fmt.Errorf("%s runs against an Application: name it with --app, without --component", template)
	case v2alpha1.OperationAttachScopeTenant:
		return fmt.Errorf("%s is not run by hand: KubeVela runs it when a Tenant is removed or its blueprint upgraded", template)
	case v2alpha1.OperationAttachScopeProject:
		return fmt.Errorf("%s is not run by hand: KubeVela runs it when a Project is removed", template)
	case v2alpha1.OperationAttachScopeAddon:
		return fmt.Errorf("%s is not run by hand: KubeVela runs it when its addon is removed or upgraded", template)
	case v2alpha1.OperationAttachScopeCluster:
		if attach.Hook != nil {
			return fmt.Errorf("%s is not run by hand: KubeVela runs it when a cluster is deleted or its blueprint upgraded", template)
		}
		return fmt.Errorf("%s runs against one cluster: name it with --%s", template, FlagClusterTarget)
	case v2alpha1.OperationAttachScopeNone:
		return fmt.Errorf("%s runs against nothing in particular: leave out --app and --component", template)
	default:
		return fmt.Errorf("%s runs against a component: name it with --app and --component", template)
	}
}

// offeredOperations are the templates the person may invoke in ns: as the hub's view answers, or on a hub without it, as
// reading the templates and asking about each does.
func offeredOperations(ctx context.Context, c common.Args, k8sClient client.Client, ns string) ([]views.OperationTemplate, error) {
	dc, err := openViews(c)
	if err == nil {
		list, err := dc.Resource(viewsGroupVersion.WithResource("operationtemplates")).Namespace(ns).List(ctx, metav1.ListOptions{})
		switch {
		case kerrors.IsForbidden(err):
			return nil, noRoleIn(ns, err)
		case err == nil:
			out := make([]views.OperationTemplate, len(list.Items))
			for i := range list.Items {
				if err := runtime.DefaultUnstructuredConverter.FromUnstructured(list.Items[i].Object, &out[i]); err != nil {
					return nil, err
				}
			}
			return out, nil
		case !kerrors.IsNotFound(err):
			return nil, err
		}
	} else if !errors.Is(err, errViewsNotServed) {
		return nil, err
	}
	found, err := opoperation.Offered(ctx, k8sClient, ns, func(t *v2alpha1.OperationTemplate) (bool, error) {
		ssar := &authzv1.SelfSubjectAccessReview{Spec: authzv1.SelfSubjectAccessReviewSpec{ResourceAttributes: &authzv1.ResourceAttributes{
			Namespace: ns, Verb: access.VerbInvoke, Group: v2alpha1.Group, Resource: "operationtemplates", Name: access.QualifiedName(t.Namespace, t.Name)}}}
		err := k8sClient.Create(ctx, ssar)
		return ssar.Status.Allowed, err
	})
	if err != nil {
		return nil, errors.Wrap(err, "list operation templates")
	}
	out := make([]views.OperationTemplate, 0, len(found))
	for i := range found {
		t, err := viewspkg.OperationTemplate(&found[i], ns)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, nil
}

func operationAttach(t *views.OperationTemplate) (*v2alpha1.OperationAttach, error) {
	attach := &v2alpha1.OperationAttach{}
	if t.Spec.Attach == nil {
		return attach, nil
	}
	return attach, errors.Wrapf(json.Unmarshal(t.Spec.Attach.Raw, attach), "read what %s attaches to", t.Name)
}

// attaching are those of offered that run against target, which is in app, or against nothing for no target.
func attaching(offered []views.OperationTemplate, app *v1beta1.Application, target *v2alpha1.OperationTarget) ([]views.OperationTemplate, error) {
	if target != nil && target.Kind == v2alpha1.OperationTargetComponent {
		if _, err := opoperation.MatchComponent(app.Name, app.Spec.Components, target.Name, &v2alpha1.OperationAttach{}); err != nil {
			return nil, err
		}
	}
	var out []views.OperationTemplate
	for i := range offered {
		attach, err := operationAttach(&offered[i])
		if err != nil {
			return nil, err
		}
		if opoperation.CheckTargetKind(opoperation.Scope(attach), target) != nil {
			continue
		}
		if target != nil {
			if target.Kind == v2alpha1.OperationTargetComponent {
				_, err = opoperation.MatchComponent(app.Name, app.Spec.Components, target.Name, attach)
			} else {
				err = opoperation.MatchesApplication(app, attach)
			}
			if err != nil {
				continue
			}
		}
		out = append(out, offered[i])
	}
	return out, nil
}

// operationParameterNames are what to tell of parameters before a run: their names, and which it can't do without.
func operationParameterNames(parameters []views.OperationParameter) string {
	if len(parameters) == 0 {
		return "(none)"
	}
	names := make([]string, len(parameters))
	for i, p := range parameters {
		if names[i] = p.Name; p.Required {
			names[i] += " (required)"
		}
	}
	return strings.Join(names, ", ")
}

// NewOperationListCommand creates the `vela operation list` command.
func NewOperationListCommand(c common.Args, _ cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List the operations you may run.",
		Long: "List the operations you may run against an Application (--app), against one of its components (--app with " +
			"--component), on a cluster, a pool or shared infrastructure (--cluster-target, --pool, --shared), or, with none of " +
			"them, those that run against nothing in particular.",
		Example: "vela op list --app payments --component payments-db\nvela op list --app payments\nvela op list --pool web\nvela op list",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := context.Background()
			at, err := operationPlace(cmd)
			if err != nil {
				return err
			}
			target, err := operationTarget(cmd)
			if err != nil {
				return err
			}
			ns, err := operationNamespaceAt(cmd, c, at)
			if err != nil {
				return err
			}
			k8sClient, err := c.GetClient()
			if err != nil {
				return errors.Wrap(err, "failed to get k8s client")
			}
			if at != nil {
				if at, err = fleet.FindPlace(ctx, k8sClient, at.Kind, ns, at.Name); err != nil {
					return fleetError(err)
				}
			}
			app := &v1beta1.Application{}
			if target != nil {
				if err := k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: target.ApplicationName()}, app); err != nil {
					return errors.Wrapf(err, "get application %q", target.ApplicationName())
				}
			}
			offered, err := offeredOperations(ctx, c, k8sClient, ns)
			if err != nil {
				return err
			}
			on := against(target)
			if at != nil {
				on = fmt.Sprintf(" on %s %s", at.Kind, at.Name)
				offered, err = (&operationRunner{from: c, hub: k8sClient}).onPlace(ctx, offered, at)
			} else {
				offered, err = attaching(offered, app, target)
			}
			if err != nil {
				return err
			}
			if len(offered) == 0 {
				cmd.Printf("There is no operation you may run in %s%s.\n", ns, on)
				return nil
			}
			table := newUITable()
			table.AddRow("NAME", "DESCRIPTION", "PARAMETERS")
			for _, t := range offered {
				table.AddRow(t.Spec.Name, t.Spec.Description, operationParameterNames(t.Spec.Parameters))
			}
			cmd.Println(table)
			return nil
		},
	}
	addOperationTargetFlags(cmd)
	addOperationPlaceFlags(cmd)
	addNamespaceAndEnvArg(cmd)
	return cmd
}

func against(target *v2alpha1.OperationTarget) string {
	if target == nil {
		return " without a target: --app and --component list those for one"
	}
	return fmt.Sprintf(" against %s %s", target.Kind, target.Name)
}

// clusterLabels are the labels of the clusters in question, by name: of every joined one, or for someone who may not list
// them, of those the project in ns deploys to. some is that they are only those the platform shows.
func clusterLabels(ctx context.Context, c common.Args, k8sClient client.Client, ns string) (of map[string]labels.Set, some bool, err error) {
	out := map[string]labels.Set{}
	known, err := multicluster.ListVirtualClusters(ctx, k8sClient)
	if err == nil {
		for _, vc := range known {
			out[vc.Name] = vc.Labels
		}
		return out, false, nil
	}
	refused := errors.Wrap(err, "list clusters")
	if !kerrors.IsForbidden(err) {
		return nil, false, refused
	}
	dc, err := openViews(c)
	if err != nil {
		return nil, false, viewOr(refused, err)
	}
	list, err := dc.Resource(viewsGroupVersion.WithResource("destinations")).Namespace(ns).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, false, err
	}
	for i := range list.Items {
		var d views.Destination
		if err := runtime.DefaultUnstructuredConverter.FromUnstructured(list.Items[i].Object, &d); err != nil {
			return nil, false, err
		}
		out[d.Spec.Cluster] = d.Spec.Labels
	}
	return out, true, nil
}

// unseen is a label selector asks about that no cluster in known has, or "".
func unseen(selector labels.Selector, known map[string]labels.Set) string {
	asked, _ := selector.Requirements()
	for _, r := range asked {
		if !slices.ContainsFunc(slices.Collect(maps.Values(known)), func(l labels.Set) bool { return l.Has(r.Key()) }) {
			return r.Key()
		}
	}
	return ""
}

// resolveOperationClusters are the clusters --clusters asks for: the names in it, or, when it is a label selector, those
// that match it and target is in. skipped match it, and target is not in them. None are returned when given is empty, for
// KubeVela to run wherever target is.
func resolveOperationClusters(ctx context.Context, c common.Args, k8sClient client.Client, ns, given string, target *v2alpha1.OperationTarget) (clusters, skipped []string, err error) {
	if given == "" {
		return nil, nil, nil
	}
	// A cluster's name cannot hold a "=".
	if !strings.Contains(given, "=") {
		for _, name := range strings.Split(given, ",") {
			if name = strings.TrimSpace(name); name == "" {
				return nil, nil, fmt.Errorf("--clusters takes names split by commas, or a label selector, got %q", given)
			}
			if !slices.Contains(clusters, name) {
				clusters = append(clusters, name)
			}
		}
		return clusters, nil, nil
	}
	selector, err := labels.Parse(given)
	if err != nil {
		return nil, nil, errors.Wrap(err, "--clusters")
	}
	known, some, err := clusterLabels(ctx, c, k8sClient, ns)
	if err != nil {
		return nil, nil, err
	}
	// A cluster with a label they are not shown would pass for one without it.
	if key := unseen(selector, known); some && key != "" {
		return nil, nil, fmt.Errorf("--clusters %s: none of the clusters %s deploys to has a label %s that you may see; give the clusters' names instead", given, ns, key)
	}
	for name, l := range known {
		if selector.Matches(l) {
			clusters = append(clusters, name)
		}
	}
	slices.Sort(clusters)
	if len(clusters) == 0 {
		return nil, nil, fmt.Errorf("no cluster matches --clusters %s", given)
	}
	if target == nil {
		return clusters, nil, nil
	}
	app := &v1beta1.Application{}
	if err := k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: target.ApplicationName()}, app); err != nil {
		return nil, nil, errors.Wrapf(err, "get application %q", target.ApplicationName())
	}
	placements, err := opoperation.Placements(ctx, k8sClient, app, target)
	if err != nil {
		return nil, nil, err
	}
	in := opoperation.ClusterNames(placements)
	there := func(c string) bool { return slices.Contains(in, c) }
	for _, c := range clusters {
		if !there(c) {
			skipped = append(skipped, c)
		}
	}
	if clusters = slices.DeleteFunc(clusters, func(c string) bool { return !there(c) }); len(clusters) == 0 {
		return nil, nil, fmt.Errorf("%s %s is in none of the clusters --clusters %s matches (%s)", target.Kind, target.Name, given, strings.Join(skipped, ", "))
	}
	return clusters, skipped, nil
}

// operationParameters are the values in the YAML file at path, if there is one, with those of given, each key=value as
// Helm's --set takes them, over them.
func operationParameters(path string, given []string) (*runtime.RawExtension, error) {
	values := map[string]interface{}{}
	if path != "" {
		b, err := os.ReadFile(filepath.Clean(path))
		if err != nil {
			return nil, err
		}
		if err := yaml.Unmarshal(b, &values); err != nil {
			return nil, errors.Wrapf(err, "read the parameters in %s", path)
		}
	}
	for _, p := range given {
		if !strings.Contains(p, "=") {
			return nil, fmt.Errorf("--%s takes key=value, got %q", FlagParam, p)
		}
		if err := strvals.ParseInto(p, values); err != nil {
			return nil, errors.Wrapf(err, "--%s %s", FlagParam, p)
		}
	}
	if len(values) == 0 {
		return nil, nil
	}
	raw, err := json.Marshal(values)
	return &runtime.RawExtension{Raw: raw}, err
}

func operationRetention(cmd *cobra.Command) (*v2alpha1.OperationRetention, error) {
	ttl, err := cmd.Flags().GetDuration("ttl")
	if err != nil {
		return nil, err
	}
	onFailure, err := cmd.Flags().GetString("on-failure")
	if err != nil {
		return nil, err
	}
	keep := &v2alpha1.OperationRetention{OnFailure: v2alpha1.OperationFailureRetention(onFailure)}
	switch keep.OnFailure {
	case "", v2alpha1.OperationFailureRetain, v2alpha1.OperationFailureDelete:
	default:
		return nil, fmt.Errorf("--on-failure is %s or %s, got %q", v2alpha1.OperationFailureRetain, v2alpha1.OperationFailureDelete, onFailure)
	}
	if cmd.Flags().Changed("ttl") {
		if ttl < 0 || ttl%time.Second != 0 || ttl/time.Second > math.MaxInt32 {
			return nil, fmt.Errorf("--ttl is a whole number of seconds, no more than %d of them, got %s", math.MaxInt32, ttl)
		}
		seconds := int32(ttl / time.Second) //nolint:gosec // checked above
		keep.TTLSecondsAfterFinished = &seconds
	}
	if keep.TTLSecondsAfterFinished == nil && keep.OnFailure == "" {
		return nil, nil
	}
	return keep, nil
}

func addOperationRunFlags(cmd *cobra.Command) {
	addOperationTargetFlags(cmd)
	addOperationPlaceFlags(cmd)
	cmd.Flags().String(FlagClusters, "", "the clusters to run in, as names split by commas or a label selector such as region=eu; everywhere the target is when left out")
	cmd.Flags().StringArray(FlagParam, nil, "a parameter as key=value, may be repeated; keys may be nested, as in a.b=1")
	cmd.Flags().StringArray("params", nil, "the same as --"+FlagParam)
	cmd.Flags().Lookup("params").Hidden = true
	cmd.Flags().StringP("file", "f", "", "a YAML file of parameters; --"+FlagParam+" goes over what it says")
	cmd.Flags().Duration("ttl", 0, "how long to keep the Operation once it is finished, such as 24h; 0 keeps it")
	cmd.Flags().String("on-failure", "", "what --ttl does to an Operation that did not succeed: Retain or Delete")
	addNamespaceAndEnvArg(cmd)
}

// operationToRun is the Operation the flags of `run` and `render` ask for, what it takes to make it, and the clusters asked
// for that it does not run in.
func (r *operationRunner) operationToRun(ctx context.Context) (op *v2alpha1.Operation, needs []assume.Need, skipped []skippedCluster, err error) {
	fail := func(err error) (*v2alpha1.Operation, []assume.Need, []skippedCluster, error) {
		return nil, nil, nil, err
	}
	cmd := r.cmd
	place, err := operationPlace(cmd)
	if err != nil {
		return fail(err)
	}
	target, err := operationTarget(cmd)
	if err != nil {
		return fail(err)
	}
	ns, err := operationNamespaceAt(cmd, r.from, place)
	if err != nil {
		return fail(err)
	}
	given, err := cmd.Flags().GetStringArray(FlagParam)
	if err != nil {
		return fail(err)
	}
	more, err := cmd.Flags().GetStringArray("params")
	if err != nil {
		return fail(err)
	}
	file, err := cmd.Flags().GetString("file")
	if err != nil {
		return fail(err)
	}
	if (file != "" || len(given)+len(more) > 0) && len(r.values.Sets)+len(r.values.Files) > 0 {
		return fail(ui.Usagef("give parameters with --set and --values, or with --%s and -f, not with both", FlagParam))
	}
	parameters, err := operationParameters(file, append(given, more...))
	if err != nil {
		return fail(err)
	}
	retention, err := operationRetention(cmd)
	if err != nil {
		return fail(err)
	}
	in, err := cmd.Flags().GetString(FlagClusters)
	if err != nil {
		return fail(err)
	}
	if cmd.Flags().Changed(FlagClusters) && in == "" {
		return fail(fmt.Errorf("--%s must not be empty", FlagClusters))
	}
	if place != nil {
		if place, err = r.place(ctx, place, ns); err != nil {
			return fail(err)
		}
	}
	offered, err := r.offered(ctx, ns)
	if err != nil {
		return fail(err)
	}
	template, err := r.pickTemplate(ctx, offered, func(all []views.OperationTemplate) ([]views.OperationTemplate, error) {
		if place != nil {
			return r.onPlace(ctx, all, place)
		}
		app := &v1beta1.Application{}
		if target != nil {
			if err := r.hub.Get(ctx, client.ObjectKey{Namespace: ns, Name: target.ApplicationName()}, app); err != nil {
				return nil, errors.Wrapf(err, "get application %q", target.ApplicationName())
			}
		}
		return attaching(all, app, target)
	})
	if err != nil {
		return fail(err)
	}
	// Admission says why one that is not offered can't be run.
	var attach *v2alpha1.OperationAttach
	home, impact := types.DefaultKubeVelaNS, ""
	if i := slices.IndexFunc(offered, func(t views.OperationTemplate) bool {
		return naming.DefinitionNameOf(t.Spec.Name) == naming.DefinitionNameOf(template)
	}); i >= 0 {
		home, impact = offered[i].Spec.Home, offered[i].Spec.Impact
		if attach, err = operationAttach(&offered[i]); err != nil {
			return fail(err)
		}
	} else if of, err := opoperation.FindTemplate(ctx, r.hub, ns, template); err == nil {
		if home = of.Namespace; place != nil {
			attach = &of.Spec.Attach
		}
	}
	if attach != nil && place != nil {
		err = checkOperationPlace(template, attach, place)
	} else if attach != nil {
		err = checkOperationTarget(template, attach, target)
	}
	if err != nil {
		return fail(err)
	}
	op = &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: ns},
		Spec: v2alpha1.OperationSpec{Template: template, Target: target, Parameters: parameters, Retention: retention}}
	called := target
	if place != nil {
		called, op.Labels = &v2alpha1.OperationTarget{Name: place.Name}, place.OperationLabels()
		op.Spec.Clusters, skipped, err = r.placeClusters(ctx, place, attach, in)
		if attach != nil && fleet.OfCluster(attach) {
			op.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: place.Name}
		}
	} else {
		var not []string
		op.Spec.Clusters, not, err = resolveOperationClusters(ctx, r.from, r.hub, ns, in, target)
		for _, c := range not {
			skipped = append(skipped, skippedCluster{c, strings.ToLower(string(target.Kind)) + " not dispatched there"})
		}
	}
	if err != nil {
		return fail(err)
	}
	op.Name = opoperation.RunName(template, called, time.Now(), fmt.Sprintf("%04x", rand.Intn(1<<16)))
	needs = operationNeeds(op, home, impact)
	if err := r.fillOperation(ctx, op, needs); err != nil {
		return fail(err)
	}
	return op, needs, skipped, nil
}

// NewOperationRunCommand creates the `vela operation run` command.
func NewOperationRunCommand(c common.Args, streams cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run [template]",
		Short: "Run an operation, and wait for it to finish.",
		Long: "Create an Operation from a template and wait for it to finish. It runs against an Application (--app), one of its " +
			"components (--app with --component) or nothing in particular, whichever the template is for, in every cluster its " +
			"target is in unless --clusters says otherwise. It can also run on a cluster itself (--cluster-target), on the clusters " +
			"of a pool (--pool), or for shared infrastructure (--shared). Interrupting the wait leaves it running.",
		Example: "vela op run s3-backup --app payments --component payments-db --set retentionDays=90\n" +
			"vela op run s3-backup --app payments --component payments-db --values dr-params.yaml\n" +
			"vela op run s3-backup --app payments --component payments-db --clusters region=eu --ttl 24h\n" +
			"vela op run restart-dns --cluster-target data-eu\n" +
			"vela op run collect-diagnostics --pool web --clusters region=eu",
	}
	addOperationRunFlags(cmd)
	return running(cmd, c, streams, func(ctx context.Context, r *operationRunner) error {
		op, needs, skipped, err := r.operationToRun(ctx)
		if err != nil {
			return err
		}
		if err := r.create(ctx, op, needs); err != nil {
			return operationRefused(err, "create operation")
		}
		printOperationCreated(cmd, op, skipped)
		r.repeat()
		return followOperation(ctx, cmd, r.hub, op)
	})
}

func printOperationCreated(cmd *cobra.Command, op *v2alpha1.Operation, skipped []skippedCluster) {
	cmd.Printf("created operation %s\n", op.Name)
	table := newUITable()
	for _, cluster := range op.Spec.Clusters {
		table.AddRow("  "+cluster, "pending")
	}
	if len(op.Spec.Clusters) > 0 {
		cmd.Println(table)
	}
	if len(skipped) > 0 {
		cmd.Println("skipped")
		table = newUITable()
		for _, s := range skipped {
			table.AddRow("  "+s.name, s.why)
		}
		cmd.Println(table)
	}
}

// NewOperationRenderCommand creates the `vela operation render` command.
func NewOperationRenderCommand(c common.Args, streams cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "render [template]",
		Short: "Print the Operation a run would create, without running it.",
		Long: "Print the Operation `vela op run` would create with the same flags, as KubeVela would admit it: with the clusters it " +
			"would run in, and refused where the run would be. Nothing is created.",
		Example: "vela op render s3-backup --app payments --component payments-db --set retentionDays=90\n" +
			"vela op render collect-diagnostics --pool web",
	}
	addOperationRunFlags(cmd)
	return running(cmd, c, streams, func(ctx context.Context, r *operationRunner) error {
		op, needs, _, err := r.operationToRun(ctx)
		if err != nil {
			return err
		}
		if err := r.create(ctx, op, needs, client.DryRunAll); err != nil {
			return operationRefused(err, "render operation")
		}
		meta := map[string]interface{}{"name": op.Name, "namespace": op.Namespace}
		if len(op.Labels) > 0 {
			meta["labels"] = op.Labels
		}
		out, err := yaml.Marshal(map[string]interface{}{
			"apiVersion": v2alpha1.SchemeGroupVersion.String(), "kind": "Operation", "metadata": meta, "spec": op.Spec,
		})
		if err != nil {
			return err
		}
		cmd.Print(string(out))
		return nil
	})
}

// followOperation waits until op is over, or until it waits for somebody, and prints how it stands. Only one that
// Succeeded is no error.
func followOperation(ctx context.Context, cmd *cobra.Command, k8sClient client.Client, op *v2alpha1.Operation) error {
	var told *metav1.Time
	for {
		if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(op), op); err != nil {
			return errors.Wrap(err, "get operation")
		}
		if at := op.Status.StartsAt; at != nil && !at.Equal(told) {
			told = at
			cmd.Printf("It starts at %s. To stop it before then: vela op terminate %s\n", at.Format(time.RFC3339), operationNamed(cmd, op))
		}
		if op.IsTerminal() || op.Status.Phase == v2alpha1.OperationPhaseSuspended && !movesOnByItself(op) {
			break
		}
		time.Sleep(operationPollInterval)
	}
	printOperationStatus(cmd, op)
	switch {
	case op.AwaitsApproval():
		return ui.Exit(ui.CodeAwaitingApproval, "operation %q waits for approval, by somebody else: vela op approve %s", op.Name, operationNamed(cmd, op))
	case !op.IsTerminal():
		return ui.Exit(ui.CodeSuspended, "operation %q is Suspended: vela op resume %s goes on with it, vela op terminate %s ends it", op.Name, operationNamed(cmd, op), operationNamed(cmd, op))
	case op.Status.Phase != v2alpha1.OperationPhaseSucceeded:
		return fmt.Errorf("operation %q did not succeed: %s", op.Name, op.Status.Message)
	}
	return nil
}

// movesOnByItself is whether op, Suspended, needs nobody to resume it: it waits out its startDelay, or a suspend step with a
// duration.
func movesOnByItself(op *v2alpha1.Operation) bool {
	if op.AwaitsApproval() {
		return false
	}
	if op.Status.StartsAt != nil {
		return true
	}
	if op.Status.Template == nil {
		return false
	}
	timed := timedSuspends(op.Status.Template.Spec.Workflow.Steps)
	for i := range op.Status.Workflows {
		for _, s := range op.Status.Workflows[i].Steps {
			if waitsOutATime(timed, s.StepStatus, s.SubStepsStatus) {
				return true
			}
		}
	}
	return false
}

// timedSuspends are the steps that suspend a workflow for a duration, by name.
func timedSuspends(steps []oamv1alpha1.WorkflowStep) map[string]bool {
	timed := map[string]bool{}
	note := func(s oamv1alpha1.WorkflowStepBase) {
		var given struct {
			Duration string `json:"duration"`
		}
		if s.Type == "suspend" && s.Properties != nil && json.Unmarshal(s.Properties.Raw, &given) == nil && given.Duration != "" {
			timed[s.Name] = true
		}
	}
	for _, s := range steps {
		note(s.WorkflowStepBase)
		for _, sub := range s.SubSteps {
			note(sub)
		}
	}
	return timed
}

// waitsOutATime is whether a step, or one in it, is at one of timed.
func waitsOutATime(timed map[string]bool, step workflowv1alpha1.StepStatus, in []workflowv1alpha1.StepStatus) bool {
	return slices.ContainsFunc(append([]workflowv1alpha1.StepStatus{step}, in...), func(at workflowv1alpha1.StepStatus) bool {
		return timed[at.Name] && (at.Phase == workflowv1alpha1.WorkflowStepPhaseSuspending || at.Phase == workflowv1alpha1.WorkflowStepPhaseRunning)
	})
}
