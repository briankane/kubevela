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
package config

import (
	"context"
	"sort"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	apitypes "github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access"
)

// UsableTemplate is a template a Config in some namespace may use, without its CUE.
type UsableTemplate struct {
	ResolvedTemplate
	Alias       string
	Description string
	// Phase is the ConfigTemplate's; a legacy ConfigMap has none.
	Phase   string
	Created metav1.Time
	// Schema is the parameters' OpenAPI v3 schema as JSON, nil until the controller has extracted it.
	Schema []byte
}

// UsableTemplates are the templates a Config in namespace may use whoever writes it: its own, those shared down to it
// and the system ones, nearest first. One a ConfigTemplate stands for or shadows is left out, as when it is loaded.
func UsableTemplates(ctx context.Context, cli client.Reader, namespace string) ([]UsableTemplate, error) {
	homes, err := templateHomes(ctx, cli, namespace)
	if err != nil {
		return nil, err
	}
	var out []UsableTemplate
	for _, home := range homes {
		found, err := templatesIn(ctx, cli, home)
		if err != nil {
			return nil, err
		}
		for i := range found {
			a, err := AccessToTemplateFrom(ctx, cli, &found[i].ResolvedTemplate, namespace)
			if err != nil {
				return nil, err
			}
			if a.Review == nil {
				out = append(out, found[i])
			}
		}
	}
	return out, nil
}

// templateHomes are the namespaces a template usable from namespace may be in, nearest first.
func templateHomes(ctx context.Context, cli client.Reader, namespace string) ([]string, error) {
	homes := []string{namespace}
	holder, err := access.HolderOf(ctx, cli, namespace)
	if err != nil {
		return nil, err
	}
	if holder != nil {
		homes = append(homes, access.ProjectNamespace(holder))
	}
	above, err := access.TenantNamespacesAbove(ctx, cli, namespace)
	if err != nil {
		return nil, err
	}
	seen, out := map[string]bool{}, []string{}
	for _, ns := range append(append(homes, above...), apitypes.DefaultKubeVelaNS) {
		if ns != "" && !seen[ns] {
			seen[ns] = true
			out = append(out, ns)
		}
	}
	return out, nil
}

func templatesIn(ctx context.Context, cli client.Reader, home string) ([]UsableTemplate, error) {
	var out []UsableTemplate
	named := map[string]bool{}
	var crs configv1alpha1.ConfigTemplateList
	if err := cli.List(ctx, &crs, client.InNamespace(home)); err != nil && !IsCRDTypeMissing(err) {
		return nil, err
	}
	for i := range crs.Items {
		ct := &crs.Items[i]
		if _, generated := ct.Labels[apitypes.LabelSourceDefinitionName]; generated {
			continue
		}
		named[ct.Name] = true
		t := UsableTemplate{ResolvedTemplate: *templateOfCR(ct), Alias: ct.Spec.Alias, Description: ct.Spec.Description,
			Phase: string(ct.Status.Phase), Created: ct.CreationTimestamp}
		if ct.Status.Schema != nil {
			t.Schema = ct.Status.Schema.Raw
		}
		out = append(out, t)
	}
	var cms corev1.ConfigMapList
	if err := cli.List(ctx, &cms, client.InNamespace(home), client.MatchingLabels{apitypes.LabelConfigCatalog: apitypes.VelaCoreConfig}); err != nil {
		return nil, err
	}
	for i := range cms.Items {
		it, err := convertConfigMap2Template(cms.Items[i])
		if err != nil || named[it.Name] {
			continue
		}
		t := UsableTemplate{ResolvedTemplate: *templateOfConfigMap(it.Name, &cms.Items[i]), Alias: it.Alias, Description: it.Description,
			Created: cms.Items[i].CreationTimestamp}
		if t.Schema, err = yaml.YAMLToJSON([]byte(cms.Items[i].Data[SaveSchemaKey])); err != nil || it.Schema == nil {
			t.Schema = nil
		}
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
