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

package roles

import (
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/pkg/access"
)

// LabelTemplateCategory is on an application template's role: a key of its own, so no definition level takes one in.
const LabelTemplateCategory = "access.oam.dev/template-category"

const (
	// RoleTemplatesAll gives every application template, those to come included.
	RoleTemplatesAll = "vela:templates:all"
	templatesPrefix  = "vela:templates:"
)

// ApplicationTemplate is a KEP-2.9 template as vela-access sees it.
type ApplicationTemplate struct {
	Namespace, Name string
	// Category is its template's as it stands: a grant is to a template and not to a version of it.
	Category string
}

// TemplateRole names the per-template role, and TemplateCategoryRole a category's.
func TemplateRole(namespace, name string) string {
	return templatesPrefix + access.QualifiedName(namespace, name)
}

// TemplateCategoryRole names a category's role.
func TemplateCategoryRole(c string) string { return templatesPrefix + "category:" + c }

func (b *builder) templates() {
	use := []string{access.VerbUse}
	b.add(RoleTemplatesAll, []rbacv1.PolicyRule{rule(use, GroupCore, "applicationtemplates")}, nil)
	for _, t := range b.in.ApplicationTemplates {
		lbls := map[string]string{}
		// As for definitions, only the hub catalog joins a category.
		if c := LabelValue(t.Category); c != "" && t.Namespace == b.in.SystemNamespace && b.in.Config.Levels.Categories {
			lbls[LabelTemplateCategory] = c
			b.aggregate(TemplateCategoryRole(c), metav1.LabelSelector{MatchLabels: map[string]string{LabelTemplateCategory: c}})
		}
		r := b.add(TemplateRole(t.Namespace, t.Name), []rbacv1.PolicyRule{rule(use, GroupCore, "applicationtemplates", access.QualifiedName(t.Namespace, t.Name))}, lbls)
		r.Annotations = map[string]string{AnnotationName: t.Namespace + "/" + t.Name}
	}
}
