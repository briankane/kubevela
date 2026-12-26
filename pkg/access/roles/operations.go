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
	"strings"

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
	// LabelOperationScope is the attach.scope of the template that the role runs. No level selects on it.
	LabelOperationScope = "access.oam.dev/operation-scope"
)

// Labels on the roles that approve a template's Operations: keys of their own again, so running and approving never
// come with each other.
const (
	LabelApproval         = "access.oam.dev/approval"
	LabelApprovalModule   = "access.oam.dev/approval-module"
	LabelApprovalCategory = "access.oam.dev/approval-category"
	LabelApprovalImpact   = "access.oam.dev/approval-impact"
)

// The fixed operation role names.
const (
	RoleOperationsAll = "vela:operations:all"
	operationsPrefix  = "vela:operations:"
	// RoleOperationsApprove approves Operations of every template.
	RoleOperationsApprove = "vela:operations:approve"
	// RoleOperationsSkip has a change go on without the Operation it waits for, whatever the template. Nothing gathers it.
	RoleOperationsSkip = "vela:operations:skip"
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
	// Scope is what it runs on, its attach.scope, or "" where that could not be read.
	Scope string
	// Impact is the highest impact among its steps, as their authors declare.
	Impact v1alpha1.OperationImpact
	// Held is whether an Operation of it can wait for approval.
	Held bool
}

// ApproveRole names the role that approves what an operation role runs: vela:operations:approve:module:postgres beside
// vela:operations:module:postgres.
func ApproveRole(operationRole string) string {
	if operationRole == RoleOperationsAll {
		return RoleOperationsApprove
	}
	return RoleOperationsApprove + ":" + strings.TrimPrefix(operationRole, operationsPrefix)
}

// Approves reports whether role is one that approves Operations.
func Approves(role string) bool {
	return role == RoleOperationsApprove || strings.HasPrefix(role, RoleOperationsApprove+":")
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
		if t.Scope != "" {
			lbls[LabelOperationScope] = t.Scope
		}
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

// approvals writes the roles that approve Operations: one for each template that can wait for it, and the levels that have
// such a template in them.
func (b *builder) approvals() {
	approve := []string{access.VerbApprove}
	b.add(RoleOperationsSkip, []rbacv1.PolicyRule{rule([]string{access.VerbSkip}, GroupCore, "operationtemplates")}, nil)
	b.add(RoleOperationsApprove, []rbacv1.PolicyRule{rule(approve, GroupCore, "operationtemplates")}, nil)
	level := func(role string, labels map[string]string) {
		b.aggregate(ApproveRole(role), metav1.LabelSelector{MatchLabels: labels})
	}
	for _, t := range b.in.OperationTemplates {
		if !t.Held {
			continue
		}
		q, impact := access.QualifiedName(t.Namespace, t.Name), string(t.Impact)
		lbls := map[string]string{LabelApprovalImpact: impact}
		if t.Namespace == b.in.SystemNamespace {
			lbls[LabelApproval] = "true"
			level(ImpactRole("", t.Impact), map[string]string{LabelApproval: "true", LabelApprovalImpact: impact})
			if m := LabelValue(t.Module); m != "" {
				lbls[LabelApprovalModule] = m
				level(OperationModuleRole(m), map[string]string{LabelApprovalModule: m})
				level(ImpactRole(OperationModuleRole(m), t.Impact), map[string]string{LabelApprovalModule: m, LabelApprovalImpact: impact})
			}
			if c := LabelValue(t.Category); c != "" {
				lbls[LabelApprovalCategory] = c
				level(OperationCategoryRole(c), map[string]string{LabelApprovalCategory: c})
				level(ImpactRole(OperationCategoryRole(c), t.Impact), map[string]string{LabelApprovalCategory: c, LabelApprovalImpact: impact})
			}
		}
		r := b.add(ApproveRole(OperationRole(t.Namespace, t.Name)), []rbacv1.PolicyRule{rule(approve, GroupCore, "operationtemplates", q)}, lbls)
		r.Annotations = map[string]string{AnnotationName: t.Namespace + "/" + t.Name}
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
