/*
 Copyright 2026. The KubeVela Authors.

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

package operation

import (
	"k8s.io/apimachinery/pkg/util/validation/field"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// changeStep is the step in which KubeVela makes the change a template is a hook of, and what is said of a template where
// it does not belong.
type changeStep struct {
	typ     string
	field   string
	missing string
	twice   string
}

var (
	migrateStep = changeStep{typ: MigrateStepType, field: "migrate",
		missing: "a migration needs a " + MigrateStepType + " step, or the component would never move",
		twice:   "a component moves once: there is a " + MigrateStepType + " step already"}
	removeStep = changeStep{typ: RemoveStepType, field: "remove",
		missing: "a removal needs a " + RemoveStepType + " step, which says when the target goes",
		twice:   "it goes once: there is a " + RemoveStepType + " step already"}
	upgradeStep = changeStep{typ: UpgradeStepType, field: "upgrade",
		missing: "an upgrade needs an " + UpgradeStepType + " step, which says when the new version is rolled out",
		twice:   "it is rolled out once: there is an " + UpgradeStepType + " step already"}
)

// CheckHook is what is wrong with tmpl as a hook, or with a step that makes a change in one that is not for that change.
func CheckHook(tmpl *v2alpha1.OperationTemplate) field.ErrorList {
	var errs field.ErrorList
	if hook := tmpl.Spec.Attach.Hook; hook != nil {
		errs = append(errs, checkAnyHook(tmpl, hook)...)
	}
	migrates, removes := tmpl.Spec.Attach.Migration() != nil, tmpl.Spec.Attach.Removal()
	if migrates {
		errs = append(errs, checkMigration(tmpl)...)
	}
	errs = append(errs, checkRemoval(tmpl)...)
	upgrade := tmpl.Spec.Attach.Upgrade()
	if upgrade != nil {
		errs = append(errs, checkUpgrade(tmpl, upgrade)...)
	}
	errs = append(errs, checkChangeStep(tmpl, migrateStep, migrates)...)
	errs = append(errs, checkChangeStep(tmpl, removeStep, removes)...)
	return append(errs, checkChangeStep(tmpl, upgradeStep, upgrade != nil)...)
}

// checkAnyHook is what is wrong with tmpl whichever change waits for it: KubeVela starts it, and nobody is there to say
// how it should run.
func checkAnyHook(tmpl *v2alpha1.OperationTemplate, hook *v2alpha1.OperationHook) field.ErrorList {
	spec := field.NewPath("spec")
	at := spec.Child("attach", "hook")
	var errs field.ErrorList
	changes := 0
	for _, given := range []bool{hook.Migrate != nil, hook.Remove != nil, hook.Upgrade != nil} {
		if given {
			changes++
		}
	}
	if changes != 1 {
		errs = append(errs, field.Required(at, "it names one change: give migrate, remove or upgrade"))
	}
	if tmpl.Namespace != oam.SystemDefinitionNamespace {
		errs = append(errs, field.Forbidden(at, "a hook is the platform's: it is found in "+oam.SystemDefinitionNamespace+" only"))
	}
	if hook.OnTimeout == v2alpha1.OperationOnTimeoutContinue && tmpl.Spec.Approval != nil {
		errs = append(errs, field.Forbidden(at.Child("onTimeout"), "whoever waits long enough would go on without the approval the template asks for"))
	}
	if tmpl.Spec.Attach.ClusterSelector != nil && Scope(&tmpl.Spec.Attach) != v2alpha1.OperationAttachScopeCluster {
		errs = append(errs, field.Forbidden(spec.Child("attach", "clusterSelector"), "the change says where it runs: a migration in every cluster the component is in, and a removal or an upgrade in the hub"))
	}
	if r := tmpl.Spec.RunAs; r != nil && r.Mode == v2alpha1.OperationRunAsInvoker {
		errs = append(errs, field.Forbidden(spec.Child("runAs", "mode"), "nobody invokes it: KubeVela runs it for the change"))
	}
	if _, err := ResolveParameters(tmpl.Spec.Parameters, nil); err != nil {
		errs = append(errs, field.Forbidden(spec.Child("parameters"), "nobody gives it its parameters, so each needs a default: "+err.Error()))
	}
	return errs
}

// checkChangeStep checks that tmpl has the step once if it is for the change the step makes, and otherwise not at all.
func checkChangeStep(tmpl *v2alpha1.OperationTemplate, step changeStep, wanted bool) field.ErrorList {
	steps := field.NewPath("spec", "workflow", "steps")
	var found []*field.Path
	for i, s := range tmpl.Spec.Workflow.Steps {
		if s.Type == step.typ {
			found = append(found, steps.Index(i))
		}
		for j, sub := range s.SubSteps {
			if sub.Type == step.typ {
				found = append(found, steps.Index(i).Child("subSteps").Index(j))
			}
		}
	}
	var errs field.ErrorList
	switch {
	case !wanted:
		for _, p := range found {
			errs = append(errs, field.Forbidden(p.Child("type"), step.typ+" is for a template with attach.hook."+step.field))
		}
	case len(found) == 0:
		errs = append(errs, field.Required(steps, step.missing))
	case len(found) > 1:
		errs = append(errs, field.Forbidden(found[1], step.twice))
	}
	return errs
}
