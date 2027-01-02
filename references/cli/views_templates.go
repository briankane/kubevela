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
	"fmt"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/dynamic"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/schema/form"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	uischema "github.com/oam-dev/kubevela/pkg/utils/schema"
)

// installableTemplates are the templates the project in ns, or the one the person is working in for no ns, may install,
// for someone the hub's own are not open to. refused is what they were told, for a hub that does not say.
func installableTemplates(ctx context.Context, f velacmd.Factory, ns string, refused error) ([]views.Template, dynamic.ResourceInterface, string, error) {
	dc, args, err := hubViews(f)
	if err != nil {
		return nil, nil, "", viewOr(refused, err)
	}
	if ns == "" {
		ns = workingNamespace(args)
	}
	view := dc.Resource(viewsGroupVersion.WithResource("templates")).Namespace(ns)
	list, err := view.List(ctx, metav1.ListOptions{})
	switch {
	case apierrors.IsNotFound(err): // an older hub, or templates are off
		return nil, nil, "", refused
	case apierrors.IsForbidden(err):
		return nil, nil, "", noRoleIn(ns, err)
	case err != nil:
		return nil, nil, "", err
	}
	out := make([]views.Template, len(list.Items))
	for i := range list.Items {
		if err := runtime.DefaultUnstructuredConverter.FromUnstructured(list.Items[i].Object, &out[i]); err != nil {
			return nil, nil, "", err
		}
	}
	return out, view, ns, nil
}

// installableTemplate is one version of a template as the project in ns is told of it: without its code.
func installableTemplate(ctx context.Context, f velacmd.Factory, ns, name, version string, refused error) (*shownTemplate, error) {
	all, view, ns, err := installableTemplates(ctx, f, ns, refused)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(all, func(t views.Template) bool { return t.Spec.Name == name })
	if i < 0 {
		return nil, fmt.Errorf("there is no template %s that namespace %s may install: see vela template list --project %s", name, ns, ns)
	}
	t := all[i]
	if version == "" {
		version = t.Spec.Version
	}
	if !slices.Contains(t.Spec.Versions, version) {
		return nil, fmt.Errorf("version %s of template %s is not published to this hub, which has %s", version, name, strings.Join(t.Spec.Versions, ", "))
	}
	u, err := view.Get(ctx, access.QualifiedName(t.Spec.Home, tenancy.RevisionName(name, version)), metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(u.Object, &t); err != nil {
		return nil, err
	}
	out := &shownTemplate{name: name, version: version, from: "the hub", versions: t.Spec.Versions, spec: v1alpha1.ApplicationTemplateSpec{
		Title: t.Spec.Title, Description: t.Spec.Description, Category: t.Spec.Category, Tags: t.Spec.Tags, Icon: t.Spec.Icon,
		Files: map[string]string{"README.md": t.Spec.Readme}}}
	out.parameters = func(context.Context) (*openapi3.Schema, uischema.UISchema, error) {
		if t.Spec.Schema == nil {
			return nil, nil, fmt.Errorf("the hub could not work them out")
		}
		s := &openapi3.Schema{}
		if err := json.Unmarshal(t.Spec.Schema.Raw, s); err != nil {
			return nil, nil, err
		}
		if t.Spec.UISchema == nil {
			return s, form.FromOpenAPI(s), nil
		}
		var asks uischema.UISchema
		err := json.Unmarshal(t.Spec.UISchema.Raw, &asks)
		return s, asks, err
	}
	return out, nil
}

// renderAsProject has the hub render app as the project of its namespace, and returns the Render.
func renderAsProject(ctx context.Context, dc dynamic.Interface, ns string, app *v1beta1.Application) (*unstructured.Unstructured, error) {
	spec, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&app.Spec)
	if err != nil {
		return nil, err
	}
	in := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": viewsGroupVersion.String(), "kind": "Render", "spec": spec}}
	in.SetName(app.Name)
	in.SetNamespace(ns)
	in.SetLabels(app.Labels)
	in.SetAnnotations(app.Annotations)
	return dc.Resource(viewsGroupVersion.WithResource("renders")).Namespace(ns).Create(ctx, in, metav1.CreateOptions{})
}

// renderedObjects are the objects app makes, rendered by the hub for someone who may not read its template.
func renderedObjects(ctx context.Context, f velacmd.Factory, app *v1beta1.Application, refused error) ([]interface{}, error) {
	dc, _, err := hubViews(f)
	if err != nil {
		return nil, viewOr(refused, err)
	}
	out, err := renderAsProject(ctx, dc, app.Namespace, app)
	if err != nil {
		return nil, err
	}
	rendered, _, err := unstructured.NestedSlice(out.Object, "status", "objects")
	objects := make([]interface{}, 0, len(rendered))
	for _, r := range rendered {
		if m, ok := r.(map[string]interface{}); ok {
			objects = append(objects, m["object"])
		}
	}
	return objects, err
}
