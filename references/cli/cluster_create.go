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
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access/assume"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/cmd/ui/params"
	"github.com/oam-dev/kubevela/pkg/oam/clusterplane"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/spokecluster/credential"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	uischema "github.com/oam-dev/kubevela/pkg/utils/schema"
)

// newCluster is what the flags of `vela cluster create` say.
type newCluster struct {
	file, mode, blueprint, policy string
	shared                        []string
	values                        params.Flags
	// signIn is how the hub reaches the cluster.
	signIn spokeClusterCreateOpts
	// settings are those of its provider that were asked for.
	settings map[string]any
}

const (
	modeConnect   = string(v1beta1.SpokeClusterModeConnect)
	modeProvision = string(v1beta1.SpokeClusterModeProvision)
)

func (c managedClusterCommands) create() *cobra.Command {
	c.writing("create", "spokeclusters")
	cmd := &cobra.Command{
		Use: "create [name]", Short: "Create a cluster, or connect one that is there already.",
		Long: "Have a blueprint make a new cluster, with --mode provision, or connect one that is there already, with --mode connect. " +
			"--set names the plane first, as in net.domain=shop.example. How to sign in to the cluster is never printed.",
		Example: "vela cluster create\n" +
			"vela cluster create data-eu --mode connect --kubeconfig ./data-eu.kubeconfig --blueprint data --yes\n" +
			"vela cluster create gpu-eu --mode provision --blueprint gpu@1.4.0 --set eks.region=eu-west-1 --provider aws \\\n" +
			"  --config 'clusterName=$(context.planes.eks.clusterName)' --deletion-policy delete --yes\n" +
			"vela cluster create -f data-eu.yaml --yes",
	}
	n := &newCluster{}
	fs := cmd.Flags()
	fs.StringVarP(&n.file, flagFile, "f", "", "a YAML file of the whole SpokeCluster, or - for stdin")
	fs.StringVar(&n.mode, "mode", "", "connect for a cluster that is there already, or provision to make one")
	n.addMaking(fs, "the Secret that has its kubeconfig or, with --kubeconfig, the one to write")
	fs.StringVar(&n.signIn.KubeconfigPath, "kubeconfig", "", "a kubeconfig file of the cluster, which is kept in a Secret; for connect")
	fs.StringVar(&n.policy, "deletion-policy", "", "what deleting it does: delete (destroy it) or orphan (leave it running) with provision; detach or orphan (stay on the hub) with connect")
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		if n.file != "" {
			return r.createClusterFrom(ctx, args, n.file)
		}
		return r.createCluster(ctx, args, n)
	}, func(args []string) error {
		for _, flag := range []string{flagFile, "mode", "blueprint", "kubeconfig", "secret", "provider", "config-file", "deletion-policy"} {
			if err := notEmpty(cmd, flag)(args); err != nil {
				return err
			}
			if n.file != "" && flag != flagFile && cmd.Flags().Changed(flag) {
				return ui.Usagef("-f is the whole cluster: leave out --%s", flag)
			}
		}
		if n.file == "" {
			return n.check(args, NewUI(c.streams).Interactive())
		}
		for _, flag := range []string{"set", "values", "shared", "config", "config-from"} {
			if cmd.Flags().Changed(flag) {
				return ui.Usagef("-f is the whole cluster: leave out --%s", flag)
			}
		}
		return nil
	})
}

// addMaking adds the flags of what a cluster is made from, which are those of a pool's clusters too.
func (n *newCluster) addMaking(fs *pflag.FlagSet, secret string) {
	fs.StringVar(&n.blueprint, "blueprint", "", "the blueprint to follow; with a version, as in gpu@1.4.0, it is pinned to that")
	n.values.AddTo(fs)
	fs.StringArrayVar(&n.shared, "shared", nil, "shared infrastructure to use, as name, or as alias=name where its planes read it by another; may be repeated")
	fs.StringVar(&n.signIn.SecretName, "secret", "", secret)
	fs.StringVar(&n.signIn.Provider, "provider", "", "the credential provider that signs in to it")
	fs.StringArrayVar(&n.signIn.Config, "config", nil, "a setting of the provider as key=value; may be repeated")
	fs.StringVar(&n.signIn.ConfigFile, "config-file", "", "a YAML file of settings of the provider")
	fs.StringArrayVar(&n.signIn.ConfigFrom, "config-from", nil, "more settings of the provider, from configmap/<name>[:key] or secret/<name>[:key]; may be repeated")
}

// check is an error where the flags don't go together, or leave out what nobody is there to be asked for.
func (n *newCluster) check(args []string, interactive bool) error {
	s := n.signIn
	named := s.KubeconfigPath != "" || s.SecretName != "" || s.Provider != ""
	switch {
	case !slices.Contains([]string{"", modeConnect, modeProvision}, n.mode):
		return ui.Usagef("--mode is connect or provision, not %q", n.mode)
	case s.Provider != "" && (s.KubeconfigPath != "" || s.SecretName != ""):
		return ui.Usagef("--provider can't be used with --kubeconfig or --secret")
	case s.Provider == "" && (len(s.Config) > 0 || s.ConfigFile != "" || len(s.ConfigFrom) > 0):
		return ui.Usagef("--config, --config-file and --config-from need --provider")
	case n.mode == modeProvision && s.KubeconfigPath != "":
		return ui.Usagef("a cluster that is not made yet has no kubeconfig file: use --provider, or --secret for a Secret that a plane writes")
	case n.blueprint == "" && len(n.values.Sets)+len(n.values.Files) > 0:
		return ui.Usagef("--set and --values are for the planes of a blueprint: add --blueprint")
	}
	for _, pair := range s.Config {
		// What was typed can be a password, so it is not repeated.
		if key, _, ok := strings.Cut(pair, "="); !ok || key == "" {
			return ui.Usagef("--config takes key=value")
		}
	}
	if err := n.checkPolicy(); err != nil {
		return err
	}
	if n.blueprint != "" {
		if _, _, err := atVersion(fleet.KindBlueprint, n.blueprint); err != nil {
			return err
		}
	}
	if _, err := n.uses(); err != nil || interactive {
		return err
	}
	switch {
	case len(args) == 0:
		return ui.Usagef("a name is required: vela cluster create <name>")
	case n.mode == "":
		return ui.Usagef("--mode is required: connect for a cluster that is there already, or provision to make one")
	case n.mode == modeProvision && n.blueprint == "":
		return ui.Usagef("--blueprint is required with --mode provision: its planes make the cluster")
	case n.mode == modeProvision && n.policy == "":
		return ui.Usagef("--deletion-policy is required with --mode provision: delete to destroy the cluster once it is deleted here, or orphan to leave it running")
	case !named && n.mode == modeProvision:
		return ui.Usagef("how to sign in to the cluster is required: --provider or --secret")
	case !named:
		return ui.Usagef("how to sign in to the cluster is required: --kubeconfig, --secret or --provider")
	}
	return nil
}

func (n *newCluster) checkPolicy() error {
	of := map[string][]string{modeConnect: {"detach", "orphan"}, modeProvision: {"delete", "orphan"}}[n.mode]
	if n.policy != "" && n.mode != "" && !slices.Contains(of, n.policy) {
		return ui.Usagef("--deletion-policy is %s with --mode %s, not %q", strings.Join(of, " or "), n.mode, n.policy)
	}
	return nil
}

// uses is the shared infrastructure of --shared.
func (n *newCluster) uses() (map[string]v1beta1.SharedInfrastructureReference, error) {
	out := map[string]v1beta1.SharedInfrastructureReference{}
	for _, f := range n.shared {
		alias, name, aliased := strings.Cut(f, "=")
		if !aliased {
			name = alias
		}
		if alias == "" || name == "" {
			return nil, ui.Usagef("--shared takes name or alias=name, not %q", f)
		}
		if _, twice := out[alias]; twice {
			return nil, ui.Usagef("--shared has %s twice", alias)
		}
		out[alias] = v1beta1.SharedInfrastructureReference{Name: name}
	}
	return out, nil
}

func (r *fleetRun) createCluster(ctx context.Context, args []string, n *newCluster) error {
	f, err := fleet.Load(ctx, r.hub, r.ns)
	if err != nil {
		return err
	}
	name, err := r.newName(ctx, args)
	if err != nil {
		return err
	}
	if _, err := fleet.FindCluster(f.Spokes, name); err == nil {
		return r.clusterIsThere(name)
	}
	// Everything a script may leave out is asked for too, unless --yes takes it as it is.
	all := r.Interactive() && !assumeYes
	if n.mode == "" {
		if n.mode, err = r.Pick(ctx, "mode", "", []ui.Option{{Value: modeConnect, Label: "Connect a cluster that is there already"}, {Value: modeProvision, Label: "Provision a new cluster"}}); err != nil {
			return err
		}
		if err := n.check([]string{name}, true); err != nil {
			return err
		}
	}
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: r.ns, Name: name}, Spec: v1beta1.SpokeClusterSpec{Mode: v1beta1.SpokeClusterMode(n.mode)}}
	again := []ui.Arg{{Value: name}, {Flag: "--mode", Value: n.mode}}
	rev, flags, err := r.newBlueprint(ctx, f, sc, n, all)
	if err != nil {
		return err
	}
	again = append(again, flags...)
	if flags, err = r.newSignIn(ctx, f, sc, rev, n); err != nil {
		return err
	}
	again = append(again, flags...)
	if flags, err = r.newShared(ctx, f, sc, rev, n); err != nil {
		return err
	}
	again = append(again, flags...)
	if flags, err = r.newPolicy(ctx, sc, n); err != nil {
		return err
	}
	return r.makeCluster(ctx, sc, n.signIn, append(again, flags...))
}

func (r *fleetRun) clusterIsThere(name string) error {
	return errors.Errorf("there is a cluster %s in %s already: vela cluster edit %s%s", name, r.ns, name, r.inNamespace())
}

// newBlueprint has sc follow a blueprint, with what it sets of its planes. Its version is nil where sc is to follow none.
func (r *fleetRun) newBlueprint(ctx context.Context, f *fleet.Fleet, sc *v1beta1.SpokeCluster, n *newCluster, all bool) (*v1beta1.ClusterBlueprintRevision, []ui.Arg, error) {
	at := n.blueprint
	var err error
	if at == "" {
		if sc.Spec.Mode != v1beta1.SpokeClusterModeProvision && !all {
			return nil, nil, nil
		}
		var more []ui.Option
		if sc.Spec.Mode != v1beta1.SpokeClusterModeProvision {
			more = append(more, ui.Option{Value: noBlueprint, Label: "No blueprint"})
		}
		if at, err = r.askBlueprint(ctx, sc, more); err != nil || at == "" {
			return nil, nil, err
		}
	}
	ref, rev, err := r.blueprintAt(ctx, f, sc, at)
	if err != nil {
		return nil, nil, err
	}
	sc.Spec.BlueprintRef = ref
	flags := []ui.Arg{{Flag: "--blueprint", Value: at}}
	var forms uischema.UISchema
	for _, p := range rev.Spec.Blueprint.Planes {
		group := &uischema.UIParameter{JSONKey: p.Name, UIType: "Group", SubParameters: r.clusterForm(ctx, f, p)}
		forms = append(forms, group)
	}
	set, sets, err := r.fillPlanes(ctx, forms, &n.values, all, "What this cluster sets of %s")
	if err != nil {
		return nil, nil, err
	}
	for plane, values := range set {
		if len(values) == 0 {
			delete(set, plane)
		}
	}
	if len(set) > 0 {
		raw, err := json.Marshal(set)
		if err != nil {
			return nil, nil, err
		}
		sc.Spec.Properties = &runtime.RawExtension{Raw: raw}
	}
	return rev, append(flags, sets...), nil
}

// clusterForm is what a cluster can set of a plane. What the blueprint sets itself comes last, and says so.
func (r *fleetRun) clusterForm(ctx context.Context, f *fleet.Fleet, p v1beta1.ClusterBlueprintPlane) uischema.UISchema {
	set := map[string]any{}
	if p.Properties != nil {
		_ = json.Unmarshal(p.Properties.Raw, &set)
	}
	is := func(parameter string) bool { _, ok := set[parameter]; return ok }
	form := r.planeForm(ctx, f, planePick{name: p.Name, plane: p.Ref.Name}, p.Ref, is)
	for _, x := range form {
		if !is(x.JSONKey) {
			continue
		}
		if x.Validate != nil {
			x.Validate.DefaultValue = nil
		}
		if x.Style == nil {
			x.Style = &uischema.Style{}
		}
		x.Style.Advanced = true
		x.Description = strings.TrimSpace(x.Description + " The blueprint sets it: leave it empty to keep that.")
	}
	return form
}

// blueprintAt is the reference that name or name@version comes to, and the version that sc would be on with it.
func (r *fleetRun) blueprintAt(ctx context.Context, f *fleet.Fleet, sc *v1beta1.SpokeCluster, at string) (*v1beta1.BlueprintReference, *v1beta1.ClusterBlueprintRevision, error) {
	name, version, err := atVersion(fleet.KindBlueprint, at)
	if err != nil {
		return nil, nil, err
	}
	// It says what there is where the version is not.
	if _, err := fleet.GetBlueprint(ctx, r.hub, r.ns, name, version); err != nil {
		return nil, nil, err
	}
	ref := &v1beta1.BlueprintReference{Name: name}
	versions := f.VersionsOf(r.ns, name)
	var rev *v1beta1.ClusterBlueprintRevision
	switch {
	case version != "":
		for _, v := range versions {
			if v.Spec.Version == strings.TrimPrefix(version, "v") {
				rev = v
				ref.Revision = v.Name
			}
		}
	case fleet.Follows(sc, name) && fleet.On(sc) != "":
		// Without a pin it stays where it is until a rollout moves it.
		rev = f.RevisionOf(sc)
	case len(versions) > 0:
		rev = versions[0]
	}
	if rev == nil {
		return nil, nil, &fleet.NotFoundError{Kind: fleet.KindVersion, Namespace: r.ns, Blueprint: name}
	}
	why, err := clusterplane.MisfitAt(ctx, r.hub, sc, rev.Name)
	if err == nil && why != "" {
		err = errors.New(why)
	}
	return ref, rev, err
}

// noBlueprint stands for following none in a menu.
const noBlueprint = "none"

// askBlueprint asks which blueprint sc is to follow, of those that fit it, and whether rollouts move it. more are other answers,
// for which it gives "".
func (r *fleetRun) askBlueprint(ctx context.Context, sc *v1beta1.SpokeCluster, more []ui.Option) (string, error) {
	choices, err := fleet.BlueprintChoices(ctx, r.hub, r.ns)
	if err != nil {
		return "", err
	}
	byName := map[string]fleet.BlueprintChoice{}
	var options []ui.Option
	for _, b := range choices {
		if len(b.Revisions) == 0 {
			continue
		}
		why, err := clusterplane.MisfitAt(ctx, r.hub, sc, b.Revisions[0].Name)
		if err != nil {
			return "", err
		}
		if why == "" {
			byName[b.Name] = b
			options = append(options, ui.Option{Value: b.Name, Note: strings.TrimSpace(b.Revisions[0].Spec.Version + "  " + b.Revisions[0].Spec.Blueprint.Description)})
		}
	}
	if len(options) == 0 && sc.Spec.Mode == v1beta1.SpokeClusterModeProvision {
		return "", errors.Errorf("no published blueprint in %s has a Provision plane, so nothing would make the cluster", r.ns)
	}
	name, err := r.Pick(ctx, "blueprint", "", append(options, more...))
	b, picked := byName[name]
	if err != nil || !picked {
		return "", err
	}
	starts := b.Revisions[0].Spec.Version
	if fleet.Follows(sc, name) {
		starts = versionOf(name, fleet.On(sc))
	}
	versions := []ui.Option{{Value: "follow", Label: "Follow rollouts, from " + starts}}
	for _, v := range b.Revisions {
		versions = append(versions, ui.Option{Value: v.Spec.Version, Label: "Pin to " + v.Spec.Version})
	}
	version, err := r.Pick(ctx, "version", "", versions)
	if err != nil || version == "follow" {
		return name, err
	}
	return name + "@" + version, nil
}

// newSignIn has the hub reach sc as the flags or the person say.
func (r *fleetRun) newSignIn(ctx context.Context, f *fleet.Fleet, sc *v1beta1.SpokeCluster, rev *v1beta1.ClusterBlueprintRevision, n *newCluster) ([]ui.Arg, error) {
	s := &n.signIn
	s.Name, s.Namespace = sc.Name, sc.Namespace
	provisions := sc.Spec.Mode == v1beta1.SpokeClusterModeProvision
	if s.KubeconfigPath == "" && s.SecretName == "" && s.Provider == "" {
		if err := r.askSignIn(ctx, f, rev, n, provisions); err != nil {
			return nil, err
		}
	}
	cred, err := buildCreateCredential(*s)
	if err != nil {
		return nil, ui.Usagef("%w", err)
	}
	var flags []ui.Arg
	if cred.Type != v1beta1.CredentialTypeKubeconfig {
		flags = append(flags, ui.Arg{Flag: "--provider", Value: s.Provider})
		for range s.Config {
			flags = append(flags, ui.Arg{Flag: "--config", Secret: true})
		}
		if s.ConfigFile != "" {
			flags = append(flags, ui.Arg{Flag: "--config-file", Value: s.ConfigFile})
		}
		if len(n.settings) > 0 {
			raw, err := json.Marshal(n.settings)
			if err != nil {
				return nil, err
			}
			cred.CredentialProvider.Config = &runtime.RawExtension{Raw: raw}
			flags = append(flags, ui.Arg{Flag: "--config-file", Secret: true})
		}
		for _, from := range s.ConfigFrom {
			flags = append(flags, ui.Arg{Flag: "--config-from", Value: from})
		}
		sc.Spec.Credential = cred
		return flags, nil
	}
	if s.KubeconfigPath != "" {
		if s.Kubeconfig, err = os.ReadFile(s.KubeconfigPath); err != nil {
			return nil, ui.Usagef("%w", err)
		}
		if _, err := clientcmd.Load(s.Kubeconfig); err != nil || len(bytes.TrimSpace(s.Kubeconfig)) == 0 {
			// The reason can quote what is in the file.
			return nil, ui.Usagef("%s is not a kubeconfig", s.KubeconfigPath)
		}
		if err := credential.CheckKubeconfigCredential(s.Kubeconfig); err != nil {
			return nil, ui.Usagef("%w", err)
		}
		flags = append(flags, ui.Arg{Flag: "--kubeconfig", Value: s.KubeconfigPath})
	}
	if s.SecretName != "" {
		flags = append(flags, ui.Arg{Flag: "--secret", Value: s.SecretName})
	} else {
		s.SecretName = s.Name + "-kubeconfig"
	}
	cred.Kubeconfig = &v1beta1.KubeconfigCredential{SecretRef: v1beta1.SecretKeyRef{Name: s.SecretName}}
	sc.Spec.Credential = cred
	if s.KubeconfigPath == "" && !provisions {
		// Whoever may make clusters may not be let read Secrets. KubeVela then says on the cluster where there is none.
		if _, _, err := ensureKubeconfigSecret(ctx, r.hub, io.Discard, *s); err != nil && !apierrors.IsForbidden(err) {
			return flags, err
		}
	}
	return flags, err
}

func (r *fleetRun) askSignIn(ctx context.Context, f *fleet.Fleet, rev *v1beta1.ClusterBlueprintRevision, n *newCluster, provisions bool) error {
	s := &n.signIn
	ways := []ui.Option{{Value: "kubeconfig", Label: "A kubeconfig file"}, {Value: "secret", Label: "A Secret with its kubeconfig"}, {Value: "provider", Label: "A credential provider"}}
	if provisions {
		ways = []ui.Option{ways[2], {Value: "secret", Label: "A Secret with its kubeconfig, which a plane writes"}}
	}
	way, err := r.Pick(ctx, "sign in", "", ways)
	if err != nil {
		return err
	}
	ask := func(title string, into *string) error {
		said, err := r.Fill(ctx, []ui.Field{{Name: "it", Title: title, Kind: ui.KindString, Required: true}}, nil)
		if err == nil {
			*into, _ = said["it"].(string)
		}
		return err
	}
	switch way {
	case "kubeconfig":
		return ask("Kubeconfig file", &s.KubeconfigPath)
	case "secret":
		return ask("Secret", &s.SecretName)
	}
	registered, err := fleet.CredentialProviders(ctx, r.hub)
	if err != nil {
		return err
	}
	if len(registered) == 0 {
		if err := ask("Credential provider", &s.Provider); err != nil {
			return err
		}
	} else {
		var options []ui.Option
		for _, p := range registered {
			options = append(options, ui.Option{Value: p.Name})
		}
		if s.Provider, err = r.Pick(ctx, "credential provider", "", options); err != nil {
			return err
		}
	}
	if provisions {
		r.outputHint(f, rev)
	}
	i := slices.IndexFunc(registered, func(p fleet.CredentialProvider) bool { return p.Name == s.Provider })
	if i < 0 {
		r.Notef("Its settings are not known here: give them with --config or --config-file.")
		return nil
	}
	fields, whole := settingsOf(registered[i].Schema)
	if !whole {
		r.Notef("It has settings that can't be asked for here: give those with --config-file.")
	}
	n.settings, err = r.Fill(ctx, fields, nil)
	return err
}

// outputHint says what the settings of a provider can read of the planes that make the cluster.
func (r *fleetRun) outputHint(f *fleet.Fleet, rev *v1beta1.ClusterBlueprintRevision) {
	var reads []string
	for _, p := range rev.Spec.Blueprint.Planes {
		at := f.PlaneAt(r.ns, p.Ref)
		if at == nil || at.Spec.Plane.StageOf() != v1beta1.ClusterPlaneProvision {
			continue
		}
		for _, o := range at.Spec.Plane.Outputs {
			reads = append(reads, "$("+fleet.PlanesPath+p.Name+"."+o.Name+")")
		}
	}
	if len(reads) > 0 {
		r.Notef("A setting can read what the planes give: %s", strings.Join(reads, ", "))
	}
}

// settingsOf is a field for each setting of a provider's schema that is one value. whole is whether that is all of them.
func settingsOf(schema []byte) (fields []ui.Field, whole bool) {
	var is apiextensionsv1.JSONSchemaProps
	if json.Unmarshal(schema, &is) != nil {
		return nil, false
	}
	whole = true
	for _, name := range slices.Sorted(maps.Keys(is.Properties)) {
		p := is.Properties[name]
		kind := map[string]ui.Kind{"string": ui.KindString, "integer": ui.KindInteger, "number": ui.KindNumber, "boolean": ui.KindBool}[p.Type]
		if kind == "" {
			whole = false
			continue
		}
		field := ui.Field{Name: name, Description: p.Description, Kind: kind, Required: slices.Contains(is.Required, name), Secret: p.Format == "password" || passwordName.MatchString(name)}
		for _, v := range p.Enum {
			var one any
			if json.Unmarshal(v.Raw, &one) == nil {
				field.Options = append(field.Options, ui.Option{Value: fmt.Sprint(one)})
			}
		}
		fields = append(fields, field)
	}
	slices.SortStableFunc(fields, func(a, b ui.Field) int {
		switch {
		case a.Required == b.Required:
			return 0
		case a.Required:
			return -1
		}
		return 1
	})
	return fields, whole
}

// newShared names the shared infrastructure that sc uses, and asks for what its planes read and the flags leave out.
func (r *fleetRun) newShared(ctx context.Context, f *fleet.Fleet, sc *v1beta1.SpokeCluster, rev *v1beta1.ClusterBlueprintRevision, n *newCluster) ([]ui.Arg, error) {
	uses, err := n.uses()
	if err != nil {
		return nil, err
	}
	reading := []any{sc.Spec.Properties, sc.Spec.Credential}
	if rev != nil {
		reading = append(reading, rev.Spec.Blueprint.Planes)
		for _, p := range rev.Spec.Blueprint.Planes {
			if at := f.PlaneAt(r.ns, p.Ref); at != nil {
				reading = append(reading, at.Spec.Plane)
			}
		}
	}
	read, err := clusterrequires.SharedReads(reading)
	if err != nil {
		return nil, err
	}
	var options []ui.Option
	for i := range f.Spokes {
		if clusterrequires.IsShared(&f.Spokes[i]) {
			options = append(options, ui.Option{Value: f.Spokes[i].Name})
		}
	}
	for _, alias := range slices.Sorted(maps.Keys(read)) {
		if _, ok := uses[alias]; ok || alias == "" {
			continue
		}
		if !r.Interactive() {
			return nil, ui.Usagef("its planes read the shared infrastructure %s: say which it is with --shared %s=<name>", alias, alias)
		}
		if len(options) == 0 {
			return nil, errors.Errorf("its planes read the shared infrastructure %s, and there is none in %s", alias, r.ns)
		}
		name, err := r.Pick(ctx, "shared infrastructure for "+alias, "", options)
		if err != nil {
			return nil, err
		}
		uses[alias] = v1beta1.SharedInfrastructureReference{Name: name}
	}
	if len(uses) == 0 {
		return nil, nil
	}
	sc.Spec.Shared = uses
	var flags []ui.Arg
	for _, alias := range slices.Sorted(maps.Keys(uses)) {
		flags = append(flags, ui.Arg{Flag: "--shared", Value: alias + "=" + uses[alias].Name})
	}
	return flags, nil
}

// newPolicy settles what deleting sc does. For one that is provisioned there is no default.
func (r *fleetRun) newPolicy(ctx context.Context, sc *v1beta1.SpokeCluster, n *newCluster) ([]ui.Arg, error) {
	if sc.Spec.Mode != v1beta1.SpokeClusterModeProvision {
		if n.policy == "" {
			return nil, nil
		}
		sc.Spec.DeletionPolicy = v1beta1.SpokeDeletionPolicy(n.policy)
		return []ui.Arg{{Flag: "--deletion-policy", Value: n.policy}}, nil
	}
	if n.policy == "" {
		var err error
		if n.policy, err = r.Pick(ctx, "when it is deleted", "", []ui.Option{{Value: string(v1beta1.ProvisionDeletionPolicyOrphan), Label: "Leave the cluster running"},
			{Value: string(v1beta1.ProvisionDeletionPolicyDelete), Label: "Destroy the cluster, and everything on it"}}); err != nil {
			return nil, err
		}
	}
	sc.Spec.Provision = &v1beta1.SpokeClusterProvision{DeletionPolicy: v1beta1.ProvisionDeletionPolicy(n.policy)}
	return []ui.Arg{{Flag: "--deletion-policy", Value: n.policy}}, nil
}

func (r *fleetRun) createClusterFrom(ctx context.Context, args []string, file string) error {
	raw, err := r.readFile(file)
	if err != nil {
		return err
	}
	is, err := r.readManifest(fleet.KindCluster, strings.Join(args, ""), raw)
	if err != nil {
		return err
	}
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: r.ns, Name: is.Metadata.Name, Labels: is.Metadata.Labels, Annotations: is.Metadata.Annotations}}
	d := json.NewDecoder(bytes.NewReader(is.Spec))
	d.DisallowUnknownFields()
	if err := d.Decode(&sc.Spec); err != nil {
		return ui.Usagef("%w", err)
	}
	return r.makeCluster(ctx, sc, spokeClusterCreateOpts{}, nil)
}

// makeCluster creates sc once the hub would take it and that is agreed to. The Secret for a kubeconfig is written just before, and
// goes again where sc is refused after all.
func (r *fleetRun) makeCluster(ctx context.Context, sc *v1beta1.SpokeCluster, s spokeClusterCreateOpts, again []ui.Arg) error {
	var needs []assume.Need
	if s.KubeconfigPath != "" {
		needs = append(needs, assume.Need{Verb: "get", Resource: "secrets", Namespace: sc.Namespace, Name: s.SecretName}, assume.Need{Verb: "create", Resource: "secrets", Namespace: sc.Namespace})
	}
	if err := r.may(append(needs, fleetNeed("create", "spokeclusters", sc.Namespace, ""))...); err != nil {
		var no *assume.NotPermitted
		if s.KubeconfigPath != "" && errors.As(err, &no) && len(no.Candidates) == 0 {
			return fmt.Errorf("%w. --kubeconfig also needs you to read and create Secrets in %s: if one has the kubeconfig already, name it with --secret instead", err, sc.Namespace)
		}
		return err
	}
	check := ctx
	if s.KubeconfigPath != "" {
		// The hub warns of the Secret that is written below.
		check = common.WithoutWarnings(ctx)
	}
	if err := r.hub.Create(check, sc.DeepCopy(), client.DryRunAll); err != nil {
		if apierrors.IsAlreadyExists(err) {
			return r.clusterIsThere(sc.Name)
		}
		return err
	}
	question := "Connect cluster " + sc.Name + "?"
	if sc.Spec.Mode == v1beta1.SpokeClusterModeProvision {
		question = "Provision cluster " + sc.Name + "?"
	}
	if ref := sc.Spec.BlueprintRef; ref != nil {
		on := ref.Name
		if ref.Revision != "" {
			on += " " + versionOf(ref.Name, ref.Revision)
		}
		question = strings.TrimSuffix(question, "?") + " with blueprint " + on + "?"
	}
	if err := r.Confirm(ctx, question, ""); err != nil {
		return err
	}
	secret := ""
	if s.KubeconfigPath != "" {
		name, _, err := ensureKubeconfigSecret(ctx, r.hub, r.ErrOut, s)
		if err != nil {
			return err
		}
		secret = name
	}
	if err := r.hub.Create(ctx, sc); err != nil {
		if left := dropKubeconfigSecret(ctx, r.hub, err, sc.Namespace, sc.Name, secret); left != nil {
			r.Notef("%s", left)
		}
		return err
	}
	says := "Cluster %s is to be connected.\n"
	if sc.Spec.Mode == v1beta1.SpokeClusterModeProvision {
		says = "Cluster %s is to be provisioned.\n"
	}
	_, _ = fmt.Fprintf(r.Out, says, sc.Name)
	r.Notef("To see how it stands: vela cluster show %s%s", sc.Name, r.inNamespace())
	if len(again) > 0 {
		r.repeat(fleet.KindCluster, "create", again...)
	}
	return nil
}
