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
	authenticationv1 "k8s.io/api/authentication/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Approval holds a session until enough of its approvers approve it, never the requester; one denial denies it.
type Approval struct {
	// Approvers may approve or deny a session of this role: the controller grants them approve on it.
	// +kubebuilder:validation:MinItems=1
	Approvers []rbacv1.Subject `json:"approvers"`
	// Count is how many different approvers must approve.
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=1
	Count int `json:"count,omitempty"`
	// ExpiresAfter is how long a session waits for approval before it lapses.
	// +kubebuilder:default="1h"
	ExpiresAfter metav1.Duration `json:"expiresAfter,omitempty"`
}

// LimitScope is whose sessions a limit counts.
// +kubebuilder:validation:Enum=PersonAndRole;Person;Role
type LimitScope string

// The limit scopes.
const (
	// LimitPersonAndRole counts one person's sessions of this role.
	LimitPersonAndRole LimitScope = "PersonAndRole"
	// LimitPerson counts one person's sessions of any role in the namespace.
	LimitPerson LimitScope = "Person"
	// LimitRole counts everyone's sessions of this role.
	LimitRole LimitScope = "Role"
)

// SessionLimit caps how many sessions open within a window; a denied session does not count.
type SessionLimit struct {
	// +kubebuilder:validation:Minimum=1
	Count int             `json:"count"`
	Per   metav1.Duration `json:"per"`
	// +kubebuilder:default=PersonAndRole
	Scope LimitScope `json:"scope,omitempty"`
}

// GrantScope is where a hub role's grants are held.
type GrantScope string

// The scopes of a hub role's grants.
const (
	GrantScopeHub       GrantScope = "Hub"
	GrantScopeNamespace GrantScope = "Namespace"
)

// AccessRoleSpec is a role people assume for a session.
// +kubebuilder:validation:XValidation:rule="has(self.role) != has(self.grants)",message="exactly one of role and grants"
type AccessRoleSpec struct {
	// Role is the project role it confers: in a project namespace, there; in a Tenant namespace, in every project
	// below it, tenant-admin, the Tenant's own admin rights, or tenant-author, writing the Tenant's definitions.
	// +optional
	// +kubebuilder:validation:Enum=admin;developer;operator;viewer;author;tenant-admin;tenant-author
	Role string `json:"role,omitempty"`
	// Grants are a hub role's grants, for an AccessRole in vela-system.
	// +optional
	Grants []string `json:"grants,omitempty"`
	// GrantScope is where a hub role's grants are held: Hub, across the hub and so when unset, or Namespace, in the
	// role's own namespace alone.
	// +optional
	// +kubebuilder:validation:Enum=Hub;Namespace
	GrantScope GrantScope `json:"grantScope,omitempty"`
	// MaxDuration is the longest session, at least the TokenRequest floor of 10 minutes.
	// +kubebuilder:default="1h"
	MaxDuration metav1.Duration `json:"maxDuration,omitempty"`
	// +optional
	RequireReason bool `json:"requireReason,omitempty"`
	// +optional
	RequireApproval *Approval `json:"requireApproval,omitempty"`
	// +optional
	Limits []SessionLimit `json:"limits,omitempty"`
	// ExemptionApprovers approve a session asking to pass the limits: people above the role, never its peers. The
	// controller grants them exempt on the role; with none, no session passes a limit.
	// +optional
	ExemptionApprovers []rbacv1.Subject `json:"exemptionApprovers,omitempty"`
	// +kubebuilder:validation:MinItems=1
	AssumableBy []rbacv1.Subject `json:"assumableBy"`
}

// AccessRole is a role in a project, or a hub role in vela-system, that people assume for a session (KEP-2.37).
// +kubebuilder:object:root=true
// +kubebuilder:resource:categories={oam}
// +kubebuilder:printcolumn:name="ROLE",type=string,JSONPath=".spec.role"
// +kubebuilder:printcolumn:name="MAX",type=string,JSONPath=".spec.maxDuration"
type AccessRole struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec AccessRoleSpec `json:"spec,omitempty"`
}

// AccessRoleList is a list of AccessRoles.
// +kubebuilder:object:root=true
type AccessRoleList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AccessRole `json:"items"`
}

// SessionPhase is the state of a session.
type SessionPhase string

// The session phases.
const (
	SessionPending SessionPhase = "Pending"
	SessionOpen    SessionPhase = "Open"
	SessionExpired SessionPhase = "Expired"
	SessionEnded   SessionPhase = "Ended"
	SessionDenied  SessionPhase = "Denied"
)

// AnnotationEnd on a session asks the minter to end it, naming who ends it: its requester, whoever may approve its
// role, or the project's tenant admins. A session is ended rather than deleted, so it still counts against the role's limits.
const AnnotationEnd = "access.oam.dev/end"

// AccessSessionSpec asks to hold a role for a while.
type AccessSessionSpec struct {
	// Role is an AccessRole in the session's namespace.
	Role string `json:"role"`
	// +kubebuilder:default="30m"
	Duration metav1.Duration `json:"duration,omitempty"`
	// +optional
	Reason string `json:"reason,omitempty"`
	// Exemption asks to pass the role's limits: the session waits for an exemption approver, whatever the role's
	// usual approvers, and needs a reason.
	// +optional
	Exemption bool `json:"exemption,omitempty"`
	// PublicKey is the requester's X25519 public key, base64: the token is sealed to it, so only the requester
	// can read it.
	// +kubebuilder:validation:MinLength=1
	PublicKey string `json:"publicKey"`
}

// AccessSessionStatus is what the minter did.
type AccessSessionStatus struct {
	// +optional
	Phase SessionPhase `json:"phase,omitempty"`
	// +optional
	Message string `json:"message,omitempty"`
	// +optional
	ExpiresAt *metav1.Time `json:"expiresAt,omitempty"`
	// TokenSecret is the Secret the token is bound to: deleting it, or the session, revokes the token.
	// +optional
	TokenSecret string `json:"tokenSecret,omitempty"`
	// SealedToken is the token sealed to spec.publicKey (NaCl anonymous box), base64.
	// +optional
	SealedToken string `json:"sealedToken,omitempty"`
	// +optional
	CredentialID string `json:"credentialID,omitempty"`
}

// AccessSession is one person holding an AccessRole until it expires or is deleted (KEP-2.37).
// The requester is recorded by admission in the access.oam.dev/user annotation, which nobody else can write.
// +kubebuilder:object:root=true
// +kubebuilder:resource:categories={oam}
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="ROLE",type=string,JSONPath=".spec.role"
// +kubebuilder:printcolumn:name="PHASE",type=string,JSONPath=".status.phase"
// +kubebuilder:printcolumn:name="EXPIRES",type=string,JSONPath=".status.expiresAt"
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.spec) || self.spec == oldSelf.spec",message="a session's spec cannot change"
type AccessSession struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   AccessSessionSpec   `json:"spec,omitempty"`
	Status AccessSessionStatus `json:"status,omitempty"`
}

// AccessSessionList is a list of AccessSessions.
// +kubebuilder:object:root=true
type AccessSessionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AccessSession `json:"items"`
}

// SessionUser is the requester as admission recorded it.
type SessionUser = authenticationv1.UserInfo

// Decision is an approver's answer.
// +kubebuilder:validation:Enum=Approve;Deny
type Decision string

// The decisions.
const (
	DecisionApprove Decision = "Approve"
	DecisionDeny    Decision = "Deny"
)

// AccessApprovalSpec answers a session waiting for approval.
type AccessApprovalSpec struct {
	// Session is an AccessSession in the approval's namespace.
	// +kubebuilder:validation:MinLength=1
	Session  string   `json:"session"`
	Decision Decision `json:"decision"`
}

// AccessApproval is one approver's answer to a session (KEP-2.37). The approver is recorded by admission in the
// access.oam.dev/user annotation, as a session's requester is; the minter counts it only if they may approve the role.
// +kubebuilder:object:root=true
// +kubebuilder:resource:categories={oam}
// +kubebuilder:printcolumn:name="SESSION",type=string,JSONPath=".spec.session"
// +kubebuilder:printcolumn:name="DECISION",type=string,JSONPath=".spec.decision"
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.spec) || self.spec == oldSelf.spec",message="an approval cannot change"
type AccessApproval struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec AccessApprovalSpec `json:"spec,omitempty"`
}

// AccessApprovalList is a list of AccessApprovals.
// +kubebuilder:object:root=true
type AccessApprovalList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AccessApproval `json:"items"`
}
