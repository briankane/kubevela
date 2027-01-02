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

package v1alpha1

import (
	"encoding/json"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// Definition is a definition the namespace's project may use, named <home>.<name>.
type Definition struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              DefinitionSpec `json:"spec"`
}

// DefinitionSpec says what the definition is and what lets the project use it.
type DefinitionSpec struct {
	// Kind is component, trait, policy, workflowstep or source.
	Kind string `json:"kind"`
	// Home is the namespace it is installed in: vela-system or the project's own.
	Home        string `json:"home"`
	Name        string `json:"name"`
	Module      string `json:"module,omitempty"`
	Category    string `json:"category,omitempty"`
	Description string `json:"description,omitempty"`
	// APIVersion is the crate line, so with Module and Name it gives what an Application writes as the type.
	APIVersion string `json:"apiVersion,omitempty"`
	Version    string `json:"version,omitempty"`
	// Addon is the addon that installed it.
	Addon string `json:"addon,omitempty"`
	// Abstract definitions are only extended, never used by an Application.
	Abstract bool `json:"abstract,omitempty"`
	// Workload is what a component runs.
	Workload *Workload `json:"workload,omitempty"`
	// AppliesTo is what a trait may be put on.
	AppliesTo []string `json:"appliesTo,omitempty"`
	// Granted names what lets the project use it: the binding and role, or the project's own catalogue.
	Granted string `json:"granted,omitempty"`
	// Schema is the parameter schema as OpenAPI v3 JSON, on get only.
	Schema *runtime.RawExtension `json:"schema,omitempty"`
	// Form holds, under parameters, the form drawn for those parameters, on get only.
	Form *runtime.RawExtension `json:"form,omitempty"`
}

// Workload is what a component runs: a named type, or an API version and kind.
type Workload struct {
	Type       string `json:"type,omitempty"`
	APIVersion string `json:"apiVersion,omitempty"`
	Kind       string `json:"kind,omitempty"`
}

// DefinitionList is a list of Definitions.
type DefinitionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Definition `json:"items"`
}

// Package is a CueX package the project may call functions of, named by its path's role segment (kube-5a8b8be1).
type Package struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              PackageSpec `json:"spec"`
}

// PackageSpec is the package's path and the functions the project may call.
type PackageSpec struct {
	Path      string     `json:"path"`
	Functions []Function `json:"functions"`
}

// Function is one function the project may call: its definition, #effect and #groups.
type Function struct {
	Name   string   `json:"name"`
	Effect string   `json:"effect"`
	Groups []string `json:"groups,omitempty"`
}

// PackageList is a list of Packages.
type PackageList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Package `json:"items"`
}

// Destination is a place the project may deploy to, named <cluster>.<env>.
type Destination struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              DestinationSpec `json:"spec"`
}

// DestinationSpec is the cluster and the env, and the cluster's alias and labels.
type DestinationSpec struct {
	Cluster string `json:"cluster"`
	Env     string `json:"env"`
	Alias   string `json:"alias,omitempty"`
	// Labels are those of the cluster's that the platform shows to projects, for choosing clusters by them.
	Labels map[string]string `json:"labels,omitempty"`
}

// DestinationList is a list of Destinations.
type DestinationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Destination `json:"items"`
}

// Revision is an ApplicationRevision without the code of the definitions it was rendered from.
type Revision struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              RevisionSpec   `json:"spec"`
	Status            RevisionStatus `json:"status,omitempty"`
}

// RevisionSpec is what was deployed.
type RevisionSpec struct {
	// Application is the Application as it was.
	Application runtime.RawExtension `json:"application"`
	// Policies are the Policy objects it used, by name.
	Policies map[string]runtime.RawExtension `json:"policies,omitempty"`
	// Workflow is the Workflow object it used.
	Workflow *runtime.RawExtension `json:"workflow,omitempty"`
	// Undecoded is why the stored revision could not be read, when it could not: the rest of the spec is then empty.
	Undecoded string `json:"undecoded,omitempty"`
	// Definitions are the definitions it used.
	Definitions []UsedDefinition `json:"definitions,omitempty"`
}

// UsedDefinition names a definition a revision was rendered from.
type UsedDefinition struct {
	// Kind is component, trait, policy, workflowstep or source.
	Kind string `json:"kind"`
	Name string `json:"name"`
}

// RevisionStatus is how the revision's workflow went.
type RevisionStatus struct {
	Succeeded bool                  `json:"succeeded"`
	Workflow  *runtime.RawExtension `json:"workflow,omitempty"`
}

// RevisionList is a list of Revisions.
type RevisionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Revision `json:"items"`
}

// ConfigTemplate is a template a Config in the namespace may use, named <home>.<name>, without its CUE.
type ConfigTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              ConfigTemplateSpec `json:"spec"`
}

// ConfigTemplateSpec says what the template is and what a Config fills in.
type ConfigTemplateSpec struct {
	// Home is the namespace it is in: the project's, a Tenant's above it, or vela-system.
	Home        string `json:"home"`
	Name        string `json:"name"`
	Alias       string `json:"alias,omitempty"`
	Description string `json:"description,omitempty"`
	// Scope is system, usable from every namespace, or namespace.
	Scope string `json:"scope"`
	// Sensitive is whether a Config made from it can not be read back.
	Sensitive bool `json:"sensitive,omitempty"`
	// Legacy is whether it is still a config-template-* ConfigMap.
	Legacy bool   `json:"legacy,omitempty"`
	Phase  string `json:"phase,omitempty"`
	// Schema is the schema of its properties as OpenAPI v3 JSON, on get only.
	Schema *runtime.RawExtension `json:"schema,omitempty"`
}

// ConfigTemplateList is a list of ConfigTemplates.
type ConfigTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ConfigTemplate `json:"items"`
}

// OperationTemplate is a template whoever asks may invoke in the namespace, named <home>.<name>, without its steps.
type OperationTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              OperationTemplateSpec `json:"spec"`
}

// OperationTemplateSpec says what the template is for and what an Operation gives it.
type OperationTemplateSpec struct {
	// Home is the namespace it is in: the one asked about, or vela-system.
	Home string `json:"home"`
	// Name is what an Operation in the namespace calls it: <crate>/<line>/<name> for a crate's.
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// Attach is the template's own spec.attach.
	Attach *runtime.RawExtension `json:"attach,omitempty"`
	// Impact is the highest impact among its steps: safe, disruptive or irreversible.
	Impact     string               `json:"impact,omitempty"`
	Parameters []OperationParameter `json:"parameters,omitempty"`
	// Approval is the template's own spec.approval: how many people must approve a run, when, and before which step.
	Approval *runtime.RawExtension `json:"approval,omitempty"`
	// StartSuspended is whether a run waits to be resumed before its first step.
	StartSuspended bool `json:"startSuspended,omitempty"`
	// StartDelay is how long a run waits before its first step, such as 30s.
	StartDelay string `json:"startDelay,omitempty"`
	// SuspendTargetReconciliation is whether the Application leaves the target as the steps make it until a run is over.
	SuspendTargetReconciliation bool `json:"suspendTargetReconciliation,omitempty"`
	// RunAs is the template's own spec.runAs: whose permissions the steps run with and what they need, on get only.
	RunAs *runtime.RawExtension `json:"runAs,omitempty"`
	// Schema is the parameter schema as OpenAPI v3 JSON, on get only.
	Schema *runtime.RawExtension `json:"schema,omitempty"`
	// Parallel is whether steps run at the same time, but for what dependsOn holds back, on get only.
	Parallel bool `json:"parallel,omitempty"`
	// Steps are what a run does, on get only.
	Steps []OperationTemplateStep `json:"steps,omitempty"`
}

// OperationTemplateStep is one of a template's steps, without the properties it is given.
type OperationTemplateStep struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Alias       string `json:"alias,omitempty"`
	Description string `json:"description,omitempty"`
	// Impact is safe, disruptive or irreversible.
	Impact string `json:"impact,omitempty"`
	// If is the condition it runs on.
	If string `json:"if,omitempty"`
	// Loop is whether it runs once for each item of a list.
	Loop bool `json:"loop,omitempty"`
	// ParallelPasses is whether a loop runs for its items at the same time.
	ParallelPasses bool `json:"parallelPasses,omitempty"`
	// DependsOn are the steps it waits for: those it names and, where they run at the same time, those whose outputs it reads.
	DependsOn []string `json:"dependsOn,omitempty"`
	// Parallel is whether a group's steps run at the same time, but for what dependsOn holds back.
	Parallel bool `json:"parallel,omitempty"`
	// Steps are those of a group.
	Steps []OperationTemplateStep `json:"steps,omitempty"`
}

// OperationParameter is one of a template's parameters.
type OperationParameter struct {
	Name string `json:"name"`
	// Type is CUE's name for its kind, such as string, int or struct.
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
	// Required is whether an Operation without it is refused.
	Required bool `json:"required,omitempty"`
}

// OperationTemplateList is a list of OperationTemplates.
type OperationTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []OperationTemplate `json:"items"`
}

// Config asks the hub for a Config made from a sensitive template: it keeps the properties in a Secret and writes the
// Config that refers to it. The answer leaves the properties out.
type Config struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              ConfigSpec `json:"spec"`
}

// ConfigSpec is what the Config is made from.
type ConfigSpec struct {
	// Template is a ConfigTemplate view's name, <home>.<name>.
	Template    string                `json:"template"`
	Properties  *runtime.RawExtension `json:"properties,omitempty"`
	Alias       string                `json:"alias,omitempty"`
	Description string                `json:"description,omitempty"`
}

// ApplicationResourceTracker is what one version of an Application applied and where, without the objects.
type ApplicationResourceTracker struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              ApplicationResourceTrackerSpec `json:"spec"`
}

// ApplicationResourceTrackerSpec has the shape of a ResourceTracker's spec.
type ApplicationResourceTrackerSpec struct {
	// Type is root, versioned or component-revision.
	Type                  string            `json:"type,omitempty"`
	ApplicationGeneration int64             `json:"applicationGeneration"`
	ManagedResources      []TrackedResource `json:"managedResources,omitempty"`
	// Compositions are the parts of its compositions, without what they were given, passed on or keep.
	Compositions []TrackedPart `json:"compositions,omitempty"`
}

// TrackedPart is one part of a composition, in a ResourceTracker's shape. A value it was given, passed on or keeps can
// be a credential, so none is here.
type TrackedPart struct {
	// Path is the component's name, then each inner part's, joined by "/".
	Path      string `json:"path"`
	Cluster   string `json:"cluster,omitempty"`
	Namespace string `json:"namespace,omitempty"`
	// Type is the ComponentDefinition it is made from.
	Type    string `json:"type"`
	Settled bool   `json:"settled,omitempty"`
	Healthy bool   `json:"healthy,omitempty"`
	Failed  bool   `json:"failed,omitempty"`
	Message string `json:"message,omitempty"`
	// Records are the objects outside the cluster it made or adopted.
	Records  []TrackedRecord     `json:"records,omitempty"`
	Observed *TrackedObservation `json:"observed,omitempty"`
	Children []TrackedChild      `json:"children,omitempty"`
	// Objects are what it applied to a cluster.
	Objects []TrackedObject `json:"objects,omitempty"`
	// DriftHold is there while its drift is reported and no longer corrected.
	DriftHold *TrackedDriftHold `json:"driftHold,omitempty"`
	// Orphan is whether what it made stays when it goes.
	Orphan bool `json:"orphan,omitempty"`
}

// TrackedRecord is one object outside the cluster.
type TrackedRecord struct {
	Kind string `json:"kind"`
	// ID is what names it there, and At where it is read from.
	ID *runtime.RawExtension `json:"id,omitempty"`
	At string                `json:"at,omitempty"`
}

// TrackedObservation is what was last read of a part's object.
type TrackedObservation struct {
	ObservedAt string `json:"observedAt,omitempty"`
	Exists     bool   `json:"exists,omitempty"`
	// Drift names the fields found changed.
	Drift []string `json:"drift,omitempty"`
}

// TrackedChild is an inner part a composition asked for.
type TrackedChild struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// TrackedObject is an object a part applied.
type TrackedObject struct {
	Cluster    string `json:"cluster,omitempty"`
	APIVersion string `json:"apiVersion,omitempty"`
	Kind       string `json:"kind,omitempty"`
	Namespace  string `json:"namespace,omitempty"`
	Name       string `json:"name,omitempty"`
}

// TrackedDriftHold is why a part's drift is no longer corrected.
type TrackedDriftHold struct {
	Fields []string    `json:"fields,omitempty"`
	Since  metav1.Time `json:"since,omitempty"`
}

// TrackedResource is one object the Application applied.
type TrackedResource struct {
	Cluster    string `json:"cluster,omitempty"`
	APIVersion string `json:"apiVersion,omitempty"`
	Kind       string `json:"kind,omitempty"`
	Namespace  string `json:"namespace,omitempty"`
	Name       string `json:"name,omitempty"`
	// Creator is what applied it, such as a workflow step.
	Creator   string `json:"creator,omitempty"`
	Component string `json:"component,omitempty"`
	Trait     string `json:"trait,omitempty"`
	Deleted   bool   `json:"deleted,omitempty"`
	SkipGC    bool   `json:"skipGC,omitempty"`
}

// ApplicationResourceTrackerList is a list of ApplicationResourceTrackers.
type ApplicationResourceTrackerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ApplicationResourceTracker `json:"items"`
}

// Render is an Application rendered as the project: what the controller would apply, nothing written. Its
// metadata names the Application and carries its labels and annotations.
type Render struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	// Spec is the Application's spec.
	Spec   runtime.RawExtension `json:"spec"`
	Status RenderStatus         `json:"status,omitempty"`
}

// RenderStatus is what the render produced.
type RenderStatus struct {
	Objects []RenderedObject `json:"objects,omitempty"`
	// Compositions are what each composition would do at each cluster, one with no changes included.
	Compositions []CompositionPlan `json:"compositions,omitempty"`
	// Warnings are what --access-mode=enforce would refuse, under audit, and any topology whose clusters are not found.
	Warnings []string `json:"warnings,omitempty"`
}

// CompositionPlan is what a composition would do at a cluster, or, with no component, what removing those the
// Application no longer has would. Only its reads were sent.
type CompositionPlan struct {
	Component string          `json:"component,omitempty"`
	Cluster   string          `json:"cluster,omitempty"`
	Changes   []PlannedChange `json:"changes,omitempty"`
	// Waiting names the parts the plan could not see past, and why.
	Waiting []string `json:"waiting,omitempty"`
	// Errors names the parts that failed, and why, which applying would not answer.
	Errors []string `json:"errors,omitempty"`
	// Migrations are the parts that change type, each migrated by an Operation first.
	Migrations []PlannedMigration `json:"migrations,omitempty"`
	// Removals are the parts that go once an Operation has run.
	Removals []PlannedRemoval `json:"removals,omitempty"`
}

// PlannedRemoval is a part that an Operation runs for before it is deleted.
type PlannedRemoval struct {
	Path    string `json:"path"`
	Cluster string `json:"cluster,omitempty"`
	Type    string `json:"type"`
	// Template is the OperationTemplate that holds it.
	Template string `json:"template,omitempty"`
	// Refused is why no Operation can run, which keeps the part.
	Refused string `json:"refused,omitempty"`
}

// PlannedMigration is a part that an Operation migrates to another type.
type PlannedMigration struct {
	Path    string `json:"path"`
	Cluster string `json:"cluster,omitempty"`
	From    string `json:"from"`
	To      string `json:"to"`
	// Template is the OperationTemplate that migrates it.
	Template string `json:"template,omitempty"`
}

// PlannedChange is what one part would do.
type PlannedChange struct {
	Path    string `json:"path"`
	Cluster string `json:"cluster,omitempty"`
	Type    string `json:"type"`
	// Action is create, update, delete or forget.
	Action string `json:"action"`
	// Fields name the parameters an update changes.
	Fields []string      `json:"fields,omitempty"`
	Calls  []PlannedCall `json:"calls,omitempty"`
}

// PlannedCall is a call a part would make, without what it would send.
type PlannedCall struct {
	Method string `json:"method"`
	URL    string `json:"url"`
}

// RenderedObject is one object a component, trait or policy rendered.
type RenderedObject struct {
	Component string `json:"component,omitempty"`
	// Topology is the topology policy it was rendered for, with the overrides of the deploy step that names it.
	Topology string `json:"topology,omitempty"`
	// Destinations are where a deploy step puts it, each <cluster>/<namespace>. Left out where no deploy step does.
	Destinations []string `json:"destinations,omitempty"`
	// From is output, outputs or a trait, or policy.
	From   string               `json:"from"`
	Object runtime.RawExtension `json:"object"`
}

// RoleOptions asks which roles the caller may assume that would let them do something in a namespace. Nothing is
// written, and it names no role that they could not find out about by assuming it.
type RoleOptions struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              RoleOptionsSpec   `json:"spec"`
	Status            RoleOptionsStatus `json:"status,omitempty"`
}

// RoleOptionsSpec is what somebody needs to do, all of it.
type RoleOptionsSpec struct {
	Needs []RoleNeed `json:"needs"`
}

// RoleNeed is one thing to do, in the namespace asked about unless the object is cluster-scoped.
type RoleNeed struct {
	Verb          string `json:"verb"`
	Group         string `json:"group,omitempty"`
	Resource      string `json:"resource"`
	Subresource   string `json:"subresource,omitempty"`
	Name          string `json:"name,omitempty"`
	ClusterScoped bool   `json:"clusterScoped,omitempty"`
}

// RoleOptionsStatus is the roles that allow everything asked, the nearest first.
type RoleOptionsStatus struct {
	Roles []RoleOption `json:"roles,omitempty"`
}

// RoleOption is a role the caller may assume, and what a session in it takes.
type RoleOption struct {
	Namespace       string          `json:"namespace"`
	Name            string          `json:"name"`
	MaxDuration     metav1.Duration `json:"maxDuration,omitempty"`
	RequireReason   bool            `json:"requireReason,omitempty"`
	RequireApproval bool            `json:"requireApproval,omitempty"`
}

// DeepCopyObject implements runtime.Object.
func (in *RoleOptions) DeepCopyObject() runtime.Object { return deepCopy(in) }

// Membership is the Tenants and projects the caller belongs to. Nothing is asked and nothing is written: creating one
// answers for whoever does.
type Membership struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Status            MembershipStatus `json:"status,omitempty"`
}

// MembershipStatus is what they belong to: each Tenant before those below it.
type MembershipStatus struct {
	Tenants  []TenantMembership  `json:"tenants,omitempty"`
	Projects []ProjectMembership `json:"projects,omitempty"`
}

// TenantMembership is a Tenant they are in. One above it, that they are not in, has a name, alias and parent only.
type TenantMembership struct {
	Name    string `json:"name"`
	Alias   string `json:"alias,omitempty"`
	Parent  string `json:"parent,omitempty"`
	Status  string `json:"status,omitempty"`
	Message string `json:"message,omitempty"`
	// Projects are those of its own that they are in.
	Projects []string `json:"projects,omitempty"`
	// Roles they hold there, and Assumes those they may assume for a session: tenant-admin, or a role in every project below.
	Roles   []string `json:"roles,omitempty"`
	Assumes []string `json:"assumes,omitempty"`
	// Connections are told to its own people, not to those only in a project of it.
	Connections []TenantConnection `json:"connections,omitempty"`
	// Operators are told to them too.
	Operators []TenantOperator `json:"operators,omitempty"`
}

// TenantOperator is what a project role runs and approves in a Tenant, by impact.
type TenantOperator struct {
	Role     string   `json:"role"`
	Runs     []string `json:"runs,omitempty"`
	Approves []string `json:"approves,omitempty"`
}

// TenantConnection is one between a Tenant and another, and what it opens for sharing.
type TenantConnection struct {
	// To is a Tenant that this one may share with, or From one that may share with it.
	To         string                 `json:"to,omitempty"`
	From       string                 `json:"from,omitempty"`
	Configs    bool                   `json:"configs,omitempty"`
	ConfigMaps bool                   `json:"configMaps,omitempty"`
	Secrets    bool                   `json:"secrets,omitempty"`
	Rules      []TenantConnectionRule `json:"rules,omitempty"`
}

// TenantConnectionRule opens further kinds, as Kind.version[.group], with the verbs listed.
type TenantConnectionRule struct {
	Kinds []string `json:"kinds"`
	Verbs []string `json:"verbs"`
}

// ProjectMembership is a project they are in.
type ProjectMembership struct {
	Tenant      string `json:"tenant"`
	Name        string `json:"name"`
	Alias       string `json:"alias,omitempty"`
	Description string `json:"description,omitempty"`
	Namespace   string `json:"namespace"`
	Status      string `json:"status,omitempty"`
	Message     string `json:"message,omitempty"`
	// Environments are its environments' namespaces, by name.
	Environments map[string]string `json:"environments,omitempty"`
	// Destinations are where it may deploy, as <cluster>/<env>.
	Destinations []string `json:"destinations,omitempty"`
	Roles        []string `json:"roles,omitempty"`
	Assumes      []string `json:"assumes,omitempty"`
}

// DeepCopyObject implements runtime.Object.
func (in *Membership) DeepCopyObject() runtime.Object { return deepCopy(in) }

// GrantOptions asks what may be granted in the namespace of a Tenant or a project, and what to write to change it. Nothing
// is written.
type GrantOptions struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              GrantOptionsSpec   `json:"spec,omitempty"`
	Status            GrantOptionsStatus `json:"status,omitempty"`
}

// GrantOptionsSpec is what to change, by name or by role; empty only asks.
type GrantOptionsSpec struct {
	// Limit asks about the most the Tenant may be given, rather than what its projects are.
	Limit  bool     `json:"limit,omitempty"`
	Add    []string `json:"add,omitempty"`
	Remove []string `json:"remove,omitempty"`
}

// GrantOptionsStatus is what there is to choose from.
type GrantOptionsStatus struct {
	Options []GrantOption `json:"options,omitempty"`
	// Limited is, for a limit, whether there is one now.
	Limited bool `json:"limited,omitempty"`
	// Now is what is written, and Next what to write for the change asked.
	Now  GrantLists `json:"now"`
	Next GrantLists `json:"next"`
}

// GrantOption is something that may be granted: one thing, or a group of them that later ones join.
type GrantOption struct {
	Name string `json:"name"`
	// Role grants it; one of the Platform's rules, cluster-rule/<name> or namespace-rule/<name>, has none.
	Role string `json:"role,omitempty"`
	// Title says what a rule is for.
	Title string `json:"title,omitempty"`
	// Granted is set where it is granted here, by itself.
	Granted bool `json:"granted,omitempty"`
	// From are those above who give it already: the hub, or a Tenant's alias.
	From []string `json:"from,omitempty"`
	// Deprecated is "true", or what to use instead.
	Deprecated string `json:"deprecated,omitempty"`
}

// GrantLists are a Tenant's or a project's fields of these names, or a Tenant's ceiling for a limit.
type GrantLists struct {
	Grants     []string `json:"grants,omitempty"`
	Operations []string `json:"operations,omitempty"`
	Ceiling    []string `json:"ceiling,omitempty"`

	ClusterScopedRules     []string `json:"clusterScopedRules,omitempty"`
	PlatformNamespaceRules []string `json:"platformNamespaceRules,omitempty"`
}

// DeepCopyObject implements runtime.Object.
func (in *GrantOptions) DeepCopyObject() runtime.Object { return deepCopy(in) }

// Template is an Application template the namespace's project may install, named <home>.<name>. One of its versions is
// also got as <home>.<name>-v<version>.
type Template struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              TemplateSpec `json:"spec"`
}

// TemplateSpec says what the template is and what to fill in, and never its code.
type TemplateSpec struct {
	// Home is the namespace it is published in.
	Home string `json:"home"`
	Name string `json:"name"`
	// Version is the one described here: the newest release, unless another was asked for.
	Version string `json:"version"`
	// Versions are all there are to install, newest first.
	Versions    []string `json:"versions"`
	Title       string   `json:"title,omitempty"`
	Description string   `json:"description,omitempty"`
	Category    string   `json:"category,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	// Icon is a URL.
	Icon string `json:"icon,omitempty"`
	// Granted names what lets the project install it.
	Granted string `json:"granted,omitempty"`
	// Schema is the parameter schema as OpenAPI v3 JSON, on get only.
	Schema *runtime.RawExtension `json:"schema,omitempty"`
	// UISchema is how a form asks for the parameters, from the template's +ui hints and conditions, on get only.
	UISchema *runtime.RawExtension `json:"uiSchema,omitempty"`
	// Readme is markdown, on get only.
	Readme string `json:"readme,omitempty"`
}

// TemplateList is a list of Templates.
type TemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Template `json:"items"`
}

func deepCopy[T any](in *T) *T {
	if in == nil {
		return nil
	}
	b, err := json.Marshal(in)
	if err != nil {
		panic(err)
	}
	out := new(T)
	if err := json.Unmarshal(b, out); err != nil {
		panic(err)
	}
	return out
}

// DeepCopyObject implements runtime.Object.
func (in *Definition) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *DefinitionList) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *Package) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *PackageList) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *Destination) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *DestinationList) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *Revision) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *RevisionList) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *Render) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *ConfigTemplate) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *ConfigTemplateList) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *ApplicationResourceTracker) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *ApplicationResourceTrackerList) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *Config) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *OperationTemplate) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *OperationTemplateList) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *Template) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *TemplateList) DeepCopyObject() runtime.Object { return deepCopy(in) }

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

// DeepCopyObject implements runtime.Object.
func (in *OperationReview) DeepCopyObject() runtime.Object { return deepCopy(in) }
