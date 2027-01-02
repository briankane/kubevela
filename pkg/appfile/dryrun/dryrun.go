/*
Copyright 2021 The KubeVela Authors.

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

package dryrun

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/pkg/errors"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/rest"
	k8scmdutil "k8s.io/kubectl/pkg/cmd/util"
	"k8s.io/kubectl/pkg/validation"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/helm"
	"github.com/oam-dev/kubevela/pkg/cue/definition"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/policy"
	"github.com/oam-dev/kubevela/pkg/policy/envbinding"
	"github.com/oam-dev/kubevela/pkg/sources"
	"github.com/oam-dev/kubevela/pkg/utils"
	"github.com/oam-dev/kubevela/pkg/utils/apply"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
	"github.com/oam-dev/kubevela/pkg/workflow/step"
)

// DryRun executes dry-run on an application
type DryRun interface {
	ExecuteDryRun(ctx context.Context, app *v1beta1.Application) ([]*types.ComponentManifest, []*unstructured.Unstructured, error)
}

// NewDryRunOption creates a dry-run option
func NewDryRunOption(c client.Client, cfg *rest.Config, as []*unstructured.Unstructured, serverSideDryRun bool) *Option {
	parser := appfile.NewDryRunApplicationParser(c, as)
	return &Option{Client: c, Parser: parser, GenerateAppFile: parser.GenerateAppFileFromApp, cfg: cfg, Auxiliaries: as, serverSideDryRun: serverSideDryRun}
}

// GenerateAppFileFunc generate the app file model from an application
type GenerateAppFileFunc func(ctx context.Context, app *v1beta1.Application) (*appfile.Appfile, error)

// Option contains options to execute dry-run
type Option struct {
	Client          client.Client
	Parser          *appfile.Parser
	GenerateAppFile GenerateAppFileFunc
	cfg             *rest.Config
	// Auxiliaries are capability definitions used to parse application.
	// DryRun will use capabilities in Auxiliaries as higher priority than
	// getting one from cluster.
	Auxiliaries []*unstructured.Unstructured

	// serverSideDryRun If set to true, means will dry run via the apiserver.
	serverSideDryRun bool

	// Compositions writes what the application's composition components
	// would do, once, after everything rendered. A composition makes calls
	// rather than objects, so it is never rendered; unset, each is only named.
	Compositions func(w io.Writer, app *v1beta1.Application, names []string) error
}

// validateObjectFromFile will read file into Unstructured object
func (d *Option) validateObjectFromFile(filename string) (*unstructured.Unstructured, error) {
	fileContent, err := os.ReadFile(filepath.Clean(filename))
	if err != nil {
		return nil, err
	}

	fileType := filepath.Ext(filename)
	switch fileType {
	case ".yaml", ".yml":
		fileContent, err = yaml.YAMLToJSON(fileContent)
		if err != nil {
			return nil, err
		}
	}

	factory := k8scmdutil.NewFactory(cmdutil.NewRestConfigGetterByConfig(d.cfg, ""))
	valids := validation.ConjunctiveSchema{validation.NewSchemaValidation(factory), validation.NoDoubleKeySchema{}}
	if err = valids.ValidateBytes(fileContent); err != nil {
		return nil, err
	}

	app := new(unstructured.Unstructured)
	err = json.Unmarshal(fileContent, app)
	return app, err
}

// ValidateApp will validate app with client schema check and server side dry-run
func (d *Option) ValidateApp(ctx context.Context, filename string) error {
	app, err := d.validateObjectFromFile(filename)
	if err != nil {
		return err
	}
	namespace := oamutil.GetDefinitionNamespaceWithCtx(ctx)
	if namespace != "" {
		// Verify if namespace exists in cluster
		ns := &corev1.Namespace{}
		if err := d.Client.Get(ctx, client.ObjectKey{Name: namespace}, ns); apierrors.IsForbidden(err) {
			// Someone with a role in the namespace alone may not read it: the dry run below says whether it is there.
			app.SetNamespace(namespace)
		} else if err != nil {
			if client.IgnoreNotFound(err) != nil {
				// Non-NotFound error (RBAC, connectivity, etc.) - return the error
				return err
			}
			// Namespace doesn't exist, set default
			app.SetNamespace(corev1.NamespaceDefault)
		} else {
			// Namespace exists, use it
			app.SetNamespace(namespace)
		}
	} else {
		// Namespace is empty, set default
		app.SetNamespace(corev1.NamespaceDefault)
	}

	app2 := app.DeepCopy()

	err = d.Client.Get(ctx, client.ObjectKey{Namespace: app.GetNamespace(), Name: app.GetName()}, app2)
	if err == nil {
		app.SetResourceVersion(app2.GetResourceVersion())
		return d.Client.Update(ctx, app, client.DryRunAll)
	}
	return d.Client.Create(ctx, app, client.DryRunAll)
}

// ExecuteDryRun simulates applying an application into cluster and returns rendered
// resources but not persist them into cluster.
func (d *Option) ExecuteDryRun(ctx context.Context, application *v1beta1.Application) ([]*types.ComponentManifest, []*unstructured.Unstructured, error) {
	if err := validateComponentReads(application); err != nil {
		return nil, nil, err
	}
	comps, policies, _, err := d.executeDryRun(ctx, application)
	return comps, policies, err
}

// executeDryRun renders an Application whose component reads were validated
// against the whole of it: the steps of a multi-step dry-run are rendered one
// slice at a time, and a slice may not hold the components its readers read.
//
// There are no live producers to read, so each component read renders as a
// placeholder where it stands in text and is left unchecked otherwise; see
// withPlaceholders.
//
// needs are the planes that each component needs of a cluster.
func (d *Option) executeDryRun(ctx context.Context, application *v1beta1.Application) (comps []*types.ComponentManifest, policyManifests []*unstructured.Unstructured, needs map[string][]planeneeds.Need, err error) {
	ctx = withPlaceholders(ctx, application)
	// A chart is rendered client-side, as admission renders it, rather than installed.
	ctx = helm.WithDryRun(ctx)
	app := application.DeepCopy()
	if app.Namespace != "" {
		ctx = oamutil.SetNamespaceInCtx(ctx, app.Namespace)
	}
	appFile, err := d.GenerateAppFile(ctx, app)
	if err != nil {
		return nil, nil, nil, errors.WithMessage(err, "cannot generate appFile from application")
	}
	if appFile.Namespace == "" {
		appFile.Namespace = corev1.NamespaceDefault
	}

	needs = map[string][]planeneeds.Need{}
	for _, c := range appFile.ParsedComponents {
		needs[c.Name] = c.PlaneNeeds()
	}

	// A composition has no manifest: its calls are written by Compositions.
	appFile.ParsedComponents = withoutCompositions(appFile.ParsedComponents)
	comps, err = appFile.GenerateComponentManifests()
	if err != nil {
		return nil, nil, nil, errors.WithMessage(err, "cannot generate manifests from components and traits")
	}
	policyManifests, err = appFile.GeneratePolicyManifests(ctx, d.Client)
	if err != nil {
		return nil, nil, nil, errors.WithMessage(err, "cannot generate manifests from policies")
	}
	if d.serverSideDryRun {
		applyUtil := apply.NewAPIApplicator(d.Client)
		if err := applyUtil.Apply(ctx, app, apply.DryRunAll()); err != nil {
			return nil, nil, nil, err
		}
	}
	return comps, policyManifests, needs, nil
}

// PrintDryRun will print the result of dry-run
func (d *Option) PrintDryRun(buff *bytes.Buffer, appName string, comps []*types.ComponentManifest, policies []*unstructured.Unstructured) error {
	var components = make(map[string]*unstructured.Unstructured)
	for _, comp := range comps {
		components[comp.Name] = comp.ComponentOutput
	}
	for _, c := range comps {
		_, err := fmt.Fprintf(buff, "---\n# Application(%s) -- Component(%s)\n---\n\n", appName, c.Name)
		if err != nil {
			return errors.Wrap(err, "fail to write buff")
		}
		result, err := yaml.Marshal(components[c.Name])
		if err != nil {
			return errors.New("marshal result for component " + c.Name + " object in yaml format")
		}
		buff.Write(result)
		buff.WriteString("\n---\n")
		for _, t := range c.ComponentOutputsAndTraits {
			traitType := t.GetLabels()[oam.TraitTypeLabel]
			switch {
			case traitType == definition.AuxiliaryWorkload:
				buff.WriteString("## From the auxiliary workload\n")
			case traitType != "":
				fmt.Fprintf(buff, "## From the trait %s\n", traitType)
			}
			result, err := yaml.Marshal(t)
			if err != nil {
				return errors.New("marshal result for Component " + c.Name + " trait " + t.GetName() + " object in yaml format")
			}
			buff.Write(result)
			buff.WriteString("\n---\n")
		}
		buff.WriteString("\n")
	}
	for _, plc := range policies {
		_, err := fmt.Fprintf(buff, "---\n# Application(%s) -- Policy(%s)\n---\n\n", appName, plc.GetName())
		if err != nil {
			return errors.Wrap(err, "fail to write buff")
		}
		result, err := yaml.Marshal(plc)
		if err != nil {
			return errors.New("marshal result for policy " + plc.GetName() + " object in yaml format")
		}
		buff.Write(result)
		buff.WriteString("\n---\n")
	}
	return nil
}

// Placed is what an Application renders to for one of its topology policies, with the override policies of the deploy
// step that names it.
type Placed struct {
	// Topology is nil where no deploy step names one.
	Topology *v1beta1.AppPolicy
	// Overridden is set where a deploy step names no topology: the Application's own namespace on the hub.
	Overridden bool
	// Step is what the deploy step has to place, which those of its other topologies share. Nil where no deploy step does.
	Step       *policy.Step
	Components []*types.ComponentManifest
	Policies   []*unstructured.Unstructured
}

// ExecuteDryRunByTopology renders application once for each topology policy its deploy steps name, in their order, and
// once where there are none.
func (d *Option) ExecuteDryRunByTopology(ctx context.Context, application *v1beta1.Application) ([]Placed, error) {
	return d.dryRunByTopology(ctx, application, func(*v1beta1.Application, *appfile.Appfile) error { return validateComponentReads(application) })
}

// dryRunByTopology calls parsed with the whole Application once it has been, before any of it is rendered.
func (d *Option) dryRunByTopology(ctx context.Context, application *v1beta1.Application, parsed func(*v1beta1.Application, *appfile.Appfile) error) ([]Placed, error) {
	app := application.DeepCopy()
	appNs := ctx.Value(oamutil.AppDefinitionNamespace)
	if appNs == nil {
		if app.Namespace == "" {
			app.Namespace = corev1.NamespaceDefault
		}
	} else {
		app.Namespace = appNs.(string)
	}
	ctx = oamutil.SetNamespaceInCtx(ctx, app.Namespace)
	parser := appfile.NewDryRunApplicationParser(d.Client, d.Auxiliaries)
	// Reads are validated with the whole Application as it is parsed, before it
	// is rendered one step's slice at a time.
	af, err := parser.GenerateAppFileFromApp(ctx, app)
	if err != nil {
		return nil, err
	}
	if err := parsed(app, af); err != nil {
		return nil, err
	}
	var out []Placed
	render := func(topology *v1beta1.AppPolicy, overrides []v1beta1.AppPolicy, placing *policy.Step) error {
		patched, err := patchApp(app, overrides)
		if err != nil {
			return err
		}
		comps, policies, needs, err := d.executeDryRun(ctx, patched)
		if err != nil {
			return err
		}
		if placing != nil {
			placing.Components, placing.Needs = patched.Spec.Components, needs
		}
		out = append(out, Placed{Topology: topology, Overridden: placing != nil && topology == nil, Step: placing, Components: comps, Policies: policies})
		return nil
	}
	for _, wfs := range af.WorkflowSteps {
		if wfs.Type != step.DeployWorkflowStep {
			continue
		}
		spec := &step.DeployWorkflowStepSpec{}
		if wfs.Properties != nil {
			if err := utils.StrictUnmarshal(wfs.Properties.Raw, spec); err != nil {
				return nil, err
			}
		}
		topologies, overrides, err := filterPolicies(af.Policies, spec.Policies)
		if err != nil {
			return nil, err
		}
		placing := &policy.Step{App: app.Name, Policies: topologies, Dependencies: af.Dependencies}
		if len(topologies) == 0 {
			if err := render(nil, overrides, placing); err != nil {
				return nil, err
			}
		}
		for i := range topologies {
			if err := render(&topologies[i], overrides, placing); err != nil {
				return nil, err
			}
		}
	}
	if len(out) == 0 {
		if err := render(nil, nil, nil); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// ExecuteDryRunWithPolicies is similar to ExecuteDryRun func, but considers deploy workflow step and topology+override policies
func (d *Option) ExecuteDryRunWithPolicies(ctx context.Context, application *v1beta1.Application, buff *bytes.Buffer) error {
	var app *v1beta1.Application
	var compositions []string
	placed, err := d.dryRunByTopology(ctx, application, func(parsed *v1beta1.Application, af *appfile.Appfile) error {
		app, compositions = parsed, compositionNames(af.ParsedComponents)
		return writeComponentReadsNotice(buff, application)
	})
	if err != nil {
		return err
	}
	for _, p := range placed {
		name := application.Name
		switch {
		case p.Topology != nil:
			name = fmt.Sprintf("%s with topology %s", name, p.Topology.Name)
		case p.Overridden:
			name += " only with override policies"
		}
		if err := d.PrintDryRun(buff, name, p.Components, p.Policies); err != nil {
			return err
		}
	}
	return d.writeCompositions(buff, app, compositions)
}

// writeCompositions writes the application's compositions after its
// manifests: through Compositions where set, else naming each.
func (d *Option) writeCompositions(w io.Writer, app *v1beta1.Application, names []string) error {
	if len(names) == 0 {
		return nil
	}
	if d.Compositions != nil {
		return d.Compositions(w, app, names)
	}
	for _, name := range names {
		if _, err := fmt.Fprintf(w, "---\n# Application(%s) -- Composition(%s)\n---\n\n"+
			"# A composition makes calls rather than objects: run dry-run against the cluster to see them.\n\n", app.Name, name); err != nil {
			return errors.Wrap(err, "fail to write buff")
		}
	}
	return nil
}

func withoutCompositions(comps []*appfile.Component) []*appfile.Component {
	kept := make([]*appfile.Component, 0, len(comps))
	for _, c := range comps {
		if c.CapabilityCategory != types.CompositionCategory {
			kept = append(kept, c)
		}
	}
	return kept
}

func compositionNames(comps []*appfile.Component) []string {
	var names []string
	for _, c := range comps {
		if c.CapabilityCategory == types.CompositionCategory {
			names = append(names, c.Name)
		}
	}
	return names
}

func filterPolicies(policies []v1beta1.AppPolicy, policyNames []string) ([]v1beta1.AppPolicy, []v1beta1.AppPolicy, error) {
	policyMap := make(map[string]v1beta1.AppPolicy)
	for _, policy := range policies {
		policyMap[policy.Name] = policy
	}
	var topologyPolicies []v1beta1.AppPolicy
	var overridePolicies []v1beta1.AppPolicy
	for _, policyName := range policyNames {
		if policy, found := policyMap[policyName]; found {
			switch policy.Type {
			case v1alpha1.TopologyPolicyType:
				topologyPolicies = append(topologyPolicies, policy)
			case v1alpha1.OverridePolicyType:
				overridePolicies = append(overridePolicies, policy)
			}
		} else {
			return nil, nil, errors.Errorf("policy %s not found", policyName)
		}
	}
	return topologyPolicies, overridePolicies, nil
}

func patchApp(application *v1beta1.Application, overridePolicies []v1beta1.AppPolicy) (*v1beta1.Application, error) {
	app := application.DeepCopy()
	for _, policy := range overridePolicies {

		if policy.Properties == nil {
			return nil, fmt.Errorf("override policy %s must not have empty properties", policy.Name)
		}
		overrideSpec := &v1alpha1.OverridePolicySpec{}
		if err := utils.StrictUnmarshal(policy.Properties.Raw, overrideSpec); err != nil {
			return nil, errors.Wrapf(err, "failed to parse override policy %s", policy.Name)
		}
		overrideComps, err := envbinding.PatchComponents(app.Spec.Components, overrideSpec.Components, overrideSpec.Selector)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to apply override policy %s", policy.Name)
		}
		app.Spec.Components = overrideComps
	}

	return app, nil
}

// writeComponentReadsNotice lists the component reads a dry-run stands in for,
// and how each is ordered. A read in text shows as a
// placeholder, but one feeding any other type is left unchecked, and the
// definition's own default for that parameter, if it has one, shows where the
// real value would land.
func writeComponentReadsNotice(buff *bytes.Buffer, app *v1beta1.Application) error {
	if !sources.ExpressionsEnabledFor(app.GetAnnotations()) {
		return nil
	}
	var lines []string
	for _, comp := range app.Spec.Components {
		reads, err := sources.ComponentReads(comp)
		if err != nil {
			return err
		}
		for _, r := range reads {
			lines = append(lines, fmt.Sprintf("# component %s reads %s", comp.Name, r))
		}
	}
	if len(lines) == 0 {
		return nil
	}
	lines = append(lines, "# How they are ordered:")
	for _, d := range sources.Dependencies(app.Spec.Components, app.GetAnnotations()) {
		if d.Source != common.DependencySourceExpression {
			continue
		}
		where := sources.DependencyPlacement(d)
		if where == "" {
			lines = append(lines, fmt.Sprintf("#   %s dependsOn %s, beside it", d.Component, d.DependsOn))
			continue
		}
		lines = append(lines, fmt.Sprintf("#   %s reads %s in %s: the workflow orders it", d.Component, d.DependsOn, where))
	}
	_, err := fmt.Fprintf(buff, "# Component reads come from live clusters and are not resolved in a dry-run.\n"+
		"# In text they show as <placeholders>; any other value is unchecked and may show the definition's default.\n%s\n\n",
		strings.Join(lines, "\n"))
	return err
}

// validateComponentReads checks an Application's reads, when it has opted into
// expressions at all; without the opt-in, $( ) is ordinary text.
func validateComponentReads(app *v1beta1.Application) error {
	if !sources.ExpressionsEnabledFor(app.GetAnnotations()) {
		return nil
	}
	return appfile.ValidateComponentReads(app.Spec)
}

// withPlaceholders marks ctx for a render standing in for component reads, when
// app makes any. Only then: placeholder mode also prunes whatever a render
// leaves open, which in any other Application would hide a definition's fault.
func withPlaceholders(ctx context.Context, app *v1beta1.Application) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if !sources.ExpressionsEnabledFor(app.GetAnnotations()) {
		return ctx
	}
	for _, comp := range app.Spec.Components {
		if reads, err := sources.ComponentReads(comp); err == nil && len(reads) > 0 {
			return sources.WithComponentPlaceholders(ctx)
		}
	}
	return ctx
}
