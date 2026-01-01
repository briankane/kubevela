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
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// ProjectRole is a role a member holds in a project.
// +kubebuilder:validation:Enum=admin;developer;operator;viewer;author
type ProjectRole string

// The shipped project roles.
const (
	ProjectRoleAdmin     ProjectRole = "admin"
	ProjectRoleDeveloper ProjectRole = "developer"
	ProjectRoleOperator  ProjectRole = "operator"
	ProjectRoleViewer    ProjectRole = "viewer"
	ProjectRoleAuthor    ProjectRole = "author"
)

// Member gives a subject a project role to hold, roles to assume for a while, or both.
// +kubebuilder:validation:XValidation:rule="has(self.role) || (has(self.assume) && size(self.assume) > 0)",message="a member holds a role, may assume one, or both"
type Member struct {
	Subject rbacv1.Subject `json:"subject"`
	// Role is held all the time; under standingGrants: false it is assumed instead.
	// +optional
	Role ProjectRole `json:"role,omitempty"`
	// Assume are roles the subject may assume in a session, within the role's session limits.
	// +optional
	Assume []ProjectRole `json:"assume,omitempty"`
}

// DestinationSelector names envs on clusters: those it lists, and those its selector matches, now or when they join.
// +kubebuilder:validation:XValidation:rule="(has(self.clusters) && size(self.clusters) > 0) || has(self.clusterSelector)",message="name clusters or a clusterSelector"
type DestinationSelector struct {
	// Clusters are cluster names, local being the hub.
	// +optional
	// +kubebuilder:validation:items:MinLength=1
	Clusters []string `json:"clusters,omitempty"`
	// ClusterSelector selects clusters by label; {} is every cluster.
	// +optional
	ClusterSelector *metav1.LabelSelector `json:"clusterSelector,omitempty"`
	// Envs are namespaces there.
	// +kubebuilder:validation:MinItems=1
	Envs []string `json:"envs"`
}

// NamedSet is a named selection, granted by the role named after it.
type NamedSet struct {
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	Name string `json:"name"`
	// +kubebuilder:validation:Enum=clusters
	Kind     string               `json:"kind"`
	Selector metav1.LabelSelector `json:"selector"`
}

// SelectorGrant grants roles to every project below the tenant whose namespace matches, as a definition's
// restrictions did: by name or glob, or by label. Either matching is enough. The roles are held to the ceiling like
// any grant.
// +kubebuilder:validation:XValidation:rule="has(self.namespaces) || has(self.namespaceSelector)",message="name namespaces or a namespaceSelector"
type SelectorGrant struct {
	// Namespaces are names or globs ("tenant-*").
	// +optional
	Namespaces []string `json:"namespaces,omitempty"`
	// +optional
	NamespaceSelector *metav1.LabelSelector `json:"namespaceSelector,omitempty"`
	// +kubebuilder:validation:MinItems=1
	Grants []string `json:"grants"`
}

// SharingRule shares a project's objects, or a Tenant namespace's, with projects in other Tenants. It binds only
// inside a connection the Platform wrote from the owner's Tenant to the receiver's, and only what that opens.
type SharingRule struct {
	With SharingTargets `json:"with"`
	// Configs, ConfigMaps and Secrets are names, globs allowed, shared for reading; a bare * shares the kind.
	// +optional
	Configs []string `json:"configs,omitempty"`
	// +optional
	ConfigMaps []string `json:"configMaps,omitempty"`
	// +optional
	Secrets []string `json:"secrets,omitempty"`
	// +optional
	Objects []SharedObjects `json:"objects,omitempty"`
}

// SharingTargets are who a sharing rule reaches: Tenants (and every Tenant below each), or projects as
// <tenant>/<project>.
type SharingTargets struct {
	// +optional
	Tenants []string `json:"tenants,omitempty"`
	// +optional
	Projects []string `json:"projects,omitempty"`
}

// SharedObjects shares objects of a further kind, Kind.version[.group], by name with the verbs listed.
type SharedObjects struct {
	Kind string `json:"kind"`
	// +kubebuilder:validation:MinItems=1
	Names []string `json:"names"`
	// +kubebuilder:validation:MinItems=1
	Verbs []string `json:"verbs"`
}

// BlueprintRef names a published TenantBlueprint.
type BlueprintRef struct {
	Name string `json:"name"`
	// Namespace is the blueprint's, or the system namespace.
	// +optional
	Namespace string `json:"namespace,omitempty"`
	// Revision is the TenantBlueprintRevision, <name>-v<version>, or the newest published where empty.
	// +optional
	Revision string `json:"revision,omitempty"`
}

// SessionLimits bound a session assuming a project role.
type SessionLimits struct {
	// MaxDuration is the longest a session may last; one hour when unset.
	// +optional
	MaxDuration metav1.Duration `json:"maxDuration,omitempty"`
	// RequireReason refuses a session that gives no reason.
	// +optional
	RequireReason bool `json:"requireReason,omitempty"`
	// Limits cap how many sessions open within a window.
	// +optional
	Limits []SessionLimit `json:"limits,omitempty"`
	// Approval holds a session until its approvers approve it.
	// +optional
	Approval *SessionApproval `json:"approval,omitempty"`
}

// SessionLimit caps how many sessions of a role open within a window: per person and role, per person across
// roles, or for everyone together.
type SessionLimit struct {
	// +kubebuilder:validation:Minimum=1
	Count int             `json:"count"`
	Per   metav1.Duration `json:"per"`
	// +kubebuilder:default=PersonAndRole
	// +kubebuilder:validation:Enum=PersonAndRole;Person;Role
	Scope string `json:"scope,omitempty"`
}

// SessionApproval asks approvers to approve a session before it opens; the session's time starts at approval.
type SessionApproval struct {
	Approvers SessionApprovers `json:"approvers"`
	// Count is how many different approvers must approve.
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=1
	Count int `json:"count,omitempty"`
	// ExpiresAfter is how long a session waits for approval before it lapses.
	// +kubebuilder:default="1h"
	ExpiresAfter metav1.Duration `json:"expiresAfter,omitempty"`
}

// SessionApprovers are who may approve: the subjects named, the project's admins, and the role's own holders,
// any of them. A requester never approves their own session.
// +kubebuilder:validation:XValidation:rule="has(self.subjects) || (has(self.projectAdmins) && self.projectAdmins) || (has(self.roleHolders) && self.roleHolders)",message="name at least one approver"
type SessionApprovers struct {
	// +optional
	// +kubebuilder:validation:MinItems=1
	Subjects []rbacv1.Subject `json:"subjects,omitempty"`
	// +optional
	ProjectAdmins bool `json:"projectAdmins,omitempty"`
	// +optional
	RoleHolders bool `json:"roleHolders,omitempty"`
}

// ProjectRoleSettings is what a project role carries beyond its fixed core.
type ProjectRoleSettings struct {
	// Sessions limit a session assuming the role.
	// +optional
	Sessions *SessionLimits `json:"sessions,omitempty"`
	// OperationImpact is what the role runs of the operations its project is given. An empty list is nothing.
	// +optional
	OperationImpact []OperationImpact `json:"operationImpact,omitzero"`
	// ApproveImpact is what it approves of them, never one the same person started. Admins approve every impact and nobody
	// else any, unless this says otherwise.
	// +optional
	ApproveImpact []OperationImpact `json:"approveImpact,omitzero"`
	// +optional
	DestinationAccess []DestinationAccess `json:"destinationAccess,omitzero"`
}

// OperationImpact is an operation template's declared impact.
// +kubebuilder:validation:Enum=safe;disruptive;irreversible
type OperationImpact string

// DestinationAccess is direct access to a destination's env.
// +kubebuilder:validation:Enum=logs;port-forward;exec
type DestinationAccess string

// LocalDefinitionKind is a kind of definition a project may author in its own namespace.
// +kubebuilder:validation:Enum=component;trait;policy;workflowstep;source;operation
type LocalDefinitionKind string

// DeletionPolicy says what happens to a project namespace when its Project or Tenant goes.
// +kubebuilder:validation:Enum=Retain;Delete
type DeletionPolicy string

// The deletion policies.
const (
	DeletionPolicyRetain DeletionPolicy = "Retain"
	DeletionPolicyDelete DeletionPolicy = "Delete"
)

// TenantAdmin is one of a Tenant's admins: holding the role, or with Assume, taking tenant-admin for a session.
type TenantAdmin struct {
	Subject rbacv1.Subject `json:"subject"`
	// +optional
	Assume bool `json:"assume,omitempty"`
}

// TenantSpec is an organisational group: its place in the tree, its people and its ceiling.
type TenantSpec struct {
	// Parent is the tenant above this one; empty for a top-level tenant.
	// +optional
	Parent string `json:"parent,omitempty"`
	// Namespace is an existing namespace holding the Tenant's shared Configs, Secrets and definitions, in place of
	// vela-tenant-<tenant>, where its Projects and roles stay. It may be one of its own Projects'. A hub admin sets it.
	// +optional
	Namespace string `json:"namespace,omitempty"`
	// Admins change the Tenant's people and run its Projects and the Tenants below.
	// +optional
	Admins []TenantAdmin `json:"admins,omitempty"`
	// AdminSessions are the session rules for assume-only admins taking tenant-admin, set by the level above.
	// +optional
	AdminSessions *SessionLimits `json:"adminSessions,omitempty"`
	// Members of every project below, at any depth.
	// +optional
	Members []Member `json:"members,omitempty"`
	// ProjectNames are the patterns its Projects' names must match.
	// +optional
	ProjectNames []string `json:"projectNames,omitempty"`
	// Targets are reusable choices for topology that every project below can name.
	// +optional
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=128
	Targets []Target `json:"targets,omitempty"`
	// AllowedDestinations is the destination ceiling; envs may end in *.
	// +optional
	AllowedDestinations []DestinationSelector `json:"allowedDestinations,omitempty"`
	// Ceiling is the most anything below may be granted, as role names. Never bound.
	// +optional
	Ceiling []string `json:"ceiling,omitempty"`
	// Grants go to every project below, through the group vela:tenant:<name>.
	// +optional
	Grants []string `json:"grants,omitempty"`
	// Operations are the operation templates, by role, that every project below may run, its roles' impacts allowing.
	// +optional
	Operations []string `json:"operations,omitempty"`
	// ClusterScopedRules take up rules of the Platform's cluster-scoped-access Config, by name, for every project
	// below. A rule applies only where the Platform names this Tenant, or one above it.
	// +optional
	ClusterScopedRules []string `json:"clusterScopedRules,omitempty"`
	// PlatformNamespaceRules take up rules of the Platform's platform-namespace-access Config in the same way.
	// +optional
	PlatformNamespaceRules []string `json:"platformNamespaceRules,omitempty"`
	// SelectorGrants go to the projects below whose namespace matches, kept in step as labels change.
	// +optional
	SelectorGrants []SelectorGrant `json:"selectorGrants,omitempty"`
	// +optional
	Sets []NamedSet `json:"sets,omitempty"`
	// SharingRules share this Tenant namespace's objects with other Tenants' projects; its own admins write them.
	// +optional
	SharingRules []SharingRule `json:"sharingRules,omitempty"`
	// Attributes become context.tenant.attributes, merged with the ancestors'.
	// +optional
	// +kubebuilder:validation:MaxProperties=32
	Attributes map[string]string `json:"attributes,omitempty"`
	// +optional
	LocalDefinitions []LocalDefinitionKind `json:"localDefinitions,omitempty"`
	// BlueprintRef is the one blueprint this Tenant and everything below it follows, in place of the nearest Tenant's
	// above or the hub's default. Only a hub admin sets it.
	// +optional
	BlueprintRef *BlueprintRef `json:"blueprintRef,omitempty"`
	// Values are for the blueprint's planes, by their name in it, over the blueprint's own and those of the Tenants
	// above. Only a hub admin sets them.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	Values *runtime.RawExtension `json:"values,omitempty"`
	// +optional
	ProjectRoles map[ProjectRole]ProjectRoleSettings `json:"projectRoles,omitempty"`
	// StandingGrants false gives members assume on their role instead of the role.
	// +optional
	// +kubebuilder:default=true
	StandingGrants *bool `json:"standingGrants,omitempty"`
	// +optional
	// +kubebuilder:default=Retain
	DeletionPolicy DeletionPolicy `json:"deletionPolicy,omitempty"`
}

// ObjectProblem names something that no longer fits, and why.
type ObjectProblem struct {
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

// UnhealthyPlace is a place a plane is not set up in yet, or no longer healthy in.
type UnhealthyPlace struct {
	// Place is <cluster>/<namespace>.
	Place   string `json:"place"`
	Message string `json:"message,omitempty"`
}

// PlaneStatus is how a plane is doing in one of its scopes, over the places this Tenant sets up.
type PlaneStatus struct {
	Name     string         `json:"name"`
	Revision string         `json:"revision,omitempty"`
	Scope    PlaneScopeName `json:"scope"`
	// Hidden is set where the plane keeps all it makes in the scope from the Tenant's own people.
	// +optional
	Hidden bool `json:"hidden,omitempty"`
	// Warning says what the plane asked for and did not get, such as showing a Secret.
	// +optional
	Warning string `json:"warning,omitempty"`
	Places  int    `json:"places"`
	Healthy int    `json:"healthy"`
	// Unhealthy are the first ten that are not.
	// +optional
	Unhealthy []UnhealthyPlace `json:"unhealthy,omitempty"`
}

// BlueprintStatus is what a Tenant follows and how it is doing.
type BlueprintStatus struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Revision  string `json:"revision,omitempty"`
	// Since is when the Tenant came to be on the revision.
	// +optional
	Since *metav1.Time `json:"since,omitempty"`
	// From is the Tenant that names the blueprint, or default.
	From string `json:"from"`
	// +optional
	Planes []PlaneStatus `json:"planes,omitempty"`
}

// TenantStatus is what the Tenant controller observed.
type TenantStatus struct {
	// Namespace holds the Tenant's shared objects: spec.namespace once claimed, else vela-tenant-<tenant>.
	// +optional
	Namespace string `json:"namespace,omitempty"`
	// +optional
	Projects []string `json:"projects,omitempty"`
	// Tenants are those directly below it.
	// +optional
	Tenants []string `json:"tenants,omitempty"`
	// Retired are adopted namespaces still held after their Project went under Retain: nothing places into them
	// until a hub admin adopts or releases them.
	// +optional
	Retired []string `json:"retired,omitempty"`
	// +optional
	OutsideCeiling []ObjectProblem `json:"outsideCeiling,omitempty"`
	// +optional
	Blueprint *BlueprintStatus `json:"blueprint,omitempty"`
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
}

// Tenant is an organisational group of projects (KEP-2.36), and the access it may hand down (KEP-2.37).
// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Cluster,categories={oam}
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="PARENT",type=string,JSONPath=".spec.parent"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
// +kubebuilder:validation:XValidation:rule="!has(self.spec) || !has(self.spec.parent) || self.spec.parent != self.metadata.name",message="a tenant cannot be its own parent"
type Tenant struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   TenantSpec   `json:"spec,omitempty"`
	Status TenantStatus `json:"status,omitempty"`
}

// TenantList is a list of Tenants.
// +kubebuilder:object:root=true
type TenantList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Tenant `json:"items"`
}

// StandingGrantsEnabled reports whether members hold their roles standing, the default.
func (t *Tenant) StandingGrantsEnabled() bool {
	return t.Spec.StandingGrants == nil || *t.Spec.StandingGrants
}

// DeletionPolicyOrDefault returns the tenant's deletion policy, Retain when unset.
func (t *Tenant) DeletionPolicyOrDefault() DeletionPolicy {
	if t.Spec.DeletionPolicy == "" {
		return DeletionPolicyRetain
	}
	return t.Spec.DeletionPolicy
}
