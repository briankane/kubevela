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

package v2alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
)

// OperationAttachScope is the kind of target an OperationTemplate can be
// invoked against.
type OperationAttachScope string

const (
	// OperationAttachScopeComponent means the template is invoked against a
	// single Component.
	OperationAttachScopeComponent OperationAttachScope = "Component"
	// OperationAttachScopeApplication means the template is invoked against
	// an Application as a whole, selected by label. With hook.remove, it is one that is being removed.
	OperationAttachScopeApplication OperationAttachScope = "Application"
	// OperationAttachScopeNone means the template has no OAM target at
	// all -- no placement resolution, no OAM context. Parity with
	// WorkflowRun inside the Operation primitive.
	OperationAttachScopeNone OperationAttachScope = "None"
	// OperationAttachScopeTenant is a Tenant that is being removed, or whose blueprint is upgraded. It goes with a hook.
	OperationAttachScopeTenant OperationAttachScope = "Tenant"
	// OperationAttachScopeProject is a Project that is being removed by itself. It goes with hook.remove.
	OperationAttachScopeProject OperationAttachScope = "Project"
	// OperationAttachScopeAddon is an addon that is being removed or upgraded. It goes with hook.remove or hook.upgrade, which
	// name the addon.
	OperationAttachScopeAddon OperationAttachScope = "Addon"
	// OperationAttachScopeCluster is one SpokeCluster, which the template runs in and reads in context.spokeCluster.
	OperationAttachScopeCluster OperationAttachScope = "Cluster"
)

// LabelOperationScope carries an OperationTemplate's attach.scope, so that templates can be listed by it. The webhook
// writes it.
const LabelOperationScope = "operation.oam.dev/scope"

// OperationAttach describes what an OperationTemplate can be invoked against.
// +kubebuilder:validation:XValidation:rule="self.scope == 'Component' || !has(self.allowedComponentTypes)",message="allowedComponentTypes applies to scope Component only"
// +kubebuilder:validation:XValidation:rule="self.scope == 'Application' || (!has(self.selector) && !has(self.annotations) && !has(self.requiredComponentTypes))",message="selector, annotations and requiredComponentTypes apply to scope Application only"
// +kubebuilder:validation:XValidation:rule="!has(self.hook) || !has(self.hook.migrate) || (self.scope == 'Component' && !has(self.allowedComponentTypes) && !has(self.clusterSelector))",message="hook.migrate applies to scope Component only, and not with allowedComponentTypes or clusterSelector"
// +kubebuilder:validation:XValidation:rule="!(self.scope in ['Tenant', 'Project', 'Addon']) || (has(self.hook) && (has(self.hook.remove) || has(self.hook.upgrade)))",message="a template of scope Tenant, Project or Addon runs when one is removed, or an addon or a Tenant's blueprint upgraded: give hook.remove or hook.upgrade"
// +kubebuilder:validation:XValidation:rule="!has(self.hook) || !has(self.hook.remove) || self.scope != 'None'",message="hook.remove does not apply to scope None"
// +kubebuilder:validation:XValidation:rule="!has(self.hook) || !has(self.hook.remove) || self.scope != 'Component' || has(self.allowedComponentTypes)",message="hook.remove of scope Component needs allowedComponentTypes"
// +kubebuilder:validation:XValidation:rule="!has(self.hook) || !has(self.hook.upgrade) || self.scope in ['Addon', 'Tenant', 'Cluster']",message="hook.upgrade goes with scope Addon, Tenant or Cluster"
// +kubebuilder:validation:XValidation:rule="!has(self.hook) || !has(self.hook.upgrade) || (self.scope == 'Addon') == has(self.hook.upgrade.addon)",message="hook.upgrade.addon goes with scope Addon, and is required there"
// +kubebuilder:validation:XValidation:rule="!has(self.hook) || !has(self.hook.upgrade) || (self.scope in ['Tenant', 'Cluster']) == has(self.hook.upgrade.blueprint)",message="hook.upgrade.blueprint goes with scope Tenant or Cluster, and is required there"
// +kubebuilder:validation:XValidation:rule="!has(self.hook) || !has(self.hook.upgrade) || !has(self.hook.upgrade.__namespace__) || self.scope in ['Tenant', 'Cluster']",message="hook.upgrade.namespace goes with scope Tenant or Cluster"
// +kubebuilder:validation:XValidation:rule="!has(self.hook) || !has(self.hook.remove) || (self.scope == 'Addon') == has(self.hook.remove.addon)",message="hook.remove.addon goes with scope Addon, and is required there"
type OperationAttach struct {
	// Scope is the kind of target this template attaches to.
	// +kubebuilder:validation:Enum=Component;Application;None;Tenant;Project;Addon;Cluster
	// +kubebuilder:default=Component
	Scope OperationAttachScope `json:"scope,omitempty"`

	// AllowedComponentTypes are the component types this template may be invoked against. Component scope
	// only; empty allows any. With hook.remove, they are the types it is for, and are required.
	// +optional
	// +kubebuilder:validation:MinItems=1
	AllowedComponentTypes []string `json:"allowedComponentTypes,omitempty"`

	// Selector is matched against the target Application's labels. Application scope only.
	// +optional
	Selector *metav1.LabelSelector `json:"selector,omitempty"`

	// Annotations the target Application must carry, with these values. Application scope only.
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`

	// ClusterSelector is matched against the labels of the clusters an Operation runs in. One it names that does not match
	// is refused. The hub, "local", has no labels.
	// +optional
	ClusterSelector *metav1.LabelSelector `json:"clusterSelector,omitempty"`

	// RequiredComponentTypes must each be among the target Application's components. Application scope only.
	// +optional
	RequiredComponentTypes []string `json:"requiredComponentTypes,omitempty"`

	// RunOnce runs one workflow, in the hub, for the Application as a whole: whichever clusters it is in, and before it is
	// in any. Whoever invokes the template needs operate on each cluster the Application is in all the same. Under
	// concurrency Wait, it waits only for Operations that run in the hub too. Application scope only, and not with
	// clusterSelector.
	// +optional
	RunOnce bool `json:"runOnce,omitempty"`

	// Hook is the change KubeVela runs this template for. The change waits for it, and nobody else can run it. Such a template
	// is found in vela-system only.
	// +optional
	Hook *OperationHook `json:"hook,omitempty"`
}

// Migration is the change of a component's type the template carries out, or nil.
func (a *OperationAttach) Migration() *OperationMigration {
	if a.Hook == nil {
		return nil
	}
	return a.Hook.Migrate
}

// Removal reports whether the change is the removal of what the template attaches to.
func (a *OperationAttach) Removal() bool {
	return a.Hook != nil && a.Hook.Remove != nil
}

// Once reports whether the template runs one workflow, in the hub, for its target as a whole.
func (a *OperationAttach) Once() bool {
	return a.RunOnce || (a.Removal() && a.Scope == OperationAttachScopeApplication)
}

// Upgrade is the upgrade the template is run for, or nil.
func (a *OperationAttach) Upgrade() *OperationUpgrade {
	if a.Hook == nil {
		return nil
	}
	return a.Hook.Upgrade
}

// OperationHook is a change that waits for a template, and how long it waits.
// +kubebuilder:validation:XValidation:rule="[has(self.migrate), has(self.remove), has(self.upgrade)].exists_one(given, given)",message="names one change: give migrate, remove or upgrade"
// +kubebuilder:validation:XValidation:rule="!has(self.onTimeout) || has(self.timeout)",message="onTimeout says what happens after timeout, which is not given"
type OperationHook struct {
	// Migrate is a component's change from one type to another, in an Application.
	// +optional
	Migrate *OperationMigration `json:"migrate,omitempty"`

	// Remove is the removal of a component from a cluster, or of an Application, a Tenant, a Project, an addon or a cluster,
	// whichever attach.scope says. All of it stays as it is until the template's remove-target step runs.
	//
	// A component leaves a cluster when the Application is deleted, no longer has the component, no longer places it there, or
	// has it as a type nothing migrates it to. Its Operation runs in that cluster, against the component as it last was there.
	// One that stays and drops some of its objects has not left. A template in vela-system that no crate and no addon installed
	// goes before one that they did.
	//
	// A Project removed with its Tenant is part of the Tenant's removal, and
	// an Application whose namespace goes is part of whatever took the namespace. An Application is one that selector,
	// annotations and requiredComponentTypes match, outside vela-system, and one that more than one template matches is held
	// until only one does.
	//
	// A cluster is one whose SpokeCluster is deleted, whether the cluster itself is destroyed or only leaves the hub. One that
	// the hub never reached waits for nothing.
	// +optional
	Remove *OperationRemoval `json:"remove,omitempty"`

	// Upgrade is the move of an addon, or of the blueprint of a Tenant or a cluster, to a later version, whichever attach.scope
	// says. The version that is there stays as it is, an addon's definitions too, until the template's upgrade-target step runs.
	//
	// Each Tenant that follows the blueprint has an Operation of its own, after that of the Tenant above it. Its first
	// blueprint, an earlier version and another blueprint wait for nothing. The same goes for each cluster on a
	// ClusterBlueprint, when its turn comes in a rollout or when somebody changes the version it is pinned to. A rollout takes
	// an Operation that fails as a failure of that cluster.
	// +optional
	Upgrade *OperationUpgrade `json:"upgrade,omitempty"`

	// Timeout is how long the change waits, from when the Operation is created and whatever it is waiting for. Left out, it
	// waits until the Operation succeeds or somebody skips it. A removal waits until the remove-target step.
	// +optional
	// +kubebuilder:validation:XValidation:rule="duration(self) > duration('0s')",message="must be longer than 0s"
	Timeout *metav1.Duration `json:"timeout,omitempty"`

	// OnTimeout is what happens to an Operation that has not succeeded by then. Hold, the default, ends it, and the change
	// waits for somebody to restart or skip it. Continue ends it, and the change goes on without it.
	// +optional
	OnTimeout OperationOnTimeout `json:"onTimeout,omitempty"`
}

// OperationOnTimeout is what becomes of a change whose Operation did not succeed in time.
// +kubebuilder:validation:Enum=Hold;Continue
type OperationOnTimeout string

const (
	// OperationOnTimeoutHold leaves the change waiting.
	OperationOnTimeoutHold OperationOnTimeout = "Hold"
	// OperationOnTimeoutContinue has it go on.
	OperationOnTimeoutContinue OperationOnTimeout = "Continue"
)

// OperationLeftovers is what becomes of the objects only the old type had.
// +kubebuilder:validation:Enum=Delete;Keep
type OperationLeftovers string

const (
	// OperationLeftoversDelete deletes them, once the migration has succeeded in every cluster.
	OperationLeftoversDelete OperationLeftovers = "Delete"
	// OperationLeftoversKeep lets go of them, and leaves them running.
	OperationLeftoversKeep OperationLeftovers = "Keep"
)

// OperationMigration is a move of a component from one type to another: a new line of the same definition, or a definition
// of another crate altogether.
// +kubebuilder:validation:XValidation:rule="self.from != self.to",message="from and to are the same type"
type OperationMigration struct {
	// From is the type the component has, as an Application writes it, such as aws-storage/v1/bucket. The line of a crate's
	// type may be a pattern of *, ? and [ ]: aws-storage/v[1-2]/bucket is v1 and v2, and neither v10 nor v1beta1. A template
	// that writes the type out goes before one whose pattern matches it.
	// +kubebuilder:validation:MinLength=1
	From string `json:"from"`
	// To is the type it moves to, written out, such as gcp-storage/v1/bucket.
	// +kubebuilder:validation:MinLength=1
	To string `json:"to"`
	// Leftovers is what becomes of the objects the new type does not render and the steps did not remove.
	Leftovers OperationLeftovers `json:"leftovers"`
}

// OperationRemoval is the removal of what a template attaches to.
type OperationRemoval struct {
	// Addon is the name of the addon whose removal it is. Scope Addon only.
	// +optional
	// +kubebuilder:validation:MinLength=1
	Addon string `json:"addon,omitempty"`
}

// OperationUpgrade is the move of an addon, a Tenant or a cluster from one version to a later one.
type OperationUpgrade struct {
	// Addon is the name of the addon whose upgrade it is. Scope Addon only.
	// +optional
	// +kubebuilder:validation:MinLength=1
	Addon string `json:"addon,omitempty"`
	// Blueprint is the name of the TenantBlueprint whose upgrade it is, in each Tenant that follows it, or of the
	// ClusterBlueprint, in each cluster that is on it. Scope Tenant or Cluster only.
	// +optional
	// +kubebuilder:validation:MinLength=1
	Blueprint string `json:"blueprint,omitempty"`
	// Namespace is the blueprint's. Left out, it is vela-system.
	// +optional
	// +kubebuilder:validation:MinLength=1
	Namespace string `json:"namespace,omitempty"`
	// From is a constraint on the version that is there, such as "<2.0.0" or ">=1.4.0, <2.0.0". A pre-release comes before
	// its release. Left out, it is any version.
	// +optional
	// +kubebuilder:validation:MinLength=1
	From string `json:"from,omitempty"`
	// To is a constraint on the version it moves to. Left out, it is any later one.
	// +optional
	// +kubebuilder:validation:MinLength=1
	To string `json:"to,omitempty"`
}

// OperationClusterFailure is what a failure in one cluster does to the others.
// +kubebuilder:validation:Enum=continue;failFast
type OperationClusterFailure string

const (
	// OperationClusterFailureContinue runs in every cluster, and reports those that failed.
	OperationClusterFailureContinue OperationClusterFailure = "continue"
	// OperationClusterFailureFailFast runs in one cluster at a time, and in no more once one fails.
	OperationClusterFailureFailFast OperationClusterFailure = "failFast"
)

// OperationWorkflow is the workflow a template runs: a workflow's steps, and how they execute.
type OperationWorkflow struct {
	// Mode of execution. Unset runs steps in order and sub-steps together.
	// +optional
	Mode *wfv1alpha1.WorkflowExecuteMode `json:"mode,omitempty"`

	wfv1alpha1.WorkflowSpec `json:",inline"`
}

// OperationTemplateParameters declares the input parameters an Operation may
// supply via spec.parameters, as a `parameter: {...}` CUE definition -- the
// same shape used by ComponentDefinition/WorkflowStepDefinition schematics
// (see common.Schematic). The OpenAPI schema shown by `vela operation list`
// is derived from this via pkg/utils/common.GenOpenAPI; there is no separate
// schema format to author.
type OperationTemplateParameters struct {
	// CUE is a `parameter: {...}` definition.
	// +kubebuilder:validation:MinLength=1
	CUE string `json:"cue"`
}

// OperationRunAsMode is whose permissions an operation's steps run with.
// +kubebuilder:validation:Enum=Platform;Invoker
type OperationRunAsMode string

const (
	// OperationRunAsPlatform runs steps as a ServiceAccount, so whoever invokes the template needs no access to what it
	// changes.
	OperationRunAsPlatform OperationRunAsMode = "Platform"
	// OperationRunAsInvoker runs steps as whoever created the Operation.
	OperationRunAsInvoker OperationRunAsMode = "Invoker"
)

// OperationRunAs is the identity an operation's steps run as.
// +kubebuilder:validation:XValidation:rule="self.mode != 'Invoker' || !has(self.serviceAccountName)",message="serviceAccountName does not go with mode Invoker"
type OperationRunAs struct {
	// Mode is whose permissions the steps run with. Invoker needs the AuthenticateOperation feature gate.
	// +optional
	// +kubebuilder:default=Platform
	Mode OperationRunAsMode `json:"mode,omitempty"`

	// ServiceAccountName is the account in the template's own namespace the steps run as. It can do in an Operation's
	// namespace only what a RoleBinding there gives it. Whoever writes the template must hold the use verb on it. Unset
	// runs the steps as the project the Operation is in, or else as the account --default-operation-service-account
	// names in the template's namespace. That is on the hub. In other clusters the steps act as an Application's
	// components do: as the project in a project, and otherwise with KubeVela's own access. The AuthenticateOperation
	// feature gate has them run as this account there too, as AuthenticateApplication does outside a project.
	// +optional
	// +kubebuilder:validation:MinLength=1
	ServiceAccountName string `json:"serviceAccountName,omitempty"`

	// Requires is what the steps need to be allowed in the Operation's namespace. An Operation is refused where
	// whoever its steps would run as lacks any of it. It grants nothing.
	// +optional
	// +kubebuilder:validation:MaxItems=32
	Requires []OperationAccess `json:"requires,omitempty"`
}

// OperationAccess is access to Kubernetes resources, written as an RBAC rule is.
type OperationAccess struct {
	// APIGroups of the resources: "" is the core group.
	// +kubebuilder:validation:MinItems=1
	APIGroups []string `json:"apiGroups"`
	// Resources by plural name; pods/log is a subresource.
	// +kubebuilder:validation:MinItems=1
	Resources []string `json:"resources"`
	// +kubebuilder:validation:MinItems=1
	Verbs []string `json:"verbs"`
	// ResourceNames limits it to objects of these names.
	// +optional
	ResourceNames []string `json:"resourceNames,omitempty"`
}

// OperationApproval has a run wait for somebody other than whoever started it to approve it. Who may is up to the approve
// verb on the template.
type OperationApproval struct {
	// Count is how many people must approve. Unset is 1 or, where there are rules, as many as those that apply ask for: none
	// when none does.
	// +optional
	// +kubebuilder:validation:Minimum=1
	Count *int32 `json:"count,omitempty"`

	// Before is the step the run waits before. Unset waits before the first.
	// +optional
	// +kubebuilder:validation:MinLength=1
	Before string `json:"before,omitempty"`

	// Rules ask for approval, or for more of it, where their conditions hold. They are worked out once, when the run starts,
	// in each cluster it runs in. One that matches in any of them applies, and the strictest that does counts.
	// +optional
	// +listType=atomic
	// +kubebuilder:validation:MaxItems=16
	Rules []OperationApprovalRule `json:"rules,omitempty"`

	// ExpiresAfter is how long a run waits for approval before it is Cancelled. Unset waits as long as it takes.
	// +optional
	ExpiresAfter *metav1.Duration `json:"expiresAfter,omitempty"`
}

// OperationApprovalRule asks for approval where a condition holds.
type OperationApprovalRule struct {
	// When is a $( ) condition over context, as a step's if may be. One that cannot be worked out is taken to hold.
	// +kubebuilder:validation:MinLength=1
	When string `json:"when"`

	// Count is how many people must approve then. Unset is 1.
	// +optional
	// +kubebuilder:validation:Minimum=1
	Count *int32 `json:"count,omitempty"`
}

// OperationConcurrency is whether a template's Operations run beside others on the same target.
// +kubebuilder:validation:Enum=Wait;Allow
type OperationConcurrency string

const (
	// OperationConcurrencyWait runs one Operation at a time against a target in a cluster; the next waits.
	OperationConcurrencyWait OperationConcurrency = "Wait"
	// OperationConcurrencyAllow neither waits nor is waited for.
	OperationConcurrencyAllow OperationConcurrency = "Allow"
)

// OperationTemplateSpec is the spec of OperationTemplate.
// +kubebuilder:validation:XValidation:rule="!has(self.startDelay) || !(has(self.startSuspended) && self.startSuspended)",message="startSuspended waits for somebody to resume the run, so startDelay does not go with it"
type OperationTemplateSpec struct {
	// Description is a human-readable summary shown by `vela operation list`.
	// +optional
	Description string `json:"description,omitempty"`

	// Attach describes what this template can be invoked against.
	Attach OperationAttach `json:"attach"`

	// Parameters declares the parameters accepted by this template.
	// +optional
	Parameters *OperationTemplateParameters `json:"parameters,omitempty"`

	// Sources are what the steps read as $(source.<name>). Each is read the first time a step needs it, once in each
	// cluster, and stays as it was read for the rest of the run.
	// +optional
	// +listType=map
	// +listMapKey=name
	Sources []OperationSource `json:"sources,omitempty"`

	// RunAs is the identity the steps run as.
	// +optional
	RunAs *OperationRunAs `json:"runAs,omitempty"`

	// Approval has a run wait for somebody else to approve it. Unset waits for nobody.
	// +optional
	Approval *OperationApproval `json:"approval,omitempty"`

	// StartSuspended has a run wait before its first step until somebody resumes it, as whoever started it may. It is for a
	// run started by itself, not for a restart or one that another Operation dispatches.
	// +optional
	StartSuspended bool `json:"startSuspended,omitempty"`

	// StartDelay is how long a run waits before its first step, so that one started by mistake can be terminated before it
	// does anything. A resume starts it at once. Like StartSuspended, it is for a run started by itself.
	// +optional
	// +kubebuilder:validation:XValidation:rule="duration(self) > duration('0s')",message="must be longer than 0s"
	StartDelay *metav1.Duration `json:"startDelay,omitempty"`

	// Concurrency is whether Operations of this template wait for others on the same target, and others for them. Allow
	// is for what is safe beside anything, such as a report.
	// +optional
	// +kubebuilder:default=Wait
	Concurrency OperationConcurrency `json:"concurrency,omitempty"`

	// SuspendTargetReconciliation has the target's Application leave it as the steps make it, from the first step in any
	// cluster until the run is over in each. What the Application doesn't agree with is put back then. The rest of the
	// Application is kept as it was deployed throughout, and a new deployment of it still goes ahead.
	// +optional
	SuspendTargetReconciliation bool `json:"suspendTargetReconciliation,omitempty"`

	// OnClusterFailure is what a failure in one cluster does to the others: continue runs in every cluster whatever
	// happens in the rest; failFast runs in one at a time, and in no more once one fails. Of several clusters, one known to be
	// disconnected fails without being tried.
	// +optional
	// +kubebuilder:default=continue
	OnClusterFailure OperationClusterFailure `json:"onClusterFailure,omitempty"`

	// RequireDirectGrant is whether being dispatched by another Operation takes the invoke verb on this template as well as
	// on that one's. Such an Operation is also approved on its own, rather than with the one that dispatched it.
	// +optional
	RequireDirectGrant bool `json:"requireDirectGrant,omitempty"`

	// Workflow is the set of steps run when this template is invoked.
	Workflow OperationWorkflow `json:"workflow"`
}

// OperationSource is a SourceDefinition's output under a name.
type OperationSource struct {
	// Name the steps read it by.
	Name string `json:"name"`
	// Type is the SourceDefinition.
	Type string `json:"type"`
	// Properties are the SourceDefinition's parameters. They may read context, and the sources before this one.
	// +kubebuilder:pruning:PreserveUnknownFields
	// +optional
	Properties *runtime.RawExtension `json:"properties,omitempty"`
}

// +kubebuilder:object:root=true

// OperationTemplate is the Schema for the OperationTemplate API.
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories={oam},shortName={opt,optemplate}
// +kubebuilder:printcolumn:name="SCOPE",type=string,JSONPath=`.spec.attach.scope`
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
// +genclient
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
type OperationTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec OperationTemplateSpec `json:"spec,omitempty"`
}

// +kubebuilder:object:root=true

// OperationTemplateList contains a list of OperationTemplate.
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
type OperationTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []OperationTemplate `json:"items"`
}
