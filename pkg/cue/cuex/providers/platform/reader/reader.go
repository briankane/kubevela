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

// Package reader implements vela/platform's Catalogue. It sits apart from the
// provider because pkg/schema and pkg/crate reach back into pkg/cue/cuex, which
// imports the provider; nothing on that path imports this package.
package reader

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	defv2alpha1 "github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	v2engine "github.com/oam-dev/kubevela/pkg/definition/structured/engine"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/kubevela/pkg/util/singleton"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/crate"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/platform"
	pkgdef "github.com/oam-dev/kubevela/pkg/definition"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/schema"
)

// Catalogue reads the hub's installed definitions and crates.
type Catalogue struct {
	// Client is the cluster they are read from; nil is the process's.
	Client client.Client
}

var _ platform.Catalogue = Catalogue{}

func (c Catalogue) client() client.Client {
	if c.Client != nil {
		return c.Client
	}
	return singleton.KubeClient.Get()
}

// Definitions reads the definitions in matches, by the name an Application
// writes.
func (c Catalogue) Definitions(ctx context.Context, in platform.DefinitionsVars) ([]platform.Definition, error) {
	kind, err := platform.KindOf(in.Type)
	if err != nil {
		return nil, err
	}
	l := &unstructured.UnstructuredList{}
	l.SetGroupVersionKind(v1beta1.SchemeGroupVersion.WithKind(kind + "List"))
	if err := c.client().List(ctx, l, client.InNamespace(in.Namespace), client.MatchingLabels(in.Labels),
		client.Limit(int64(platform.MaxListItems))); err != nil {
		return nil, fmt.Errorf("list %s definitions in %s: %w", in.Type, in.Namespace, err)
	}
	if l.GetContinue() != "" {
		return nil, fmt.Errorf("namespace %s has more than %d %s definitions that match, the most one call may return; narrow it with labels",
			in.Namespace, platform.MaxListItems, in.Type)
	}
	out := make([]platform.Definition, 0, len(l.Items))
	for i := range l.Items {
		out = append(out, describe(in.Type, &l.Items[i]))
	}
	v2, err := c.v2Definitions(ctx, in, kind)
	if err != nil {
		return nil, err
	}
	if len(out)+len(v2) > platform.MaxListItems {
		return nil, fmt.Errorf("namespace %s has more than %d %s definitions that match, the most one call may return; narrow it with labels",
			in.Namespace, platform.MaxListItems, in.Type)
	}
	out = append(out, v2...)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Definition reads one definition and the schema of its parameters.
func (c Catalogue) Definition(ctx context.Context, in platform.DefinitionVars) (*platform.DefinitionResult, error) {
	kind, err := platform.KindOf(in.Type)
	if err != nil {
		return nil, err
	}
	if strings.Contains(in.Name, "@") {
		return nil, fmt.Errorf("name %q has a version: only the installed definition can be read, so leave out the version", in.Name)
	}
	obj := &unstructured.Unstructured{}
	obj.SetGroupVersionKind(v1beta1.SchemeGroupVersion.WithKind(kind))
	err = c.client().Get(ctx, client.ObjectKey{Namespace: in.Namespace, Name: naming.DefinitionNameOf(in.Name)}, obj)
	switch {
	case apierrors.IsNotFound(err):
		return c.v2Definition(ctx, in, kind)
	case err != nil:
		return nil, fmt.Errorf("read %s definition %s/%s: %w", in.Type, in.Namespace, in.Name, err)
	}
	out := &platform.DefinitionResult{Definition: describe(in.Type, obj), Found: true}
	template, isCUE, _ := unstructured.NestedString(obj.Object, "spec", "schematic", "cue", "template")
	extends, _, _ := unstructured.NestedString(obj.Object, "spec", "extends")
	switch {
	case !isCUE:
		out.Message = "the definition is not written in CUE, so its parameters cannot be read"
		return out, nil
	case extends != "":
		out.Message = fmt.Sprintf("the definition extends %s, and its parameters are composed with that one's when it renders", extends)
		return out, nil
	}
	params, required, _, warning, err := schema.DescribeParameters(ctx, template)
	if err != nil {
		reason, _, _ := strings.Cut(err.Error(), "\n")
		out.Message = "its parameters cannot be read: " + reason
		return out, nil
	}
	out.Parameters, out.Required, out.Message = params, required, warning
	return out, nil
}

// Crates reads the installed crates. A definition outside the system namespace
// is left out, and so is a crate that has nothing else: anyone who can create
// a definition can label it as a crate's.
func (c Catalogue) Crates(ctx context.Context) ([]platform.Crate, error) {
	installed, err := crate.ListInstalled(ctx, c.client())
	if err != nil {
		return nil, err
	}
	out := make([]platform.Crate, 0, len(installed))
	for _, in := range installed {
		cr := platform.Crate{Name: in.Name, Version: in.Version, Registry: in.Registry, Lines: make([]platform.CrateLine, 0, len(in.Lines))}
		if in.InstalledBy != nil {
			cr.Addon = in.InstalledBy.Addon
		}
		for _, l := range in.Lines {
			line := platform.CrateLine{APIVersion: l.APIVersion, State: string(l.State), Definitions: make([]string, 0, len(l.Definitions))}
			for _, d := range l.Definitions {
				if d.Namespace == oam.SystemDefinitionNamespace {
					line.Definitions = append(line.Definitions, d.Name)
				}
			}
			if len(l.Definitions) > 0 && len(line.Definitions) == 0 {
				continue
			}
			cr.Lines = append(cr.Lines, line)
		}
		if len(cr.Lines) == 0 && cr.Version == "" {
			continue
		}
		out = append(out, cr)
	}
	return out, nil
}

// v2Definitions are the Definitions 2.0 Definitions in matches whose role is
// kind; none where their CRD is absent.
func (c Catalogue) v2Definitions(ctx context.Context, in platform.DefinitionsVars, kind string) ([]platform.Definition, error) {
	role := roles.V2Role(strings.ToLower(kind) + "s")
	l := &defv2alpha1.DefinitionList{}
	if err := c.client().List(ctx, l, client.InNamespace(in.Namespace), client.MatchingLabels(in.Labels),
		client.Limit(int64(platform.MaxListItems))); err != nil {
		if meta.IsNoMatchError(err) || runtime.IsNotRegisteredError(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("list %s Definitions in %s: %w", in.Type, in.Namespace, err)
	}
	var out []platform.Definition
	for i := range l.Items {
		if l.Items[i].Spec.Role != role {
			continue
		}
		d, err := describeV2(in.Type, &l.Items[i])
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

// v2Definition reads a Definitions 2.0 Definition whose role is kind, and the
// schema of its parameters from its program; nil when there is none.
func (c Catalogue) v2Definition(ctx context.Context, in platform.DefinitionVars, kind string) (*platform.DefinitionResult, error) {
	d := &defv2alpha1.Definition{}
	err := c.client().Get(ctx, client.ObjectKey{Namespace: in.Namespace, Name: naming.DefinitionNameOf(in.Name)}, d)
	switch {
	case apierrors.IsNotFound(err), meta.IsNoMatchError(err), runtime.IsNotRegisteredError(err):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("read %s Definition %s/%s: %w", in.Type, in.Namespace, in.Name, err)
	}
	if d.Spec.Role != roles.V2Role(strings.ToLower(kind)+"s") {
		return nil, nil
	}
	described, err := describeV2(in.Type, d)
	if err != nil {
		return nil, err
	}
	out := &platform.DefinitionResult{Definition: described, Found: true}
	program, err := v2engine.Program(&d.Spec)
	if err != nil {
		reason, _, _ := strings.Cut(err.Error(), "\n")
		out.Message = "its parameters cannot be read: " + reason
		return out, nil
	}
	params, required, _, warning, err := schema.DescribeParameters(ctx, program)
	if err != nil {
		reason, _, _ := strings.Cut(err.Error(), "\n")
		out.Message = "its parameters cannot be read: " + reason
		return out, nil
	}
	out.Parameters, out.Required, out.Message = params, required, warning
	return out, nil
}

// describeV2 is a Definition as a legacy one is described, its description
// from its header.
func describeV2(defType string, d *defv2alpha1.Definition) (platform.Definition, error) {
	raw, err := runtime.DefaultUnstructuredConverter.ToUnstructured(d)
	if err != nil {
		return platform.Definition{}, err
	}
	out := describe(defType, &unstructured.Unstructured{Object: raw})
	if out.Description == "" && d.Spec.Header != nil {
		var h struct {
			Description string `json:"description"`
		}
		_ = json.Unmarshal(d.Spec.Header.Raw, &h)
		out.Description = h.Description
	}
	return out, nil
}

func describe(defType string, obj *unstructured.Unstructured) platform.Definition {
	d := platform.Definition{
		Name: obj.GetName(), ObjectName: obj.GetName(), Type: defType, Namespace: obj.GetNamespace(), Labels: map[string]string{},
		Description: obj.GetAnnotations()[types.AnnoDefinitionDescription],
		Deprecated:  oam.LifecycleOf(obj.GetLabels(), obj.GetAnnotations()).Deprecated,
	}
	if ref, ok := pkgdef.CrateReference(obj); ok {
		d.Name = ref
	}
	for k, v := range obj.GetLabels() {
		d.Labels[k] = v
	}
	d.Version, _, _ = unstructured.NestedString(obj.Object, "spec", "version")
	d.Revision, _, _ = unstructured.NestedString(obj.Object, "status", "latestRevision", "name")
	return d
}
