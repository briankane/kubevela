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

package views

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/selection"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/apptemplate"
	"github.com/oam-dev/kubevela/pkg/apptemplate/registry"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/schema"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// Templates are the Application templates the project in ns may install, each at its newest release, without their
// schemas and readmes.
func (v *Views) Templates(ctx context.Context, ns string) ([]views.Template, error) {
	named, err := labels.NewRequirement(oam.LabelTemplateName, selection.Exists, nil)
	if err != nil {
		return nil, err
	}
	found, err := v.templates(ctx, ns, *named)
	if err != nil {
		return nil, err
	}
	out := make([]views.Template, 0, len(found))
	for _, name := range slices.Sorted(maps.Keys(found)) {
		t := found[name]
		newest, _ := registry.Newest(t.versions)
		out = append(out, t.at(ns, newest))
	}
	return out, nil
}

// Template is one of them, <home>.<name>, or one version of it, <home>.<name>-v<version>, with its schema and readme.
func (v *Views) Template(ctx context.Context, ns, name string) (*views.Template, error) {
	missing := apierrors.NewNotFound(views.SchemeGroupVersion.WithResource("templates").GroupResource(), name)
	asked, ok := strings.CutPrefix(name, access.QualifiedName(oam.SystemDefinitionNamespace, ""))
	if !ok {
		return nil, missing
	}
	// A name can have "-v" in it too, so each place it could end is tried.
	may := []string{asked}
	for i := range asked {
		if strings.HasPrefix(asked[i:], "-v") {
			may = append(may, asked[:i])
		}
	}
	among, err := labels.NewRequirement(oam.LabelTemplateName, selection.In, may)
	if err != nil {
		return nil, missing //nolint:nilerr // not a name a template can have
	}
	found, err := v.templates(ctx, ns, *among)
	if err != nil {
		return nil, err
	}
	for _, n := range may {
		t := found[n]
		if t == nil {
			continue
		}
		version, _ := registry.Newest(t.versions)
		if n != asked {
			i := slices.IndexFunc(t.versions, func(version string) bool { return tenancy.RevisionName(n, version) == asked })
			if i < 0 {
				continue
			}
			version = t.versions[i]
		}
		out, files := t.at(ns, version), t.revisions[version].Spec.Template.Files
		out.Spec.Readme = files["README.md"]
		if out.Spec.Schema, out.Spec.UISchema, err = parameterSchemas(ctx, files); err != nil {
			klog.ErrorS(err, "no parameter schema for a template", "template", n, "version", version)
		}
		return &out, nil
	}
	return nil, missing
}

// publishedTemplate is a template the project may install, with its versions, newest first.
type publishedTemplate struct {
	name, granted string
	versions      []string
	revisions     map[string]*v1alpha1.ApplicationTemplateRevision
}

func (v *Views) templates(ctx context.Context, ns string, which labels.Requirement) (map[string]*publishedTemplate, error) {
	s, err := v.scope(ctx, ns)
	if err != nil || s.nothing {
		return nil, err
	}
	var revs v1alpha1.ApplicationTemplateRevisionList
	if err := v.Client.List(hub(ctx), &revs, client.InNamespace(oam.SystemDefinitionNamespace),
		client.MatchingLabelsSelector{Selector: labels.NewSelector().Add(which)}); err != nil {
		if meta.IsNoMatchError(err) {
			return nil, nil
		}
		return nil, err
	}
	out, refused := map[string]*publishedTemplate{}, map[string]bool{}
	for i := range revs.Items {
		rev := &revs.Items[i]
		name := rev.Labels[oam.LabelTemplateName]
		if refused[name] {
			continue
		}
		if out[name] == nil {
			ok, why, err := v.may(ctx, s, v1alpha1.Group, "applicationtemplates", access.QualifiedName(oam.SystemDefinitionNamespace, name))
			if err != nil {
				return nil, err
			}
			if !ok {
				refused[name] = true
				continue
			}
			out[name] = &publishedTemplate{name: name, granted: why, revisions: map[string]*v1alpha1.ApplicationTemplateRevision{}}
		}
		out[name].revisions[rev.Spec.Version] = rev
	}
	for name, t := range out {
		if t.versions = registry.NewestFirst(slices.Collect(maps.Keys(t.revisions))); len(t.versions) == 0 {
			delete(out, name)
		}
	}
	return out, nil
}

// at is what ns is told of a version of the template: what it is, never its code.
func (t *publishedTemplate) at(ns, version string) views.Template {
	rev := t.revisions[version]
	about := rev.Spec.Template
	return views.Template{
		TypeMeta: metav1.TypeMeta{APIVersion: views.SchemeGroupVersion.String(), Kind: "Template"},
		ObjectMeta: metav1.ObjectMeta{Name: access.QualifiedName(oam.SystemDefinitionNamespace, t.name), Namespace: ns,
			CreationTimestamp: rev.CreationTimestamp},
		Spec: views.TemplateSpec{Home: oam.SystemDefinitionNamespace, Name: t.name, Version: version, Versions: t.versions, Title: about.Title,
			Description: about.Description, Category: about.Category, Tags: about.Tags, Icon: about.Icon, Granted: t.granted},
	}
}

func parameterSchemas(ctx context.Context, files map[string]string) (openAPI, ui *runtime.RawExtension, err error) {
	src, err := apptemplate.Source(files)
	if err != nil {
		return nil, nil, err
	}
	schemas, err := schema.GenerateParameterSchemas(ctx, src)
	if err != nil {
		return nil, nil, err
	}
	raw, err := json.Marshal(schemas.OpenAPI)
	if err != nil {
		return nil, nil, err
	}
	hints, err := json.Marshal(schemas.UI)
	if err != nil {
		return nil, nil, err
	}
	return &runtime.RawExtension{Raw: raw}, &runtime.RawExtension{Raw: hints}, nil
}
