# KEP-2.15 API reference

Every field of `OperationTemplate` and `Operation`, and what this KEP adds to the kinds that already exist. The types are the prototype's own, at commit `65df55234` of `feat/cluster-operations`, with their defaults, their validation and their comments: write these files and `make manifests` gives the two CRDs. What the fields do together is in the [KEP](README.md), and how KubeVela acts on them is in [Building it](implementation.md).

- Group and version: `core.oam.dev/v2alpha1`, served and stored. Both kinds are namespaced, and `Operation` has a status subresource.
- Who sets what: a person writes `spec` of both. KubeVela's webhook writes `spec.invoker`, `spec.clusters` where it is left out, the scope label, and who asked in `status.request`. KubeVela's controllers write the rest of `status`, and `spec.migration`, `spec.removal`, `spec.upgrade` and `spec.pool` belong to them alone.
- An `Operation`'s spec can't be changed. Acting on a run is a write of `status.request`, never of anything else.

## At a glance

```mermaid
classDiagram
    class OperationTemplate {
        attach: scope, selectors, hook, runOnce
        parameters: CUE
        sources
        runAs: mode, account, requires
        approval, startSuspended, startDelay
        concurrency, onClusterFailure
        suspendTargetReconciliation
        workflow: mode, steps
    }
    class Operation {
        template, target, clusters, parameters
        invoker
        migration, removal, upgrade, pool
        retention
    }
    class Status {
        phase, message, conditions
        template: the copy it runs
        childTemplates, definitions
        resolved: parameters, runAs, approval
        workflows: one for each cluster
        request, attempts
    }
    Operation --> OperationTemplate : names
    Operation *-- Status
    Status ..> OperationTemplate : keeps a copy
```

## Labels, annotations and finalizers

| Name | On | Written by | Means |
|---|---|---|---|
| `operation.oam.dev/scope` | OperationTemplate, Lease | mutating webhook, controller | `attach.scope`, so that it can be selected on |
| `operation.oam.dev/parent` | a child Operation | controller | the name of the Operation that dispatched it, or a shortened form where the name is no label value |
| `operation.oam.dev/depth` | a child Operation | mutating webhook | how many Operations are above it |
| `operation.oam.dev/step` (annotation) | a child Operation | controller | the step that dispatched it |
| `operation.oam.dev/step-session` (annotation) | a child Operation | controller | which run of that step it belongs to |
| `operation.oam.dev/application`, `/component`, `/cluster` | Lease | controller | what the Lease locks |
| `operation.oam.dev/finalizer` | Operation | controller | its children and its Leases are still to be let go |
| `cluster.oam.dev/removal` | SpokeCluster | blueprint controller | a template is for its removal, so its deletion may have to wait |
| `scope.oam.dev/operation`, `/application`, `/cluster-rollout` | WorkflowStepDefinition | its author | `"true"` for each place it runs in. One with none of them runs anywhere |
| `definition.oam.dev/crate` | OperationTemplate | the crate installer, or the chart | what it came with, and the role that grants it |
| `tenant.oam.dev/restart-removal`, `tenant.oam.dev/restart-upgrade` (annotations) | Tenant, Project | whoever may change it | restart the failed Operation it waits for |

## operationtemplate_types.go

```go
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
```

## operation_types.go

```go
package v2alpha1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	"github.com/kubevela/pkg/util/compression"
	"github.com/kubevela/workflow/api/condition"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
)

// OperationTargetKind is the kind of thing an Operation runs against.
// +kubebuilder:validation:Enum=Component;Application;Tenant;Project;Addon;Cluster
type OperationTargetKind string

const (
	// OperationTargetComponent is one component of an Application.
	OperationTargetComponent OperationTargetKind = "Component"
	// OperationTargetApplication is an Application as a whole.
	OperationTargetApplication OperationTargetKind = "Application"
	// OperationTargetTenant is a Tenant that is being removed, or whose blueprint is upgraded.
	OperationTargetTenant OperationTargetKind = "Tenant"
	// OperationTargetProject is a Project that is being removed.
	OperationTargetProject OperationTargetKind = "Project"
	// OperationTargetAddon is an addon that is being removed.
	OperationTargetAddon OperationTargetKind = "Addon"
	// OperationTargetCluster is a SpokeCluster.
	OperationTargetCluster OperationTargetKind = "Cluster"
)

// OperationTarget names what an Operation runs against: a Component, an Application or a SpokeCluster in the Operation's own namespace, or
// a Tenant, a Project or an addon that is being removed.
// +kubebuilder:validation:XValidation:rule="self.kind != 'Component' || has(self.application)",message="application is required when kind is Component"
// +kubebuilder:validation:XValidation:rule="self.kind == 'Component' || !has(self.application)",message="application must be omitted unless kind is Component: for kind Application, name is the Application"
// +kubebuilder:validation:XValidation:rule="(self.kind == 'Project') == has(self.tenant)",message="tenant goes with kind Project, and is required there"
// +kubebuilder:validation:XValidation:rule="!has(self.cluster)",message="cluster is reserved; use spec.clusters to choose where the Operation runs"
type OperationTarget struct {
	// Kind must match the template's attach.scope.
	Kind OperationTargetKind `json:"kind"`

	// Name of the Component, Application, Tenant, Project, addon or SpokeCluster.
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`

	// Application the Component belongs to, since a component's name is unique only within one.
	// +optional
	// +kubebuilder:validation:MinLength=1
	Application string `json:"application,omitempty"`

	// Tenant the Project belongs to.
	// +optional
	// +kubebuilder:validation:MinLength=1
	Tenant string `json:"tenant,omitempty"`

	// Cluster is reserved for targets that belong to a cluster, and refused. A SpokeCluster is itself the target, by name.
	// +optional
	// +kubebuilder:validation:MinLength=1
	Cluster string `json:"cluster,omitempty"`
}

// OfApplication reports whether the target is an Application or a part of one.
func (t *OperationTarget) OfApplication() bool {
	return t != nil && (t.Kind == OperationTargetComponent || t.Kind == OperationTargetApplication)
}

// ApplicationName is the Application the target is, or belongs to, or "".
func (t *OperationTarget) ApplicationName() string {
	if t.Kind == OperationTargetApplication {
		return t.Name
	}
	return t.Application
}

// OperationInvoker is who asked for an Operation, as the API server authenticated them.
type OperationInvoker struct {
	User string `json:"user"`
	// +optional
	Groups []string `json:"groups,omitempty"`
	// Person is who opened the session, where User is a role they assumed, whose holders share it. The webhook writes it.
	// +optional
	Person string `json:"person,omitempty"`
	// Credential is the ID of what the request was made with, where User is a role: the session it belongs to has to be
	// open when the first step runs. The webhook writes it.
	// +optional
	Credential string `json:"credential,omitempty"`
}

// OperationFailureRetention is what the TTL does to an Operation that did not succeed.
// +kubebuilder:validation:Enum=Retain;Delete
type OperationFailureRetention string

const (
	// OperationFailureRetain keeps a Failed or Cancelled Operation past its TTL.
	OperationFailureRetain OperationFailureRetention = "Retain"
	// OperationFailureDelete collects it as a Succeeded one is.
	OperationFailureDelete OperationFailureRetention = "Delete"
)

// OperationRetention is how long the record of a finished Operation is kept. It says nothing about the
// resources the Operation created.
type OperationRetention struct {
	// TTLSecondsAfterFinished is how long after finishing the Operation is deleted. Unset uses the cluster
	// default (--default-operation-ttl-seconds); 0 keeps it.
	// +optional
	// +kubebuilder:validation:Minimum=0
	TTLSecondsAfterFinished *int32 `json:"ttlSecondsAfterFinished,omitempty"`

	// OnFailure is whether a Failed or Cancelled Operation is kept past its TTL.
	// +optional
	// +kubebuilder:default=Retain
	OnFailure OperationFailureRetention `json:"onFailure,omitempty"`
}

// OperationSpec is the spec of Operation. It is immutable: an Operation records one invocation.
// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="spec is immutable; create another Operation instead"
type OperationSpec struct {
	// Template is the name of the OperationTemplate to invoke, resolved in the Operation's own namespace
	// first, then vela-system. One a crate ships is named <crate>/<line>/<name>, as a component's type is.
	// +kubebuilder:validation:MinLength=1
	Template string `json:"template"`

	// Target is what the Operation runs against. Required for every attach.scope except None, which must
	// omit it.
	// +optional
	Target *OperationTarget `json:"target,omitempty"`

	// Invoker is who created the Operation. The webhook writes it from the request, and refuses any other value.
	// +optional
	Invoker *OperationInvoker `json:"invoker,omitempty"`

	// Clusters are where the Operation runs, one workflow in each. Left out, the webhook writes every cluster the target
	// is dispatched to that the template's clusterSelector allows, and "local", the hub, for a template with no target.
	// +optional
	// +listType=set
	Clusters []string `json:"clusters,omitempty"`

	// Parameters are the values for the template's parameter schema.
	// +kubebuilder:pruning:PreserveUnknownFields
	// +optional
	Parameters *runtime.RawExtension `json:"parameters,omitempty"`

	// Migration is the change of type the Operation migrates its target Component through. Only KubeVela writes it, and
	// the template is then one of vela-system.
	// +optional
	Migration *OperationMove `json:"migration,omitempty"`

	// Removal is what goes when the target component, Application, Tenant, Project or addon does, as it was when it was deleted. Only KubeVela writes it.
	// +optional
	Removal *OperationRemoved `json:"removal,omitempty"`

	// Upgrade is the move of the target addon, or of the blueprint of the target Tenant or cluster, from one version to a later one. Only KubeVela writes it.
	// +optional
	Upgrade *OperationUpgraded `json:"upgrade,omitempty"`

	// Pool is the ClusterPool that waits for the Operation. Only KubeVela writes it, for one of the pool's operations.
	// +optional
	Pool *OperationPool `json:"pool,omitempty"`

	// Retention is how long the finished Operation is kept.
	// +optional
	Retention *OperationRetention `json:"retention,omitempty"`
}

// OperationMove is the change of a Component, or of a part of one, from one type to another.
type OperationMove struct {
	// Part is the path of the part that changes, as in shop/store, where the Component is a composition. It is empty where the
	// Component itself does.
	// +optional
	Part string `json:"part,omitempty"`
	// From is the type the Component had.
	// +kubebuilder:validation:MinLength=1
	From string `json:"from"`
	// To is the type it changes to.
	// +kubebuilder:validation:MinLength=1
	To string `json:"to"`
	// Revision is the ApplicationRevision that had it as From.
	// +kubebuilder:validation:MinLength=1
	Revision string `json:"revision"`
	// ChangedBy is who changed it, who may not approve the Operation. It is empty where nobody is on record.
	// +optional
	ChangedBy string `json:"changedBy,omitempty"`
}

// OperationPool is the ClusterPool, in the Operation's namespace, that waits for it, and for what.
type OperationPool struct {
	// Name of the ClusterPool.
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
	// Cluster is the SpokeCluster of the pool that it is for.
	// +kubebuilder:validation:MinLength=1
	Cluster string `json:"cluster"`
	// When is the point in the cluster's life that waits, as in the pool's spec.operations.
	// +kubebuilder:validation:Enum=join;beforeUpdate;afterUpdate;beforeRemove
	When string `json:"when"`
	// Timeout is how long the Operation has to succeed, from when it is created. It is ended then, and the pool waits for
	// somebody to restart or skip it. Left out, it has as long as it takes.
	// +optional
	Timeout *metav1.Duration `json:"timeout,omitempty"`
}

// OperationRemoved is a component, an Application, a Tenant, a Project, an addon or a cluster that is being removed, with what
// the steps read of it in context.tenant, context.project, context.spokeCluster and context.removal, also once it is gone.
// +kubebuilder:validation:XValidation:rule="[has(self.addon), has(self.application), has(self.component), has(self.cluster), has(self.tenantPath)].exists_one(given, given)",message="it is of an addon, of an Application, of a component, of a cluster, or of a Tenant or a Project, which have a tenantPath"
type OperationRemoved struct {
	// UID of the target, or of the Application the component is in, since another of its name may come after it.
	UID types.UID `json:"uid"`
	// RemovedBy is who removed it, who may not approve the Operation. It is unset where nobody is on record for deleting
	// it, and then nobody may approve: status.removedBy is whoever deletes it again.
	// +optional
	RemovedBy *OperationActor `json:"removedBy,omitempty"`
	// Namespace is the target's own in the hub: the one a Tenant shares with its projects, the Project's, the Application's,
	// also for a component of it, the SpokeCluster's, or that of the addon's.
	// +kubebuilder:validation:MinLength=1
	Namespace string `json:"namespace"`
	// TenantPath is the Tenant, or the Project's, below those above it.
	// +optional
	// +kubebuilder:validation:MinItems=1
	TenantPath []string `json:"tenantPath,omitempty"`
	// TenantAttributes are the Tenant's, with those it inherits.
	// +optional
	TenantAttributes map[string]string `json:"tenantAttributes,omitempty"`
	// Projects are those that go: each of the Tenant's, or the Project itself.
	// +optional
	Projects []OperationRemovedProject `json:"projects,omitempty"`
	// Addon is the addon that goes.
	// +optional
	Addon *OperationRemovedAddon `json:"addon,omitempty"`
	// Application is the Application that goes, where it is no addon's.
	// +optional
	Application *OperationRemovedApplication `json:"application,omitempty"`
	// Component is the component that leaves the cluster the Operation runs in.
	// +optional
	Component *OperationLeavingComponent `json:"component,omitempty"`
	// Cluster is the cluster that goes, as it was when its SpokeCluster was deleted.
	// +optional
	Cluster *OperationRemovedCluster `json:"cluster,omitempty"`
}

// OperationActor is who did something that an Operation is for. It is empty where no one person did.
type OperationActor struct {
	// User is the username it was done under.
	// +optional
	User string `json:"user,omitempty"`
	// Person is who was behind User, where that is a role they assumed.
	// +optional
	Person string `json:"person,omitempty"`
	// Time is when.
	// +optional
	Time *metav1.Time `json:"time,omitempty"`
}

// OperationRemovedCluster is a cluster whose SpokeCluster is being removed.
type OperationRemovedCluster struct {
	OperationCluster `json:",inline"`
	// Destroyed is whether the cluster itself is deleted. Otherwise KubeVela only lets go of it, and it runs on.
	// +optional
	Destroyed bool `json:"destroyed,omitempty"`
}

// OperationCluster is what steps read of a cluster in context.spokeCluster, but for its name and namespace.
type OperationCluster struct {
	// Labels of the SpokeCluster.
	// +optional
	Labels map[string]string `json:"labels,omitempty"`
	// KubernetesVersion it runs.
	// +optional
	KubernetesVersion string `json:"kubernetesVersion,omitempty"`
	// Platform it is on, such as eks.
	// +optional
	Platform string `json:"platform,omitempty"`
	// Region it is in.
	// +optional
	Region string `json:"region,omitempty"`
	// Blueprint it was last sent. It is left out where it has none.
	// +optional
	Blueprint *OperationClusterBlueprint `json:"blueprint,omitempty"`
	// PlaneOutputs are the outputs of its planes, by the name of the plane. They never hold a credential.
	// +optional
	PlaneOutputs map[string]map[string]string `json:"planeOutputs,omitempty"`
	// Applications that are on it.
	// +optional
	Applications []OperationClusterApplication `json:"applications,omitempty"`
}

// OperationClusterBlueprint is a version of a ClusterBlueprint.
type OperationClusterBlueprint struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// OperationClusterApplication is an Application on a cluster.
type OperationClusterApplication struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
}

// OperationLeavingComponent is a component that leaves a cluster, as it last was there. Its properties are left out, since
// they may hold credentials.
type OperationLeavingComponent struct {
	// Part is the path of the part that leaves, as in shop/store, where the target is a composition and only a part of it
	// goes. The rest here is then the part's. It is empty where the component itself leaves.
	// +optional
	Part string `json:"part,omitempty"`
	// Type it was, as the Application wrote it.
	// +kubebuilder:validation:MinLength=1
	Type string `json:"type"`
	// Revision is the ApplicationRevision that last had it there.
	// +kubebuilder:validation:MinLength=1
	Revision string `json:"revision"`
	// Namespace it is in there.
	// +optional
	Namespace string `json:"namespace,omitempty"`
}

// OperationRemovedApplication is an Application that is being removed. The properties of its components are left out, since
// they may hold credentials.
type OperationRemovedApplication struct {
	// Components it has.
	// +optional
	Components []OperationRemovedComponent `json:"components,omitempty"`
	// Clusters it has objects in.
	// +optional
	Clusters []string `json:"clusters,omitempty"`
}

// OperationRemovedComponent is a component of an Application that is being removed.
type OperationRemovedComponent struct {
	Name string `json:"name"`
	// Type as the Application writes it.
	Type string `json:"type"`
}

// OperationRemovedAddon is an addon that is being removed. Its parameters are left out, since they may hold credentials.
type OperationRemovedAddon struct {
	// Version that was enabled last.
	// +optional
	Version string `json:"version,omitempty"`
	// Clusters it has objects in.
	// +optional
	Clusters []string `json:"clusters,omitempty"`
}

// OperationUpgraded is an addon, or the blueprint of a Tenant or a cluster, that is being upgraded, with what the steps read of it in
// context.upgrade. Its parameters are left out, since they may hold credentials.
type OperationUpgraded struct {
	// UID of the addon's Application, of the Tenant or of the SpokeCluster, since another of its name may come after it.
	UID types.UID `json:"uid"`
	// Namespace of the addon's Application or of the SpokeCluster, or the one the Tenant shares with its projects.
	// +kubebuilder:validation:MinLength=1
	Namespace string `json:"namespace"`
	// From is the version that is there.
	// +kubebuilder:validation:MinLength=1
	From string `json:"from"`
	// To is the version it moves to.
	// +kubebuilder:validation:MinLength=1
	To string `json:"to"`
	// Revision is the ApplicationRevision that installed From, or the TenantBlueprintRevision or ClusterBlueprintRevision
	// of it.
	// +kubebuilder:validation:MinLength=1
	Revision string `json:"revision"`
	// ChangedBy is who moved it to the other version, who may not approve the Operation. It is unset where nobody is on record.
	// +optional
	ChangedBy *OperationActor `json:"changedBy,omitempty"`
	// Clusters it has objects in, that the Tenant's projects have environments on, or the cluster itself.
	// +optional
	Clusters []string `json:"clusters,omitempty"`
	// Tenant is the Tenant whose blueprint it is.
	// +optional
	Tenant *OperationUpgradedTenant `json:"tenant,omitempty"`
	// Cluster is the cluster whose blueprint it is.
	// +optional
	Cluster *OperationUpgradedCluster `json:"cluster,omitempty"`
}

// OperationUpgradedCluster is a cluster whose blueprint is being upgraded.
type OperationUpgradedCluster struct {
	// Blueprint is the name of the ClusterBlueprint, which is in the SpokeCluster's namespace.
	// +kubebuilder:validation:MinLength=1
	Blueprint string `json:"blueprint"`
	// Since is when the cluster was first sent the version it moves from.
	// +optional
	Since *metav1.Time `json:"since,omitempty"`
}

// OperationUpgradedTenant is a Tenant whose blueprint is being upgraded.
type OperationUpgradedTenant struct {
	// Blueprint is the name of the TenantBlueprint.
	// +kubebuilder:validation:MinLength=1
	Blueprint string `json:"blueprint"`
	// BlueprintNamespace is where it is.
	// +kubebuilder:validation:MinLength=1
	BlueprintNamespace string `json:"blueprintNamespace"`
	// Since is when the Tenant came to be on the version it moves from.
	// +optional
	Since *metav1.Time `json:"since,omitempty"`
	// Path is the Tenant, below those above it.
	// +kubebuilder:validation:MinItems=1
	Path []string `json:"path"`
	// Attributes are the Tenant's, with those it inherits.
	// +optional
	Attributes map[string]string `json:"attributes,omitempty"`
	// Projects are the Tenant's.
	// +optional
	Projects []OperationRemovedProject `json:"projects,omitempty"`
}

// OperationRemovedProject is a Project that is being removed, or whose Tenant is being removed or upgraded.
type OperationRemovedProject struct {
	Name string `json:"name"`
	// Namespace is its own in the hub.
	Namespace string `json:"namespace"`
	// +optional
	Attributes map[string]string `json:"attributes,omitempty"`
	// Environments are the project's, by name.
	// +optional
	Environments map[string]OperationRemovedEnvironment `json:"environments,omitempty"`
}

// OperationRemovedEnvironment is where an environment is.
type OperationRemovedEnvironment struct {
	Namespace string `json:"namespace"`
	// +optional
	Clusters []string `json:"clusters,omitempty"`
}

// OperationMigrationStatus is how the Component stands as the type it moves to. The Application's rollout writes it, for the
// migrate-component step that waits on it.
type OperationMigrationStatus struct {
	// StepSession is the ID of the run of the step it was applied for.
	StepSession string `json:"stepSession"`
	// Healthy is whether it has been healthy since.
	// +optional
	Healthy bool `json:"healthy,omitempty"`
	// Message is why it is not.
	// +optional
	Message string `json:"message,omitempty"`
}

// OperationPhase is the terminal/non-terminal phase of an Operation run.
type OperationPhase string

const (
	// OperationPhasePending means the Operation has not started running yet.
	OperationPhasePending OperationPhase = "Pending"
	// OperationPhaseRunning means the Operation's workflow is executing.
	OperationPhaseRunning OperationPhase = "Running"
	// OperationPhaseSucceeded means the Operation's workflow finished
	// successfully. Terminal, until somebody restarts it.
	OperationPhaseSucceeded OperationPhase = "Succeeded"
	// OperationPhaseFailed means the Operation's workflow finished with an
	// error. Terminal, until somebody restarts it.
	OperationPhaseFailed OperationPhase = "Failed"
	// OperationPhaseSuspended means the workflow is paused (a `suspend` step,
	// or a manual `vela operation suspend`). Non-terminal: a
	// `vela operation resume` (or a resolved suspend step) is what moves it
	// forward.
	OperationPhaseSuspended OperationPhase = "Suspended"
	// OperationPhaseCancelled means a human stopped the operation before it
	// reached a natural terminal phase. Terminal.
	OperationPhaseCancelled OperationPhase = "Cancelled"
)

// OperationStepAttempt records one completed execution of a single workflow
// step -- logged the moment that execution reaches a terminal phase
// (succeeded, failed, or skipped), whether or not it's ever superseded by a
// restart. A step that succeeds on its first try, with no restart ever
// happening, still gets one recorded here. Nested under the step's own
// entry in OperationWorkflowStatus.Steps (OperationWorkflowStepStatus.
// Attempts) -- kept as its own type, rather than folded into
// OperationWorkflowStepStatus directly, only because it's also the payload
// type OperationWorkflowStatus.StepAttempts moves briefly during a restart
// (see that field's doc).
type OperationStepAttempt struct {
	// AttemptNumber is the 1-based ordinal of this attempt for the step.
	AttemptNumber int64 `json:"attemptNumber"`
	// ID is the embedded engine's own execution ID for this attempt
	// (WorkflowStepStatus.ID). Used to detect whether a given execution has
	// already been recorded, so a step sitting in a terminal phase across
	// many reconciles doesn't get logged more than once; also a
	// correlation key back to whatever the step's own type named using
	// context.stepSessionID (e.g. a Job name).
	// +optional
	ID string `json:"id,omitempty"`
	// Phase is this attempt's terminal WorkflowStepPhase.
	// +optional
	Phase workflowv1alpha1.WorkflowStepPhase `json:"phase,omitempty"`
	// Message carries this attempt's message, if any.
	// +optional
	Message string `json:"message,omitempty"`
	// Reason carries this attempt's reason, if any.
	// +optional
	Reason string `json:"reason,omitempty"`
	// StartTime is when this attempt of the step first executed.
	// +optional
	StartTime metav1.Time `json:"startTime,omitempty"`
	// TriggeredBy names how this attempt started, e.g.
	// "vela operation restart --step backup". Empty for the original run.
	// +optional
	TriggeredBy string `json:"triggeredBy,omitempty"`
}

// OperationWorkflowStepStatus is one workflow step's live status, wrapping
// the embedded engine's own per-step status (from github.com/kubevela/workflow)
// with this step's attempt history. The controller appends to Attempts the
// moment this step's execution reaches a terminal phase (see
// recordStepCompletion in pkg/controller/.../operation/generator.go) --
// every completed run gets logged, not only ones later superseded by a
// restart. A restart of this step reuses the same step name but generates a
// fresh embedded WorkflowStepStatus.ID (the engine looks up the ID by name
// and only reuses it if a live entry with that name still exists -- see
// generateStepID upstream -- which is also exactly why a restart must
// remove, not reset in place, the target step's entry: reusing the ID would
// reuse the prior attempt's Job name too). Attempts already recorded on the
// entry a restart is about to remove get preserved via
// OperationWorkflowStatus.StepAttempts until the step reappears.
type OperationWorkflowStepStatus struct {
	// WorkflowStepStatus is this step's live status, reused verbatim from
	// github.com/kubevela/workflow.
	workflowv1alpha1.WorkflowStepStatus `json:",inline"`

	// Attempts is prior-attempt history for this step, most recent last.
	// +optional
	Attempts []OperationStepAttempt `json:"attempts,omitempty"`
}

// OperationWorkflowStatus is the workflow status for one cluster.
//
// This does not inline workflowv1alpha1.WorkflowRunStatus verbatim the way
// an early draft did -- Steps needs to be OperationWorkflowStepStatus
// (attempts nested per-step) instead of the vendored WorkflowStepStatus, and
// a Go JSON tag can only route to one field at a given nesting depth: had
// Steps stayed inlined from the embed while also being redeclared here to
// change its element type, the *embedded* copy (what
// pkg/controller/.../operation.buildWorkflowInstance actually feeds back to
// the engine to resume mid-workflow) would silently unmarshal as empty on
// every read, and the engine would re-run every step from scratch on every
// reconcile. So every other field WorkflowRunStatus carries is declared
// explicitly below instead, mirroring its JSON shape field-for-field.
type OperationWorkflowStatus struct {
	// ConditionedStatus carries this workflow's conditions, mirroring the
	// same embed upstream's WorkflowRunStatus carries. Nothing currently
	// populates it (the embedded engine's own executor never calls
	// SetConditions on the status it returns), but it's kept here for API
	// parity with upstream rather than silently dropped -- an external
	// consumer reading this type shouldn't lose a field the un-reshaped
	// version exposed.
	condition.ConditionedStatus `json:",inline"`

	// Cluster this workflow is for. Its steps run on the hub, and read this cluster's instance of the target.
	Cluster string `json:"cluster"`

	// Namespace the target Component is in there.
	// +optional
	Namespace string `json:"namespace,omitempty"`

	// Mode is the embedded engine's own step/sub-step execution mode. Same
	// JSON tag as upstream (no omitempty -- WorkflowExecuteMode is a
	// struct, its own fields are what carry omitempty).
	Mode oamv1alpha1.WorkflowExecuteMode `json:"mode"`
	// Phase is the embedded engine's own workflow-run phase (its JSON tag
	// is "status" upstream; kept identical here). Empty until the workflow starts.
	Phase workflowv1alpha1.WorkflowRunPhase `json:"status"`
	// Message carries the embedded engine's own message, if any.
	// +optional
	Message string `json:"message,omitempty"`
	// Suspend mirrors the embedded engine's own suspend flag.
	Suspend bool `json:"suspend"`
	// +optional
	SuspendState string `json:"suspendState,omitempty"`
	// Terminated mirrors the embedded engine's own terminated flag.
	Terminated bool `json:"terminated"`
	// Finished mirrors the embedded engine's own finished flag.
	Finished bool `json:"finished"`
	// +optional
	ContextBackend *corev1.ObjectReference `json:"contextBackend,omitempty"`

	// Steps is the per-step status. Unlike the embedded engine's own
	// WorkflowStepStatus, each entry carries its own Attempts history
	// alongside its live status -- see OperationWorkflowStepStatus.
	// +optional
	Steps []OperationWorkflowStepStatus `json:"steps,omitempty"`

	// +optional
	StartTime metav1.Time `json:"startTime,omitempty"`
	// +optional
	EndTime metav1.Time `json:"endTime,omitempty"`

	// StepAttempts holds a step's attempt history only transiently, for the
	// single reconcile between a restart removing that step's live entry
	// (from Steps, above) and the engine recreating it: with nowhere on a
	// (currently nonexistent) entry to nest Attempts, the history has to
	// wait here until the step reappears, at which point it's merged into
	// that entry's own Attempts and cleared from here. In steady state
	// (nothing mid-restart) this is empty.
	// +optional
	StepAttempts map[string][]OperationStepAttempt `json:"stepAttempts,omitempty"`

	// Children are the Operations this workflow's dispatch-operations steps started. One that is over stays as it was then,
	// whatever is done to it, or to its record, afterwards.
	// +optional
	// +listType=map
	// +listMapKey=name
	Children []OperationChild `json:"children,omitempty"`

	// Sources are the template's sources that this workflow's steps have read.
	// +optional
	// +listType=map
	// +listMapKey=name
	Sources []OperationSourceStatus `json:"sources,omitempty"`

	// SourcesRefreshedAt is when a restart asked for the sources to be read anew. The shared cache is not believed about
	// anything it read earlier.
	// +optional
	SourcesRefreshedAt *metav1.Time `json:"sourcesRefreshedAt,omitempty"`
}

// OperationSourceStatus is what came of reading a source. It never holds the values.
type OperationSourceStatus struct {
	// Name of the source.
	Name string `json:"name"`
	// Phase is Resolved or Failed.
	Phase string `json:"phase"`
	// Message says why it failed, or where the value came from.
	// +optional
	Message string `json:"message,omitempty"`
	// ResolvedAt is when the run first had its value.
	// +optional
	ResolvedAt *metav1.Time `json:"resolvedAt,omitempty"`
	// ReadBySteps are the steps that read it.
	// +optional
	ReadBySteps []string `json:"readBySteps,omitempty"`
}

// OperationChild is an Operation another one started, and how it stands.
type OperationChild struct {
	// Name of the Operation, in the same namespace.
	Name string `json:"name"`
	// Step that dispatched it.
	Step string `json:"step"`
	// Template it runs.
	Template string `json:"template"`
	// Component it runs against.
	Component string `json:"component"`
	// Cluster it runs in.
	Cluster string `json:"cluster"`
	// Phase it was last seen in. Empty until it is started.
	// +optional
	Phase OperationPhase `json:"phase,omitempty"`
	// Message says why it is in that phase.
	// +optional
	Message string `json:"message,omitempty"`
}

// Over reports whether nothing more will come of c for the step that dispatched it.
func (c *OperationChild) Over() bool {
	return c.Phase == OperationPhaseSucceeded || c.Phase == OperationPhaseFailed || c.Phase == OperationPhaseCancelled
}

// OperationTemplateSnapshot is a template as an Operation found it, and where.
type OperationTemplateSnapshot struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	// Generation of the template when it was read.
	// +optional
	Generation int64                 `json:"generation,omitempty"`
	Spec       OperationTemplateSpec `json:"spec"`

	// StepDefinitions are the revisions the steps' types stood for when the Operation started.
	// +optional
	StepDefinitions []OperationStepDefinition `json:"stepDefinitions,omitempty"`

	// SourceDefinitions are the revisions the sources' types stood for when the Operation started.
	// +optional
	SourceDefinitions []OperationStepDefinition `json:"sourceDefinitions,omitempty"`
}

// OperationStepDefinition is the DefinitionRevision a step's or a source's type stands for throughout an Operation.
type OperationStepDefinition struct {
	// Type as the template writes it.
	Type string `json:"type"`
	// Namespace of the DefinitionRevision.
	Namespace string `json:"namespace"`
	// Revision is the DefinitionRevision's name.
	Revision string `json:"revision"`
	// Idempotent is whether a step's definition said that the step is safe to run again.
	// +optional
	Idempotent bool `json:"idempotent,omitempty"`
}

// OperationDefinitions are the definitions an Operation started with, compressed.
type OperationDefinitions struct {
	compression.CompressedText `json:",inline"`
}

// OperationResolved is what an Operation settled when it started.
type OperationResolved struct {
	// Parameters are spec.parameters with the template's defaults, as context.operationParams gives them.
	// +kubebuilder:pruning:PreserveUnknownFields
	// +optional
	Parameters *runtime.RawExtension `json:"parameters,omitempty"`

	// RunAs is the user the steps act as, throughout the Operation.
	// +optional
	RunAs string `json:"runAs,omitempty"`

	// Approval is which of the template's approval rules apply to the run. A restart works them out again.
	// +optional
	Approval *OperationResolvedApproval `json:"approval,omitempty"`
}

// OperationResolvedApproval is what came of a template's approval rules.
type OperationResolvedApproval struct {
	// Rules are those that apply.
	// +optional
	Rules []OperationMatchedRule `json:"rules,omitempty"`
}

// OperationMatchedRule is an approval rule that applies to a run.
type OperationMatchedRule struct {
	// Rule is its place in the template's spec.approval.rules, from 0.
	Rule int32 `json:"rule"`

	// Cluster is the first one it matched in.
	Cluster string `json:"cluster"`

	// Message says why it could not be worked out, in which case it applies.
	// +optional
	Message string `json:"message,omitempty"`
}

const (
	// OperationConditionAdmitted is whether KubeVela's webhook checked the Operation, and its template was found.
	OperationConditionAdmitted = "Admitted"
	// OperationConditionLeaseHeld is whether the Operation holds its target. Absent where it needs no lease.
	OperationConditionLeaseHeld = "LeaseHeld"
	// OperationConditionReady is whether the Operation has Succeeded.
	OperationConditionReady = "Ready"
)

// What KubeVela writes on an Operation that another one dispatched, and nobody else may.
const (
	// LabelOperationParent is the Operation that dispatched it, shortened as a child's name is where it is no label value.
	LabelOperationParent = "operation.oam.dev/parent"
	// LabelOperationDepth is how many Operations are above it.
	LabelOperationDepth = "operation.oam.dev/depth"
	// AnnotationOperationStep is the step that dispatched it.
	AnnotationOperationStep = "operation.oam.dev/step"
	// AnnotationOperationStepSession is the run of that step it was created in.
	AnnotationOperationStepSession = "operation.oam.dev/step-session"
)

// OperationFinalizer keeps an Operation until its run has ended and its target is released.
const OperationFinalizer = "operation.oam.dev/finalizer"

// OperationStatus is the status of Operation.
type OperationStatus struct {
	// Phase is the terminal/non-terminal phase of this Operation.
	Phase OperationPhase `json:"phase,omitempty"`

	// Message carries a human-readable explanation, mainly used when Phase
	// is Failed before a workflow could even start (e.g. template/target
	// resolution failure).
	// +optional
	Message string `json:"message,omitempty"`

	// Conditions are Admitted, LeaseHeld while the Operation holds its target, and Ready once it has Succeeded.
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// StartTime is when the Operation began running.
	// +optional
	StartTime metav1.Time `json:"startTime,omitempty"`

	// FirstStepTime is when a step was first run in any cluster, since the last restart if there was one. Until then the
	// run is refused once the access session it was asked for from ends.
	// +optional
	FirstStepTime *metav1.Time `json:"firstStepTime,omitempty"`

	// Restarted is who restarted the run last. It goes on for them rather than for spec.invoker, who stays on record as
	// who created it. Unset where KubeVela started the Operation for a change that waits for it.
	// +optional
	Restarted *OperationRestarted `json:"restarted,omitempty"`

	// CompletionTime is when the Operation reached a terminal phase.
	// +optional
	CompletionTime *metav1.Time `json:"completionTime,omitempty"`

	// Template is the template as it was when the Operation started. Every reconcile and restart runs from it.
	// +optional
	Template *OperationTemplateSnapshot `json:"template,omitempty"`

	// ChildTemplates are the templates the Operation may dispatch, and those they may in turn, as they were when it
	// started. A child runs from the copy here.
	// +optional
	// +kubebuilder:validation:MaxItems=16
	ChildTemplates []OperationTemplateSnapshot `json:"childTemplates,omitempty"`

	// Definitions are the step and source definitions that template and childTemplates name, as they were when the
	// Operation started. It runs from these, so it ends as it began when one is upgraded or uninstalled meanwhile.
	// +optional
	Definitions *OperationDefinitions `json:"definitions,omitempty"`

	// Resolved is what was settled when the Operation started. A restart does not settle it again.
	// +optional
	Resolved *OperationResolved `json:"resolved,omitempty"`

	// Workflows holds one entry for each of spec.clusters.
	// +optional
	// +listType=map
	// +listMapKey=cluster
	Workflows []OperationWorkflowStatus `json:"workflows,omitempty"`

	// WaitsFor is the Operation that has the target, while this one is Pending on it.
	// +optional
	WaitsFor *OperationWaitsFor `json:"waitsFor,omitempty"`

	// StartsAt is when the run may take its first step, while it waits out its template's startDelay.
	// +optional
	StartsAt *metav1.Time `json:"startsAt,omitempty"`

	// Starting are the steps being run that are not safe to repeat, written before they are and cleared with what came of
	// them. One still here after KubeVela stopped may or may not have done its work, so the run is Suspended for a person
	// to look.
	// +optional
	Starting []OperationStepRef `json:"starting,omitempty"`

	// Migration is what came of applying the Component as the type it moves to.
	// +optional
	Migration *OperationMigrationStatus `json:"migration,omitempty"`

	// RemovedBy is who deleted what the Operation removes, once they can be named, where spec.removal.removedBy names nobody.
	// +optional
	RemovedBy *OperationActor `json:"removedBy,omitempty"`

	// Skipped is set once the change that waited for the Operation is let go on without it.
	// +optional
	Skipped *OperationSkipped `json:"skipped,omitempty"`

	// Request is what somebody asks KubeVela to do to the run. It is the one part of the status a person may write;
	// KubeVela clears it once done and records it in Attempts.
	// +optional
	Request *OperationRequest `json:"request,omitempty"`

	// Approval is what the run waits, or waited, for somebody to approve. A restart asks for it again.
	// +optional
	Approval *OperationApprovalStatus `json:"approval,omitempty"`

	// Attempts are what people did to the run, the latest last. Only the last 50 are kept.
	// +optional
	Attempts []OperationAttempt `json:"attempts,omitempty"`

	// DroppedAttempts is how many earlier attempts are no longer in Attempts.
	// +optional
	DroppedAttempts int64 `json:"droppedAttempts,omitempty"`
}

// OperationRestarted is who a run goes on for since it was restarted.
type OperationRestarted struct {
	OperationInvoker `json:",inline"`
	// Time KubeVela restarted it.
	Time metav1.Time `json:"time"`
	// StepSession is the run of the parent's step that restarted it, where the parent did.
	// +optional
	StepSession string `json:"stepSession,omitempty"`
}

// CurrentInvoker is who the run is for: whoever restarted it last, or else whoever created it.
func (in *Operation) CurrentInvoker() *OperationInvoker {
	if in.Status.Restarted != nil {
		return &in.Status.Restarted.OperationInvoker
	}
	return in.Spec.Invoker
}

// OperationSkipped is how a change came to go on without its Operation having Succeeded.
type OperationSkipped struct {
	// By is who skipped it. It is empty where the template's timeout did.
	// +optional
	By string `json:"by,omitempty"`
	// Time it was.
	Time metav1.Time `json:"time"`
}

// OperationWaitsFor is another Operation in the namespace, with the same target.
type OperationWaitsFor struct {
	Operation string `json:"operation"`
	// Cluster is where it has the target.
	Cluster string `json:"cluster"`
}

// OperationAction is something a person may do to a run.
// +kubebuilder:validation:Enum=restart;resume;suspend;terminate;approve;skip
type OperationAction string

const (
	// OperationActionRestart runs the workflow again, from its first step or a named one.
	OperationActionRestart OperationAction = "restart"
	// OperationActionResume lets a Suspended run go on.
	OperationActionResume OperationAction = "resume"
	// OperationActionSuspend holds a Running run.
	OperationActionSuspend OperationAction = "suspend"
	// OperationActionTerminate ends the run as Cancelled.
	OperationActionTerminate OperationAction = "terminate"
	// OperationActionApprove lets a run go on past the steps it waits for approval of.
	OperationActionApprove OperationAction = "approve"
	// OperationActionSkip has the change that waits for a run go on without it, ending the run if it is not over.
	OperationActionSkip OperationAction = "skip"
)

// OperationStepRef is a step in one of the run's clusters.
type OperationStepRef struct {
	Cluster string `json:"cluster"`
	Step    string `json:"step"`
}

// OperationRequest asks for an action on the run.
type OperationRequest struct {
	Action OperationAction `json:"action"`

	// Cluster whose workflow to restart, leaving the others as they are. Unset acts on all of them.
	// +optional
	Cluster string `json:"cluster,omitempty"`

	// Step to act on, or to restart from. Unset acts on the whole workflow.
	// +optional
	Step string `json:"step,omitempty"`

	// Force restarts an Operation that Succeeded, or one whose steps are not all declared safe to run again.
	// +optional
	Force bool `json:"force,omitempty"`

	// FailedOnly restarts from the first dispatch-operations step, or from the one Step names, with a child that did not
	// succeed, and of its children restarts only those.
	// +optional
	FailedOnly bool `json:"failedOnly,omitempty"`

	// Only restarts Step and leaves the steps after it as they are. All of them must be over already.
	// +optional
	Only bool `json:"only,omitempty"`

	// RefreshInputs has the steps a restart runs read the template's sources anew, past what the run or the shared cache
	// holds of them.
	// +optional
	RefreshInputs bool `json:"refreshInputs,omitempty"`

	// StepSession is the run of the parent's step that restarts its child. Only KubeVela writes it.
	// +optional
	StepSession string `json:"stepSession,omitempty"`

	// By is who asked. The webhook writes it from the request, and refuses any other value.
	// +optional
	By string `json:"by,omitempty"`

	// Person is who opened the session, where By is a role they assumed. The webhook writes it.
	// +optional
	Person string `json:"person,omitempty"`

	// Invoker is who a restarted run goes on for. The webhook writes it from the request, for a restart only.
	// +optional
	Invoker *OperationInvoker `json:"invoker,omitempty"`

	// Time of the request, written by the webhook.
	// +optional
	Time *metav1.Time `json:"time,omitempty"`
}

// OperationApprovalStatus is how the approval of a run stands.
type OperationApprovalStatus struct {
	// WaitingFor are the steps the run waits to be let into. Empty once it is approved.
	// +optional
	WaitingFor []OperationStepRef `json:"waitingFor,omitempty"`

	// Needed is how many people must approve.
	// +optional
	Needed int32 `json:"needed,omitempty"`

	// Since is when the run began to wait.
	// +optional
	Since *metav1.Time `json:"since,omitempty"`

	// ExpiresAt is when the run is Cancelled if it still waits.
	// +optional
	ExpiresAt *metav1.Time `json:"expiresAt,omitempty"`

	// Approvals given so far, one a person.
	// +optional
	Approvals []OperationApprovalGiven `json:"approvals,omitempty"`

	// RestartedBy is who restarted the run last, whether or not it then waits for approval. They may not approve it, nor
	// may the invoker.
	// +optional
	RestartedBy string `json:"restartedBy,omitempty"`
}

// OperationApprovalGiven is one person's approval.
type OperationApprovalGiven struct {
	By   string      `json:"by"`
	Time metav1.Time `json:"time"`
}

// OperationAttempt records one request and what came of it.
type OperationAttempt struct {
	Action OperationAction `json:"action"`

	// By is who asked.
	// +optional
	By string `json:"by,omitempty"`

	// Person is who opened the session, where By is a role they assumed.
	// +optional
	Person string `json:"person,omitempty"`

	// Cluster the request named.
	// +optional
	Cluster string `json:"cluster,omitempty"`

	// Step the request named.
	// +optional
	Step string `json:"step,omitempty"`

	// FailedOnly is whether only children that did not succeed were to be restarted.
	// +optional
	FailedOnly bool `json:"failedOnly,omitempty"`

	// Only is whether no other step was to be restarted.
	// +optional
	Only bool `json:"only,omitempty"`

	// RefreshInputs is whether the sources were to be read anew.
	// +optional
	RefreshInputs bool `json:"refreshInputs,omitempty"`

	// StepSession is the run of the parent's step that asked, where the parent did.
	// +optional
	StepSession string `json:"stepSession,omitempty"`

	// StartTime is when it was asked for.
	// +optional
	StartTime *metav1.Time `json:"startTime,omitempty"`

	// EndTime is when it was over: for a restart or a resume, when the run next finished.
	// +optional
	EndTime *metav1.Time `json:"endTime,omitempty"`

	// Refused is why KubeVela did not do it.
	// +optional
	Refused string `json:"refused,omitempty"`
}

// +kubebuilder:object:root=true

// Operation is the Schema for the Operation API: one run-to-completion
// invocation of an OperationTemplate against a target.
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories={oam},shortName={op,vop}
// +kubebuilder:printcolumn:name="TEMPLATE",type=string,JSONPath=`.spec.template`
// +kubebuilder:printcolumn:name="KIND",type=string,JSONPath=`.spec.target.kind`
// +kubebuilder:printcolumn:name="TARGET",type=string,JSONPath=`.spec.target.name`
// +kubebuilder:printcolumn:name="APPLICATION",type=string,JSONPath=`.spec.target.application`,priority=1
// +kubebuilder:printcolumn:name="CLUSTERS",type=string,JSONPath=`.spec.clusters`,priority=1
// +kubebuilder:printcolumn:name="PHASE",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
// +genclient
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
type Operation struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   OperationSpec   `json:"spec,omitempty"`
	Status OperationStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// OperationList contains a list of Operation.
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
type OperationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Operation `json:"items"`
}

// Hooked reports whether o is for a change that waits for it.
func (o *Operation) Hooked() bool {
	return o.Spec.Migration != nil || o.Spec.Removal != nil || o.Spec.Upgrade != nil || o.Spec.Pool != nil
}

// LetsGo reports whether the change that waits for o may go on.
func (o *Operation) LetsGo() bool {
	return o.Status.Phase == OperationPhaseSucceeded || o.Status.Skipped != nil
}

// AwaitsApproval reports whether the run is held until somebody approves it.
func (o *Operation) AwaitsApproval() bool {
	return !o.IsTerminal() && o.Status.Approval != nil && len(o.Status.Approval.WaitingFor) > 0
}

// IsTerminal reports whether the Operation has reached a phase from which
// it will not progress further without an explicit restart.
func (o *Operation) IsTerminal() bool {
	switch o.Status.Phase {
	case OperationPhaseSucceeded, OperationPhaseFailed, OperationPhaseCancelled:
		return true
	default:
		return false
	}
}
```

## What it adds to other kinds

### Application

`status.operationStatus` holds what `write-status` recorded, `status.leaving` lists the components a cluster still has only because an Operation has yet to let them go, and `status.services[].migration` says how a change of type stands.

```go
// apis/core.oam.dev/common/types.go
// ApplicationOperationStatus is what Operations recorded about a component, or the Application as a whole, in a cluster.
type ApplicationOperationStatus struct {
	// Component is the component it is about. Empty for the Application as a whole.
	// +optional
	Component string `json:"component,omitempty"`

	// Cluster is the cluster it is about, the hub being "local". Empty for what an Operation that runs once
	// for the whole Application recorded.
	// +optional
	Cluster string `json:"cluster,omitempty"`

	// Operation is the last Operation to write it.
	Operation string `json:"operation"`

	// Time is when that was.
	Time metav1.Time `json:"time"`

	// Values is what they recorded, each merged into what was there.
	// +kubebuilder:pruning:PreserveUnknownFields
	// +optional
	Values *runtime.RawExtension `json:"values,omitempty"`
}

// LeavingComponent is a component that a cluster has until an Operation lets it go.
type LeavingComponent struct {
	Component string `json:"component"`
	// Part is the path of the part of Component that leaves, as in shop/store. It is empty where all of Component does.
	// +optional
	Part string `json:"part,omitempty"`
	// Type it was there.
	Type    string `json:"type"`
	Cluster string `json:"cluster"`
	// Namespace it is in there.
	// +optional
	Namespace string `json:"namespace,omitempty"`
	// Revision is the ApplicationRevision that dispatched it there last. It is kept for as long as this is.
	Revision string `json:"revision"`
	// Operation is the name of the Operation, in the Application's namespace. It is empty if there is none yet.
	// +optional
	Operation string       `json:"operation,omitempty"`
	State     LeavingState `json:"state"`
	// Message is what it waits for.
	// +optional
	Message string `json:"message,omitempty"`
}

// LeavingState is how the Operation of a component that leaves a cluster stands.
// +kubebuilder:validation:Enum=Waiting;Failed;Refused
type LeavingState string

// ComponentMigrationState is how a component's migration stands.
// +kubebuilder:validation:Enum=Migrating;MigrationFailed
type ComponentMigrationState string

// ComponentMigrationStatus is a component's change from one type to another, and the Operation it goes through.
type ComponentMigrationStatus struct {
	State ComponentMigrationState `json:"state"`
	// Operation is the name of the Operation, in the Application's namespace.
	Operation string `json:"operation"`
	// From is the type the component had.
	From string `json:"from"`
	// To is the type it changes to.
	To string `json:"to"`
}
```

The annotation `app.oam.dev/component-type-changed-by` holds a JSON object of component name to the person who last changed that component's type. The Application's mutating webhook writes it, over whatever the request says of it.

For a [part of a composition](README.md#a-part-inside-a-composition), `spec.migration` has a `part` and the same kind of annotation, `app.oam.dev/component-changed-by`, names whoever last changed each component in any way. How far a part has got is in its entry in the root ResourceTracker:

```go
// apis/core.oam.dev/v2alpha1/operation_types.go
// OperationMove is the change of a Component, or of a part of one, from one type to another.
type OperationMove struct {
	// Part is the path of the part that changes, as in shop/store, where the Component is a composition. It is empty where the
	// Component itself does.
	// +optional
	Part string `json:"part,omitempty"`
	// From is the type the Component had.
	// +kubebuilder:validation:MinLength=1
	From string `json:"from"`
	// To is the type it changes to.
	// +kubebuilder:validation:MinLength=1
	To string `json:"to"`
	// Revision is the ApplicationRevision that had it as From.
	// +kubebuilder:validation:MinLength=1
	Revision string `json:"revision"`
	// ChangedBy is who changed it, who may not approve the Operation. It is empty where nobody is on record.
	// +optional
	ChangedBy string `json:"changedBy,omitempty"`
}
```

```go
// apis/core.oam.dev/v1beta1/resourcetracker_types.go
// CompositionMigration is a part's change from one type to another, which an
// Operation carries out.
type CompositionMigration struct {
	// From and To are the types, without a version.
	From string `json:"from"`
	To   string `json:"to"`
	// Operation is the name of the one that migrates it.
	Operation string `json:"operation"`
	// Revision is the ApplicationRevision that had it as From.
	Revision string `json:"revision,omitempty"`
	// Since is when the change was first seen.
	Since metav1.Time `json:"since"`
}
```

### WorkflowStepDefinition and steps

A definition says that its step is safe to run again. Upstream has no such field:

```go
// WorkflowStepDefinitionSpec, apis/core.oam.dev/v1beta1
	// Idempotent says the step is safe to run again: doing it twice leaves what
	// doing it once does. Unset means it is not, and an Operation runs such a step
	// again only when somebody forces it.
	// +optional
	Idempotent *bool `json:"idempotent,omitempty"`
```

In CUE it is `attributes: idempotent: true`, and in DefKit `.Idempotent(true)`. `vela def` has to carry it both ways between CUE and the object.

A step's `meta.impact` is a field of `WorkflowStepMeta` in `kubevela/pkg` (`apis/oam/v1alpha1/workflow_types.go`), and the Permissions KEP uses it too.

```go
	// Impact is what the step does to what it acts on. Unset reads as Safe.
	Impact StepImpact `json:"impact,omitempty"`

// StepImpact is what a workflow step does to what it acts on.
// +kubebuilder:validation:Enum=Safe;Disruptive;Irreversible
type StepImpact string
```

### SpokeCluster, Tenant and Project

They gain conditions, not fields: `RemovalHeld` and `UpgradeHeld`, with the reasons [here](implementation.md#conditions-and-reasons).

## OperationReview

What the caller may ask of an Operation as it stands. It is in `vela.oam.dev/v1alpha1`, served by KubeVela's API server where Tenants and Operations are both on. You create one and get the answer: nothing is stored, and the answer lets nobody do anything. Everybody signed in may create one, and it only ever answers for whoever does.

```yaml
apiVersion: vela.oam.dev/v1alpha1
kind: OperationReview
metadata: {namespace: shop}
spec:
  operation: move-store
  request: {action: restart, step: copy}   # leave it out to ask about every action
status:
  actions:
    - action: restart
      allowed: true
      needsForce: true
      reason: "restarting operation move-store needs force: this runs copy again, and no definition says that is safe (idempotent: true)"
      causes: [{type: OperationStepNotRepeatable, cluster: local, step: copy, message: "no definition says step copy is safe to run again"}]
```

| Case | Answer |
|---|---|
| the caller can't read the Operation, or it isn't there | `404`, the same for both |
| they may read it and not write its status | every action, not allowed |
| `--access-mode=audit` | what enforcing would refuse is allowed, with `warnings` |
| an admission policy of the hub's own would refuse it | not known, so it may say allowed |

```go
// pkg/apiserver/apis/v1alpha1/types.go
// OperationReview asks what the caller may ask of an Operation as it stands. Nothing is asked of it and nothing is written,
// and the answer lets nobody do anything: admission decides on a request when it is made.
type OperationReview struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              OperationReviewSpec   `json:"spec"`
	Status            OperationReviewStatus `json:"status,omitempty"`
}

// OperationReviewSpec is what to ask about.
type OperationReviewSpec struct {
	// Operation is its name.
	Operation string `json:"operation"`
	// Request is one to ask about by itself. Without it every action is asked about, each of the whole Operation.
	Request *OperationReviewRequest `json:"request,omitempty"`
}

// OperationReviewRequest is a request of an Operation, as its status.request would have it. Force is left out: the answer
// says whether a restart takes it.
type OperationReviewRequest struct {
	// Action is approve, skip, restart, resume, suspend or terminate.
	Action        string `json:"action"`
	Cluster       string `json:"cluster,omitempty"`
	Step          string `json:"step,omitempty"`
	FailedOnly    bool   `json:"failedOnly,omitempty"`
	Only          bool   `json:"only,omitempty"`
	RefreshInputs bool   `json:"refreshInputs,omitempty"`
}

// OperationReviewStatus is the answer. It can't say what an admission policy of the hub's own would.
type OperationReviewStatus struct {
	Actions []OperationReviewAction `json:"actions,omitempty"`
}

// OperationReviewAction is whether the caller may ask for an action now.
type OperationReviewAction struct {
	Action  string `json:"action"`
	Allowed bool   `json:"allowed"`
	// NeedsForce is set on a restart that is allowed only with force.
	NeedsForce bool `json:"needsForce,omitempty"`
	// Reason is why it is not allowed, or why it takes force.
	Reason string `json:"reason,omitempty"`
	// Causes are what Reason comes down to, where that is more than one thing.
	Causes []OperationReviewCause `json:"causes,omitempty"`
	// Warnings are what KubeVela would say while allowing it.
	Warnings []string `json:"warnings,omitempty"`
}

// OperationReviewCause is one thing in the way of a request, and the step or cluster it is about, if it is about one.
type OperationReviewCause struct {
	Type    string `json:"type,omitempty"`
	Cluster string `json:"cluster,omitempty"`
	Step    string `json:"step,omitempty"`
	Message string `json:"message"`
}
```
