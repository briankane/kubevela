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
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/apimachinery/pkg/util/wait"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/apptemplate"
	"github.com/oam-dev/kubevela/pkg/apptemplate/registry"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/crate"
	paramschema "github.com/oam-dev/kubevela/pkg/schema"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/schema"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// NewTemplateCommandGroup is vela template.
func NewTemplateCommandGroup(f velacmd.Factory, order string, streams util.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:         "template",
		Short:       "Find, install, check, share and publish Application templates.",
		Long:        "Work with Application templates: ready-made Applications, each a folder of files, that projects install with a few parameters.",
		Annotations: map[string]string{types.TagCommandOrder: order, types.TagCommandType: types.TypeExtension},
	}
	cmd.AddCommand(newTemplateListCommand(f, streams), newTemplateShowCommand(f, streams), newTemplateInitCommand(streams), newTemplateLintCommand(streams), newTemplateTestCommand(streams),
		newTemplatePackageCommand(f, streams), newTemplatePushCommand(f, streams), newTemplatePublishCommand(f, streams),
		newTemplateInstallCommand(f, streams), newTemplateUpgradeCommand(f, streams), newTemplateInstallsCommand(f, streams))
	return cmd
}

// templateArgs has a wrong number of arguments exit as wrong usage.
func templateArgs(check cobra.PositionalArgs) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if err := check(cmd, args); err != nil {
			return ui.Usagef("%w", err)
		}
		return nil
	}
}

func addTemplateOutputFlag(cmd *cobra.Command, format *string) {
	cmd.Flags().StringVarP(format, "output", "o", ui.FormatTable, "How to answer: table, json or yaml.")
}

// templateRun is run with the command's prompts and answers, and with an error that says how to exit. format is what -o asks
// for, or nil for a command without it.
func templateRun(streams util.IOStreams, format *string, run func(cmd *cobra.Command, args []string, u *ui.UI) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		if format != nil && !slices.Contains([]string{ui.FormatTable, ui.FormatJSON, ui.FormatYAML}, *format) {
			return ui.Usagef("-o %s is not one of table, json, yaml", *format)
		}
		return templateError(run(cmd, args, NewUI(streams)))
	}
}

var (
	// webhookSays is what comes before the words of one of KubeVela's webhooks.
	webhookSays = regexp.MustCompile(`(?s)^admission webhook ".*?" denied the request: `)
	// onlyProblem is how one lists a single problem, with the field it is in.
	onlyProblem = regexp.MustCompile(`^\s*1\) "[^"]*": `)
	// requestUID is how one ends.
	requestUID = regexp.MustCompile(`\.? \(requestUID=[^)]*\)\s*$`)
	// notGranted is a template the project, or the person, was not granted.
	notGranted = regexp.MustCompile(`"spec\.template": (project \S+ may not use|user "[^"]*" cannot get) template `)
)

// templateError is err in words for whoever ran the command, with the code to exit with.
func templateError(err error) error {
	var coded *ui.ExitError
	if err == nil || errors.As(err, &coded) {
		return err
	}
	if text := err.Error(); webhookSays.MatchString(text) {
		says := webhookSays.ReplaceAllString(text, "")
		denied := notGranted.MatchString(says)
		says = requestUID.ReplaceAllString(says, "")
		if !strings.Contains(says, "\n  2) ") {
			says = onlyProblem.ReplaceAllString(says, "")
		}
		if denied {
			return ui.Exit(ui.CodeNotPermitted, "%s", says)
		}
		return errors.New(says)
	}
	if kerrors.IsForbidden(err) || kerrors.IsUnauthorized(err) {
		return ui.Exit(ui.CodeNotPermitted, "%w", err)
	}
	return err
}

func newTemplateLintCommand(streams util.IOStreams) *cobra.Command {
	return &cobra.Command{
		Use:     "lint <folder>",
		Short:   "Check a template's folder and render it with its defaults. Needs no cluster.",
		Example: "  vela template lint ./redis",
		Args:    templateArgs(cobra.ExactArgs(1)),
		RunE: templateRun(streams, nil, func(_ *cobra.Command, args []string, u *ui.UI) error {
			t, err := lintTemplate(args[0], streams.ErrOut)
			if err != nil {
				return err
			}
			u.Notef("%s %s is ready to publish", t.Name, t.Annotations[v1alpha1.AnnotationTemplateVersion])
			return nil
		}),
	}
}

func newTemplatePackageCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var version string
	cmd := &cobra.Command{
		Use:   "package <folder | registry/name>",
		Short: "Write the ApplicationTemplate a folder or a registry's template publishes, as YAML.",
		Example: `  vela template package ./redis > redis.yaml
  vela template package catalog/redis --version 1.2.0 > redis.yaml`,
		Args: templateArgs(cobra.ExactArgs(1)),
		RunE: templateRun(streams, nil, func(cmd *cobra.Command, args []string, u *ui.UI) error {
			t, _, err := templateSource{client: f.Client, warn: streams.ErrOut}.read(cmd.Context(), args[0], version)
			if err != nil {
				return err
			}
			out, err := yaml.Marshal(map[string]any{"apiVersion": t.APIVersion, "kind": t.Kind, "spec": t.Spec,
				"metadata": map[string]any{"name": t.Name, "namespace": t.Namespace, "annotations": t.Annotations}})
			if err != nil {
				return err
			}
			_, err = fmt.Fprint(u.Out, string(out))
			return err
		}),
	}
	addTemplateVersionFlag(cmd, &version)
	return cmd
}

func addTemplateVersionFlag(cmd *cobra.Command, version *string) {
	cmd.Flags().StringVar(version, "version", "", "The version to read from a registry. Empty means the newest release.")
}

func newTemplatePushCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	o := newCratePublishOptions()
	cmd := &cobra.Command{
		Use:   "push <folder> <registry | oci-ref>",
		Short: "Put a template in a Helm or OCI registry.",
		Long: "Put a version of a template in a Helm chart repository or an OCI registry, one vela addon registry or vela crate registry added. " +
			"It is stored as app-template-<name>, so an addon of the same name can share the registry. " +
			"A Git registry is written to with Git: commit the folder as app-template-<name> and tag it app-template-<name>-<version>. " +
			"Nobody can install it until vela template publish puts it on their hub.",
		Example: `  vela template push ./redis catalog
  vela template push ./redis oci://ghcr.io/org/templates`,
		Args: templateArgs(cobra.ExactArgs(2)),
		RunE: templateRun(streams, nil, func(cmd *cobra.Command, args []string, u *ui.UI) error {
			if err := setCratePublishPasswordFromStdin(cmd); err != nil {
				return err
			}
			return pushTemplate(cmd.Context(), &o, f.Client, args[0], args[1], u.IOStreams)
		}),
	}
	cmd.Flags().BoolVar(&o.force, cratePublishForceFlag, false, "Overwrite a version the registry already holds.")
	cmd.Flags().BoolVar(&o.dryRun, cratePublishDryRunFlag, false, "Print where it would go without pushing.")
	cmd.Flags().StringVar(&o.username, cratePublishUsernameFlag, "", "Registry username. Empty uses the registry's own, or the docker credential chain.")
	cmd.Flags().StringVar(&o.password, addonPassword, "", "Registry password. Empty uses the registry's own, or the docker credential chain.")
	cmd.Flags().Bool(addonPasswordStdin, false, "Read the registry password from stdin.")
	return cmd
}

// pushTemplate lints the template in dir and pushes it to target, a registry's name or an OCI reference.
func pushTemplate(ctx context.Context, o *cratePublishOptions, getClient func() client.Client, dir, target string, streams util.IOStreams) error {
	if _, err := lintTemplate(dir, streams.ErrOut); err != nil {
		return err
	}
	if err := passesItsTests(ctx, dir, streams.ErrOut); err != nil {
		return err
	}
	p, err := registry.Pack(dir)
	if err != nil {
		return err
	}
	o.as = publishedAs{command: "vela template push", noun: "template", name: p.Name, version: p.Version}
	var cli client.Client
	if strings.Contains(target, "://") {
		o.ociRef = target
	} else {
		cli, o.registry = getClient(), target
		if err := registry.Known(ctx, crate.NewStore(cli), target); err != nil {
			return err
		}
	}
	return o.publish(ctx, cli, streams.Out, p.Name, p.Version, p.Annotations, p.Archive,
		fmt.Sprintf("give %s a new version", filepath.Join(dir, apptemplate.MetadataFile)))
}

// templateSource reads a template from a folder, or from a registry a hub knows.
type templateSource struct {
	client func() client.Client
	warn   io.Writer
}

// What a templateSource says of where it read a template starts with one of these.
const (
	fromRegistry = "registry "
	fromFolder   = "folder "
)

// read loads and lints ref, as load does.
func (s templateSource) read(ctx context.Context, ref, version string) (t *v1alpha1.ApplicationTemplate, from string, err error) {
	if t, from, err = s.load(ctx, ref, version); err != nil {
		return nil, "", err
	}
	return t, from, checkTemplate(t, s.warn)
}

// load reads ref: a folder, or registry/name, which version means it is. from says where it was read.
func (s templateSource) load(ctx context.Context, ref, version string) (t *v1alpha1.ApplicationTemplate, from string, err error) {
	if info, err := os.Stat(ref); version == "" && err == nil && info.IsDir() {
		t, err := apptemplate.Load(ref)
		return t, fromFolder + ref, err
	}
	reg, name, ok := strings.Cut(ref, "/")
	if !ok || reg == "" || strings.HasPrefix(reg, ".") || len(validation.IsDNS1123Label(name)) > 0 {
		if version != "" {
			return nil, "", fmt.Errorf("--version is for a template in a registry, named as registry/name: %s is not one", ref)
		}
		return nil, "", fmt.Errorf("%s is neither a folder nor a template in a registry, named as registry/name", ref)
	}
	if t, err = registry.Fetch(ctx, crate.NewStore(s.client()), reg, name, version); err != nil {
		return nil, "", err
	}
	return t, fromRegistry + reg, nil
}

func newTemplatePublishCommand(f clientFactory, streams util.IOStreams) *cobra.Command {
	var timeout time.Duration
	var version string
	cmd := &cobra.Command{
		Use:   "publish <folder | registry/name>",
		Short: "Publish a template to the hub.",
		Long: "Publish a version of a template to the hub, once a folder's own tests pass and what it requires is there. " +
			"A version never changes: publishing it again with other content is refused.",
		Example: `  vela template publish ./redis
  vela template publish catalog/redis --version 1.2.0`,
		Args: templateArgs(cobra.ExactArgs(1)),
		RunE: templateRun(streams, nil, func(cmd *cobra.Command, args []string, u *ui.UI) error {
			t, from, err := templateSource{client: f.Client, warn: streams.ErrOut}.read(cmd.Context(), args[0], version)
			if err != nil {
				return err
			}
			if from == fromFolder+args[0] {
				if err := passesItsTests(cmd.Context(), args[0], streams.ErrOut); err != nil {
					return err
				}
			}
			rev, err := publishTemplate(cmd.Context(), f.Client(), t, timeout)
			if err != nil {
				return err
			}
			u.Notef("Published %s %s from %s", t.Name, rev.Spec.Version, from)
			if len(rev.Spec.Definitions) > 0 {
				u.Notef("\nWhoever may install it uses these through it, with no grant on them:")
			}
			for _, d := range rev.Spec.Definitions {
				u.Notef("  %-13s %s", d.Kind, d.Type)
			}
			return nil
		}),
	}
	cmd.Flags().DurationVar(&timeout, "timeout", 30*time.Second, "How long to wait for the hub to publish it.")
	addTemplateVersionFlag(cmd, &version)
	return cmd
}

// lintTemplate loads a template's folder and checks it.
func lintTemplate(dir string, warn io.Writer) (*v1alpha1.ApplicationTemplate, error) {
	t, err := apptemplate.Load(dir)
	if err != nil {
		return nil, err
	}
	return t, checkTemplate(t, warn)
}

// checkTemplate renders a template's defaults, writing what is worth fixing to warn.
func checkTemplate(t *v1alpha1.ApplicationTemplate, warn io.Writer) error {
	switch _, err := apptemplate.Render(t.Spec, apptemplate.Install{Name: t.Name}); {
	case errors.Is(err, apptemplate.ErrParameters):
		_, _ = fmt.Fprintf(warn, "warning: not rendered, as its defaults are not enough: %v\n", err)
	case err != nil:
		return err
	}
	if err := refusePasswords(t.Spec.Files); err != nil {
		return err
	}
	for _, d := range t.Spec.Requires.Definitions {
		if d.Version == "" && d.Kind != v1alpha1.DefinitionKindTrigger && d.Kind != v1alpha1.DefinitionKindAction {
			_, _ = fmt.Fprintf(warn, "warning: requires any version of %s %s, so only rendering it on a hub can say whether it fits\n", d.Kind, d.Name)
		}
	}
	if t.Spec.Files["README.md"] == "" {
		_, _ = fmt.Fprintln(warn, "warning: it has no README.md, which is what people read before installing it")
	}
	return nil
}

// refusePasswords refuses a parameter that takes a password, as an Application keeps its parameters in plain text.
func refusePasswords(files map[string]string) error {
	src, err := apptemplate.Source(files)
	if err != nil {
		return err
	}
	schemas, err := paramschema.GenerateParameterSchemas(context.Background(), src)
	if err != nil {
		return err
	}
	if path := passwordIn(schemas.UI, ""); path != "" {
		return fmt.Errorf("parameter %s takes a password, which every Application made from this would keep in plain text. "+
			"Take the name of a Config instead, with // +ui:optionsFrom=configs:<config template>", path)
	}
	return nil
}

// passwordIn is the path of the first parameter that takes a password, if any does.
func passwordIn(params schema.UISchema, under string) string {
	for _, p := range params {
		path := under + p.JSONKey
		if p.UIType == "Password" {
			return path
		}
		if found := passwordIn(p.SubParameters, path+"."); found != "" {
			return found
		}
		if p.AdditionalParameter != nil {
			if found := passwordIn(schema.UISchema{p.AdditionalParameter}, path+"."); found != "" {
				return found
			}
		}
	}
	return ""
}

var errNoTemplates = errors.New("this hub has no Application templates: install their CRDs and turn on the EnableApplicationTemplates feature gate")

// publishSettle is how long the hub is given to answer for the version just applied.
const publishSettle = 2 * time.Second

// publishTemplate applies t and waits for the hub to publish it, or to say why not.
func publishTemplate(ctx context.Context, cli client.Client, t *v1alpha1.ApplicationTemplate, timeout time.Duration) (*v1alpha1.ApplicationTemplateRevision, error) {
	key, version := client.ObjectKeyFromObject(t), t.Annotations[v1alpha1.AnnotationTemplateVersion]
	name := tenancy.RevisionName(t.Name, version)
	rev := &v1alpha1.ApplicationTemplateRevision{}
	err := cli.Get(ctx, client.ObjectKey{Namespace: t.Namespace, Name: name}, rev)
	switch {
	case meta.IsNoMatchError(err):
		return nil, errNoTemplates
	case err == nil && rev.Spec.Hash == tenancy.SpecHash(t.Spec):
		return rev, nil
	case err == nil:
		return nil, fmt.Errorf("version %s of %s is published with other content: a change needs a new version", version, t.Name)
	case !kerrors.IsNotFound(err):
		return nil, err
	}
	live := &v1alpha1.ApplicationTemplate{}
	switch err := cli.Get(ctx, key, live); {
	case kerrors.IsNotFound(err):
		live = t.DeepCopy()
		if err := cli.Create(ctx, live); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	default:
		if live.Annotations == nil {
			live.Annotations = map[string]string{}
		}
		live.Annotations[v1alpha1.AnnotationTemplateVersion] = version
		live.Spec = t.Spec
		if err := cli.Update(ctx, live); err != nil {
			return nil, err
		}
	}
	applied := time.Now()
	why, answered := "nothing on the hub has looked at it: is the EnableApplicationTemplates feature gate on?", false
	err = wait.PollUntilContextTimeout(ctx, 500*time.Millisecond, timeout, true, func(ctx context.Context) (bool, error) {
		if err := cli.Get(ctx, client.ObjectKey{Namespace: t.Namespace, Name: name}, rev); err == nil || !kerrors.IsNotFound(err) {
			return err == nil, err
		}
		if err := cli.Get(ctx, key, live); err != nil {
			return false, err
		}
		if c := meta.FindStatusCondition(live.Status.Conditions, "Published"); c != nil && c.ObservedGeneration == live.Generation && c.Status == "False" {
			// A new version of the same content leaves the generation as it was, so an answer this soon may be about the last one.
			why, answered = c.Message, time.Since(applied) > publishSettle
		}
		return answered, nil
	})
	// The client gives up a little before the deadline, with an error of its own.
	if answered || err != nil && time.Since(applied) > timeout-2*time.Second {
		return nil, fmt.Errorf("%s %s is not published: %s", t.Name, version, why)
	}
	return rev, err
}
