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

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/pkg/access"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/config"
)

// ConfigTemplates are the templates a Config in ns may use, nearest first, without their schemas.
func (v *Views) ConfigTemplates(ctx context.Context, ns string) ([]views.ConfigTemplate, error) {
	out, err := v.configTemplates(ctx, ns)
	for i := range out {
		out[i].Spec.Schema = nil
	}
	return out, err
}

func (v *Views) configTemplates(ctx context.Context, ns string) ([]views.ConfigTemplate, error) {
	s, err := v.scope(ctx, ns)
	if err != nil || s.nothing {
		return nil, err
	}
	found, err := config.UsableTemplates(hub(ctx), v.Client, ns)
	if err != nil {
		return nil, err
	}
	out := make([]views.ConfigTemplate, 0, len(found))
	for _, t := range found {
		ct := views.ConfigTemplate{
			TypeMeta:   metav1.TypeMeta{APIVersion: views.SchemeGroupVersion.String(), Kind: "ConfigTemplate"},
			ObjectMeta: metav1.ObjectMeta{Name: access.QualifiedName(t.Namespace, t.Name), Namespace: ns, CreationTimestamp: t.Created},
			Spec: views.ConfigTemplateSpec{Home: t.Namespace, Name: t.Name, Alias: t.Alias, Description: t.Description,
				Scope: string(t.EffectiveScope()), Sensitive: t.Sensitive, Legacy: t.Legacy, Phase: t.Phase},
		}
		if t.Schema != nil {
			ct.Spec.Schema = &runtime.RawExtension{Raw: t.Schema}
		}
		out = append(out, ct)
	}
	return out, nil
}

// ConfigTemplate is one of them, <home>.<name>, with its schema.
func (v *Views) ConfigTemplate(ctx context.Context, ns, name string) (*views.ConfigTemplate, error) {
	all, err := v.configTemplates(ctx, ns)
	if err != nil {
		return nil, err
	}
	for i := range all {
		if all[i].Name == name {
			return &all[i], nil
		}
	}
	return nil, apierrors.NewNotFound(views.SchemeGroupVersion.WithResource("configtemplates").GroupResource(), name)
}
