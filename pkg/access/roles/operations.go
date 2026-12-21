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

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
)

// Labels on operation template roles: their own keys, so a definition level never aggregates a template.
const (
	LabelOperation         = "access.oam.dev/operation"
	LabelOperationModule   = "access.oam.dev/operation-module"
	LabelOperationCategory = "access.oam.dev/operation-category"
	LabelImpact            = "access.oam.dev/impact"
)

// The fixed operation role names.
const (
	RoleOperationsAll = "vela:operations:all"
	operationsPrefix  = "vela:operations:"
)

// Impacts are a template's declared impacts, least first.
var Impacts = []v1alpha1.OperationImpact{"safe", "disruptive", "irreversible"}

// ImpactRank orders impacts; an unknown one ranks highest, so it is never invoked by accident.
func ImpactRank(i v1alpha1.OperationImpact) int {
	for n, x := range Impacts {
		if x == i {
			return n
		}
	}
	return len(Impacts)
}

// OperationTemplate is a KEP-2.15 template as vela-access sees it.
type OperationTemplate struct {
	Namespace, Name  string
	Module, Category string
	// Impact is the highest impact among its steps, as their authors declare.
	Impact v1alpha1.OperationImpact
}

// OperationRole names the per-template role.
func OperationRole(namespace, name string) string {
	return operationsPrefix + access.QualifiedName(namespace, name)
}

// OperationModuleRole and OperationCategoryRole name the levels.
func OperationModuleRole(m string) string   { return operationsPrefix + "module:" + m }
func OperationCategoryRole(c string) string { return operationsPrefix + "category:" + c }

// ImpactRole names a plain impact level, or a level's role at one impact.
func ImpactRole(level string, i v1alpha1.OperationImpact) string {
	if level == RoleOperationsAll || level == "" {
		return operationsPrefix + "impact:" + string(i)
	}
	return level + ":impact:" + string(i)
}

// ClusterOperateRole names the operate role beside a cluster's or set's use role.
func ClusterOperateRole(useRole string) string { return useRole + ":operate" }

func (b *builder) operations() {
	invoke := []string{access.VerbInvoke}
	b.add(RoleOperationsAll, []rbacv1.PolicyRule{rule(invoke, GroupCore, "operationtemplates")}, nil)
	for _, i := range Impacts {
		b.aggregate(ImpactRole("", i), metav1.LabelSelector{MatchLabels: map[string]string{LabelOperation: "true", LabelImpact: string(i)}})
	}
	modules, categories := map[string]bool{}, map[string]bool{}
	for _, t := range b.in.OperationTemplates {
		q := access.QualifiedName(t.Namespace, t.Name)
		lbls := map[string]string{LabelImpact: string(t.Impact)}
		// As for definitions, only the hub catalog joins the levels.
		if t.Namespace == b.in.SystemNamespace {
			lbls[LabelOperation] = "true"
			if m := LabelValue(t.Module); m != "" {
				lbls[LabelOperationModule] = m
				modules[m] = true
			}
			if c := LabelValue(t.Category); c != "" {
				lbls[LabelOperationCategory] = c
				categories[c] = true
			}
		}
		r := b.add(OperationRole(t.Namespace, t.Name), []rbacv1.PolicyRule{rule(invoke, GroupCore, "operationtemplates", q)}, lbls)
		r.Annotations = map[string]string{AnnotationName: t.Namespace + "/" + t.Name}
	}
	level := func(role, key, value string) {
		b.aggregate(role, metav1.LabelSelector{MatchLabels: map[string]string{key: value}})
		// An aggregation selector ANDs its labels, so the grant and the impact meet with no rules of their own.
		for _, i := range Impacts {
			b.aggregate(ImpactRole(role, i), metav1.LabelSelector{MatchLabels: map[string]string{key: value, LabelImpact: string(i)}})
		}
	}
	for m := range modules {
		level(OperationModuleRole(m), LabelOperationModule, m)
	}
	for c := range categories {
		level(OperationCategoryRole(c), LabelOperationCategory, c)
	}
}

// operateClusters writes an operate role beside each cluster's and set's use role, and beside the wildcard.
func (b *builder) operateClusters() {
	var uses []string
	for name, r := range b.roles {
		if len(r.Rules) == 1 && len(r.Rules[0].Resources) == 1 && r.Rules[0].Resources[0] == "virtualclusters" &&
			len(r.Rules[0].Verbs) == 1 && r.Rules[0].Verbs[0] == access.VerbUse {
			uses = append(uses, name)
		}
	}
	for _, name := range uses {
		r := b.roles[name]
		op := r.Rules[0]
		op.Verbs = []string{access.VerbOperate}
		b.add(ClusterOperateRole(name), []rbacv1.PolicyRule{op}, nil)
	}
}
