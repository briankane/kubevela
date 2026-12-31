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
	"slices"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/dynamic"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	"github.com/kubevela/pkg/cue/cuex"

	commontypes "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	pkgdef "github.com/oam-dev/kubevela/pkg/definition"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	addonutil "github.com/oam-dev/kubevela/pkg/utils/addon"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/filters"
	"github.com/oam-dev/kubevela/references/docgen"
)

// openViews and workingNamespace are what a command reads the project's definitions with, replaced in tests.
var (
	openViews = func(c common.Args) (dynamic.Interface, error) {
		cfg, err := c.GetConfig()
		if err != nil {
			return nil, err
		}
		return viewsClient(cfg)
	}
	workingNamespace = currentNamespace
)

// viewKinds are the kinds of definition the view lists, in the order a name is looked for.
var viewKinds = []struct {
	view, kind string
	cap        types.CapType
}{
	{"component", v1beta1.ComponentDefinitionKind, types.TypeComponentDefinition},
	{"trait", v1beta1.TraitDefinitionKind, types.TypeTrait},
	{"workflowstep", v1beta1.WorkflowStepDefinitionKind, types.TypeWorkflowStep},
	{"policy", v1beta1.PolicyDefinitionKind, types.TypePolicy},
	{"source", v1beta1.SourceDefinitionKind, types.TypeSource},
}

// projectDefinition is a definition the project may use, as the view tells of it. Object is it in the shape of the
// definition itself, without its code, so a listing reads either alike.
type projectDefinition struct {
	Object unstructured.Unstructured
	view   string
	cap    types.CapType
}

// mayReadDefinitions says whether the person's own access reads the definitions installed in ns, code included.
func mayReadDefinitions(ctx context.Context, c client.Reader, ns string) (bool, error) {
	err := c.List(ctx, &v1beta1.ComponentDefinitionList{}, client.InNamespace(ns), client.Limit(1))
	if apierrors.IsForbidden(err) {
		return false, nil
	}
	return err == nil, err
}

// projectDefinitions are the definitions the project in ns may use, or served false where the hub has no such view,
// or gives the person none of it while their own access reads the definitions anyway.
func projectDefinitions(ctx context.Context, c common.Args, ns string) (defs []projectDefinition, served bool, err error) {
	dc, err := openViews(c)
	if err != nil {
		if errors.Is(err, errViewsNotServed) {
			return nil, false, nil
		}
		return nil, false, err
	}
	list, err := dc.Resource(viewsGroupVersion.WithResource("definitions")).Namespace(ns).List(ctx, metav1.ListOptions{})
	switch {
	case err == nil:
	case apierrors.IsForbidden(err), apierrors.IsNotFound(err):
		cli, cerr := c.GetClient()
		if cerr != nil {
			return nil, false, cerr
		}
		may, merr := mayReadDefinitions(ctx, cli, types.DefaultKubeVelaNS)
		if merr != nil {
			return nil, false, merr
		}
		if may {
			return nil, false, nil
		}
		return nil, false, noRoleIn(ns, err)
	default:
		return nil, false, err
	}
	for i := range list.Items {
		defs = append(defs, readView(&list.Items[i]))
	}
	return defs, true, nil
}

// errNoDefinitions is for someone neither the hub's definitions nor its views are open to.
func errNoDefinitions() error {
	return fmt.Errorf("you may not read the definitions in %s, and this hub does not say what a project may use", types.DefaultKubeVelaNS)
}

func noRoleIn(ns string, err error) error {
	return fmt.Errorf("you have no role in %s: choose one of your projects with vela project use: %w", ns, err)
}

func readView(u *unstructured.Unstructured) projectDefinition {
	str := func(path ...string) string {
		s, _, _ := unstructured.NestedString(u.Object, append([]string{"spec"}, path...)...)
		return s
	}
	d := projectDefinition{view: u.GetName()}
	spec := map[string]interface{}{}
	set := func(field, value string) {
		if value != "" {
			spec[field] = value
		}
	}
	set("crate", str("module"))
	set("apiVersion", str("apiVersion"))
	set("version", str("version"))
	if abstract, _, _ := unstructured.NestedBool(u.Object, "spec", "abstract"); abstract {
		spec["abstract"] = true
	}
	if to, ok, _ := unstructured.NestedSlice(u.Object, "spec", "appliesTo"); ok {
		spec["appliesToWorkloads"] = to
	}
	if _, ok, _ := unstructured.NestedMap(u.Object, "spec", "workload"); ok {
		spec["workload"] = map[string]interface{}{"type": str("workload", "type"),
			"definition": map[string]interface{}{"apiVersion": str("workload", "apiVersion"), "kind": str("workload", "kind")}}
	}
	d.Object = unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": v1beta1.SchemeGroupVersion.String(), "spec": spec}}
	for _, k := range viewKinds {
		if k.view == str("kind") {
			d.Object.SetKind(k.kind)
			d.cap = k.cap
		}
	}
	d.Object.SetName(str("name"))
	d.Object.SetNamespace(str("home"))
	d.Object.SetLabels(u.GetLabels())
	d.Object.SetAnnotations(u.GetAnnotations())
	if addon := str("addon"); addon != "" {
		d.Object.SetOwnerReferences([]metav1.OwnerReference{{APIVersion: v1beta1.SchemeGroupVersion.String(), Kind: v1beta1.ApplicationKind, Name: addonutil.Addon2AppName(addon)}})
	}
	return d
}

// definitionsOf are the definitions of a type, from one namespace or, without one, any, that every filter keeps.
func definitionsOf(defs []projectDefinition, definitionType, home string, keep ...filters.Filter) ([]unstructured.Unstructured, error) {
	kind := ""
	if definitionType != "" {
		var ok bool
		if kind, ok = pkgdef.DefinitionTypeToKind[definitionType]; !ok {
			return nil, fmt.Errorf("invalid definition type %s", definitionType)
		}
	}
	var out []unstructured.Unstructured
	for _, d := range defs {
		if (kind != "" && d.Object.GetKind() != kind) || (home != "" && d.Object.GetNamespace() != home) {
			continue
		}
		if slices.ContainsFunc(keep, func(f filters.Filter) bool { return !f(d.Object) }) {
			continue
		}
		out = append(out, d.Object)
	}
	return out, nil
}

func definitionID(d unstructured.Unstructured) string {
	return d.GetKind() + "/" + d.GetNamespace() + "/" + d.GetName()
}

// named are the definitions a name names, in the order it is looked for: the project's own before the hub's.
func named(defs []projectDefinition, name string) []projectDefinition {
	is := byDefinitionName(name)
	var own, hub []projectDefinition
	for _, k := range viewKinds {
		for _, d := range defs {
			if d.Object.GetKind() != k.kind || !is(d.Object) {
				continue
			}
			if d.Object.GetNamespace() == types.DefaultKubeVelaNS {
				hub = append(hub, d)
			} else {
				own = append(own, d)
			}
		}
	}
	return append(own, hub...)
}

func getView(ctx context.Context, c common.Args, ns, name string) (*unstructured.Unstructured, error) {
	dc, err := openViews(c)
	if err != nil {
		return nil, err
	}
	return dc.Resource(viewsGroupVersion.WithResource("definitions")).Namespace(ns).Get(ctx, name, metav1.GetOptions{})
}

// givenCapabilities are the capabilities named, or all of them for no name, as the project in ns is told of them.
// They are nil for someone whose own access reads the hub's definitions, whose docs come from the definitions' code.
func givenCapabilities(ctx context.Context, c common.Args, ns, name string, rev int64, version string) ([]types.Capability, error) {
	cli, err := c.GetClient()
	if err != nil {
		return nil, err
	}
	if may, err := mayReadDefinitions(ctx, cli, types.DefaultKubeVelaNS); err != nil || may {
		return nil, err
	}
	defs, served, err := projectDefinitions(ctx, c, ns)
	if err != nil {
		return nil, err
	}
	if !served {
		return nil, errNoDefinitions()
	}
	if name != "" {
		found := named(defs, name)
		if len(found) == 0 {
			if refs := referencesTo(defs, name); len(refs) > 0 {
				return nil, fmt.Errorf("could not find %s in namespace %s, or %s: did you mean %s?", name, ns, types.DefaultKubeVelaNS, strings.Join(refs, " or "))
			}
			return nil, fmt.Errorf("could not find %s in namespace %s, or %s", name, ns, types.DefaultKubeVelaNS)
		}
		if rev != 0 || version != "" {
			return nil, fmt.Errorf("reading a revision of %s needs access to the definitions in %s: without --revision you see it as it is now", name, found[0].Object.GetNamespace())
		}
		defs = found[:1]
	}
	// A parameter schema imports nothing, and someone here need not be allowed to list the hub's packages.
	cuex.EnableExternalPackageForDefaultCompiler = false
	cuex.EnableExternalPackageWatchForDefaultCompiler = false
	out := []types.Capability{}
	for _, d := range defs {
		// The docs site has no page for a source.
		if name == "" && d.cap == types.TypeSource {
			continue
		}
		u, err := getView(ctx, c, ns, d.view)
		if err != nil {
			return nil, err
		}
		var schema []byte
		if s, ok, _ := unstructured.NestedMap(u.Object, "spec", "schema"); ok {
			if schema, err = json.Marshal(s); err != nil {
				return nil, err
			}
		}
		template, err := docgen.ParameterTemplate(schema)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", d.Object.GetName(), err)
		}
		applies, _, _ := unstructured.NestedStringSlice(d.Object.Object, "spec", "appliesToWorkloads")
		out = append(out, types.Capability{Name: d.Object.GetName(), Namespace: d.Object.GetNamespace(), Type: d.cap,
			Category: types.CUECategory, CueTemplate: template, AppliesTo: applies, Labels: d.Object.GetLabels(),
			Description: docgen.GetDescription(d.Object.GetAnnotations()), Example: docgen.GetExample(d.Object.GetAnnotations())})
	}
	return out, nil
}

// keptFrom says whether the hub tells the project in ns that it may not use a definition the person has just read
// with their own access. A hub that does not say is no reason to fail what they asked for.
func keptFrom(ctx context.Context, c common.Args, ns, name string) bool {
	defs, served, err := projectDefinitions(ctx, c, ns)
	return err == nil && served && len(named(defs, name)) == 0
}

// referencesTo are the crate references whose last part is name.
func referencesTo(defs []projectDefinition, name string) []string {
	var refs []string
	for i := range defs {
		if ref, ok := pkgdef.CrateReference(&defs[i].Object); ok && strings.HasSuffix(ref, "/"+name) && !slices.Contains(refs, ref) {
			refs = append(refs, ref)
		}
	}
	slices.Sort(refs)
	return refs
}

// viewWithoutCode writes out what the project is told of the one definition named.
func viewWithoutCode(ctx context.Context, c common.Args, ns, home, definitionType, name string) (string, error) {
	defs, served, err := projectDefinitions(ctx, c, ns)
	if err != nil {
		return "", err
	}
	if !served {
		return "", errNoDefinitions()
	}
	kept, err := definitionsOf(defs, definitionType, home)
	if err != nil {
		return "", err
	}
	var found []projectDefinition
	for _, d := range named(defs, name) {
		if slices.ContainsFunc(kept, func(u unstructured.Unstructured) bool { return definitionID(u) == definitionID(d.Object) }) {
			found = append(found, d)
		}
	}
	switch len(found) {
	case 0:
		return "", errors.New("definition not found")
	case 1:
	default:
		var which []string
		for _, d := range found {
			which = append(which, d.Object.GetKind()+" in "+d.Object.GetNamespace())
		}
		return "", fmt.Errorf("found %d definitions, choose one with --type or --namespace: %s", len(found), strings.Join(which, ", "))
	}
	u, err := getView(ctx, c, ns, found[0].view)
	if err != nil {
		return "", err
	}
	b, err := yaml.Marshal(u.Object["spec"])
	return "# Its code is not shown: you may not read the definitions in " + found[0].Object.GetNamespace() + ".\n" + string(b), err
}

// workloadOf is what a component runs, as its listing names it.
func workloadOf(c client.Client, d unstructured.Unstructured) string {
	if t, _, _ := unstructured.NestedString(d.Object, "spec", "workload", "type"); t != "" {
		return t
	}
	var gvk commontypes.WorkloadGVK
	gvk.APIVersion, _, _ = unstructured.NestedString(d.Object, "spec", "workload", "definition", "apiVersion")
	gvk.Kind, _, _ = unstructured.NestedString(d.Object, "spec", "workload", "definition", "kind")
	if ref, err := oamutil.ConvertWorkloadGVK2Definition(c.RESTMapper(), gvk); err == nil {
		return ref.Name
	}
	return gvk.Kind
}
