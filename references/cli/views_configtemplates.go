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

	"github.com/getkin/kin-openapi/openapi3"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/dynamic"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/pkg/access"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/config"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func factoryArgs(f velacmd.Factory) (common.Args, error) {
	args := common.Args{Schema: common.Scheme}
	if err := args.SetConfig(f.Config()); err != nil {
		return args, err
	}
	args.SetClient(f.Client())
	return args, nil
}

func hubViews(f velacmd.Factory) (dynamic.Interface, common.Args, error) {
	args, err := factoryArgs(f)
	if err != nil {
		return nil, args, err
	}
	dc, err := openViews(args)
	return dc, args, err
}

// templateView is the hub's view of the Config templates usable from ns, or from the project the person is working
// in for no ns, with that namespace.
func templateView(f velacmd.Factory, ns string) (dynamic.ResourceInterface, string, error) {
	dc, args, err := hubViews(f)
	if err != nil {
		return nil, "", err
	}
	if ns == "" {
		ns = workingNamespace(args)
	}
	return dc.Resource(viewsGroupVersion.WithResource("configtemplates")).Namespace(ns), ns, nil
}

func usableTemplates(ctx context.Context, f velacmd.Factory, ns string, refused error) ([]views.ConfigTemplate, dynamic.ResourceInterface, error) {
	view, ns, err := templateView(f, ns)
	if err != nil {
		return nil, nil, viewOr(refused, err)
	}
	list, err := view.List(ctx, metav1.ListOptions{})
	if apierrors.IsForbidden(err) {
		return nil, nil, noRoleIn(ns, err)
	}
	if err != nil {
		return nil, nil, err
	}
	out := make([]views.ConfigTemplate, len(list.Items))
	for i := range list.Items {
		if err := runtime.DefaultUnstructuredConverter.FromUnstructured(list.Items[i].Object, &out[i]); err != nil {
			return nil, nil, err
		}
	}
	return out, view, nil
}

// usableTemplateRows are the templates usable from ns, for someone who may not list them where they are.
func usableTemplateRows(ctx context.Context, f velacmd.Factory, ns, mode string, refused error) ([]templateRow, error) {
	found, _, err := usableTemplates(ctx, f, ns, refused)
	if err != nil {
		return nil, err
	}
	var rows []templateRow
	for _, t := range found {
		source := sourceCRD
		if t.Spec.Legacy {
			source = sourceLegacy
		}
		if (mode == configModeCRD && t.Spec.Legacy) || (mode == configModeLegacy && !t.Spec.Legacy) {
			continue
		}
		rows = append(rows, templateRow{namespace: t.Spec.Home, name: t.Spec.Name, alias: t.Spec.Alias, scope: t.Spec.Scope,
			sensitive: t.Spec.Sensitive, source: source, created: t.CreationTimestamp.Time})
	}
	return rows, nil
}

// usableTemplate is the template name in home, or the nearest of that name for no home, as ns is told of it: its
// properties and not its CUE. A template ns may not use is one that is not there.
func usableTemplate(ctx context.Context, f velacmd.Factory, ns, home, name string, refused error) (*config.Template, error) {
	found, view, err := usableTemplates(ctx, f, ns, refused)
	if err != nil {
		return nil, err
	}
	for _, t := range found {
		if t.Spec.Name != name || (home != "" && t.Spec.Home != home) {
			continue
		}
		u, err := view.Get(ctx, t.Name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		out := &config.Template{NamespacedName: config.NamespacedName{Namespace: t.Spec.Home, Name: name}, Alias: t.Spec.Alias,
			Description: t.Spec.Description, Scope: t.Spec.Scope, Sensitive: t.Spec.Sensitive, CreateTime: t.CreationTimestamp.Time}
		schema, ok, _ := unstructured.NestedMap(u.Object, "spec", "schema")
		if !ok {
			return out, nil
		}
		b, err := json.Marshal(schema)
		if err != nil {
			return nil, err
		}
		out.Schema = &openapi3.Schema{}
		return out, json.Unmarshal(b, out.Schema)
	}
	return nil, config.ErrTemplateNotFound
}

// configOfUsableTemplate is the config to write from a template whose CUE the person may not read: its properties are
// checked against the template's schema, and KubeVela renders it.
func configOfUsableTemplate(ctx context.Context, f velacmd.Factory, home, name string, options CreateConfigCommandOptions, refused error) (*config.Config, error) {
	template, err := usableTemplate(ctx, f, options.Namespace, home, name, refused)
	if err != nil {
		return nil, err
	}
	if template.Schema != nil {
		b, err := json.Marshal(options.Properties)
		if err != nil {
			return nil, err
		}
		given := map[string]interface{}{}
		if err := json.Unmarshal(b, &given); err != nil {
			return nil, err
		}
		if err := template.Schema.VisitJSON(given, openapi3.MultiErrors()); err != nil {
			return nil, fmt.Errorf("the properties do not fit the template %s/%s: %w", home, name, config.SchemaProblems(err))
		}
	}
	return &config.Config{Template: *template, Metadata: config.Metadata{
		NamespacedName: config.NamespacedName{Name: options.Name, Namespace: options.Namespace},
		Properties:     options.Properties, Alias: options.Alias, Description: options.Description}}, nil
}

// writeConfigOnHub has the hub write a Config from a sensitive template, and the Secret holding its properties, for
// someone who may not write Secrets.
func writeConfigOnHub(ctx context.Context, f velacmd.Factory, home, name string, options CreateConfigCommandOptions, refused error) error {
	dc, _, err := hubViews(f)
	if err != nil {
		return viewOr(refused, err)
	}
	properties, err := json.Marshal(options.Properties)
	if err != nil {
		return err
	}
	in, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&views.Config{
		TypeMeta:   metav1.TypeMeta{APIVersion: viewsGroupVersion.String(), Kind: "Config"},
		ObjectMeta: metav1.ObjectMeta{Name: options.Name, Namespace: options.Namespace},
		Spec: views.ConfigSpec{Template: access.QualifiedName(home, name), Properties: &runtime.RawExtension{Raw: properties},
			Alias: options.Alias, Description: options.Description}})
	if err != nil {
		return err
	}
	_, err = dc.Resource(viewsGroupVersion.WithResource("configs")).Namespace(options.Namespace).Create(ctx, &unstructured.Unstructured{Object: in}, metav1.CreateOptions{})
	return err
}

type destinationNames map[string]string

// GetClusterName implements multicluster.ClusterNameMapper.
func (d destinationNames) GetClusterName(cluster string) string {
	if alias := d[cluster]; alias != "" {
		return fmt.Sprintf("%s (%s)", cluster, alias)
	}
	return cluster
}

// clusterNames gives clusters their aliases: from the hub's clusters, or for someone who may not list them, from the
// destinations of the project in ns.
func clusterNames(ctx context.Context, c common.Args, cli client.Client, ns string) (multicluster.ClusterNameMapper, error) {
	m, err := multicluster.NewClusterNameMapper(ctx, cli)
	if !apierrors.IsForbidden(err) {
		return m, err
	}
	dc, verr := openViews(c)
	if errors.Is(verr, errViewsNotServed) {
		return destinationNames{}, nil
	}
	if verr != nil {
		return nil, verr
	}
	list, err := dc.Resource(viewsGroupVersion.WithResource("destinations")).Namespace(ns).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	out := destinationNames{}
	for _, d := range list.Items {
		cluster, _, _ := unstructured.NestedString(d.Object, "spec", "cluster")
		out[cluster], _, _ = unstructured.NestedString(d.Object, "spec", "alias")
	}
	return out, nil
}
