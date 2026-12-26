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

// Package access answers KEP-2.37's question, may this subject do this to that, the way Kubernetes RBAC
// would. Two deciders give the same answer: Local reads RBAC objects from the controller's cache, and
// Review asks the API server with a SubjectAccessReview. Admission and render ask through a Decider, so
// what KubeVela checks and what the API server enforces cannot disagree.
package access

import (
	"context"
	"fmt"
	"strings"

	"k8s.io/klog/v2"
)

// The verbs KubeVela's own checks use, beside Kubernetes' verbs.
const (
	VerbUse     = "use"
	VerbRead    = "read"
	VerbInvoke  = "invoke"
	VerbOperate = "operate"
	// VerbOperateIrreversible is operate for a template with an Irreversible step (KEP-2.15).
	VerbOperateIrreversible = "operate-irreversible"
	VerbAssume              = "assume"
	// VerbApprove lets an approver answer someone else's session of a role.
	VerbApprove = "approve"
	// VerbSkip lets a change go on without the Operation it waits for (KEP-2.15).
	VerbSkip = "skip"
	// VerbExempt lets someone above a role approve a session past the role's limits.
	VerbExempt = "exempt"
)

// Subject is who is asking: a user name and its groups, as the API server would see them.
type Subject struct {
	User   string
	Groups []string
}

// ServiceAccountUser is the user name of a ServiceAccount.
func ServiceAccountUser(namespace, name string) string {
	return "system:serviceaccount:" + namespace + ":" + name
}

// ProjectSubject is a project acting as itself: its ServiceAccount, the tenant groups of its chain, and
// the groups every authenticated ServiceAccount has. tenants is the chain from the root down.
func ProjectSubject(project string, tenants []string) Subject {
	groups := make([]string, 0, len(tenants)+1)
	for _, t := range tenants {
		groups = append(groups, TenantGroup(t))
	}
	groups = append(groups, "system:authenticated")
	return Subject{User: ServiceAccountUser(project, ProjectServiceAccount), Groups: groups}
}

// DefaultGroup holds the hub's default grant. KubeVela asserts it when it asks, for all but a project whose Tenants
// limit it, since RBAC cannot take from one what everyone signed in is given.
const DefaultGroup = "vela:default-grant"

// WithDefault is s with the hub's default grant.
func (s Subject) WithDefault() Subject {
	s.Groups = append(append([]string{}, s.Groups...), DefaultGroup)
	return s
}

// ProjectServiceAccount is the ServiceAccount a project acts as.
const ProjectServiceAccount = "vela-project"

// TenantDefinitionAccount is the ServiceAccount, in a Tenant's namespace, its definitions act and are checked as.
const TenantDefinitionAccount = "vela-tenant"

// TenantSubject is the identity a Tenant's definitions act as: its vela-tenant account, carrying the groups of the
// Tenant and of each Tenant above it, so it holds what the Tenant was granted and no project's own grants.
func TenantSubject(tenant string, above []string) Subject {
	groups := []string{TenantGroup(tenant)}
	for _, t := range above {
		groups = append(groups, TenantGroup(t))
	}
	groups = append(groups, "system:authenticated")
	return Subject{User: ServiceAccountUser(TenantNamespace(tenant), TenantDefinitionAccount), Groups: groups}
}

// LimitedTenantSubject is a Tenant's definitions' identity where it or a Tenant above writes a ceiling: with no group,
// which would carry what the ceiling leaves out.
func LimitedTenantSubject(tenant string) Subject {
	return Subject{User: ServiceAccountUser(TenantNamespace(tenant), TenantDefinitionAccount), Groups: []string{"system:authenticated"}}
}

// ClusterScopedGroup holds what the Platform's rules let a project write that no namespace holds. KubeVela asserts it for
// one request at a time, once the request has passed the rules; no ServiceAccount token carries it.
func ClusterScopedGroup(project string) string { return "vela:cluster-scoped:" + project }

// TenantGroup is the group KubeVela asserts for every project under a tenant.
func TenantGroup(tenant string) string { return "vela:tenant:" + tenant }

// Request is one question: may Subject do Verb to Resource Name in Namespace.
type Request struct {
	Subject   Subject
	Verb      string
	Group     string
	Resource  string
	Name      string
	Namespace string
}

func (r Request) String() string {
	thing := r.Resource
	if r.Group != "" {
		thing += "." + r.Group
	}
	if r.Name != "" {
		thing += "/" + r.Name
	}
	where := "cluster-wide"
	if r.Namespace != "" {
		where = "in " + r.Namespace
	}
	return fmt.Sprintf("%s %s %s %s", r.Subject.User, r.Verb, thing, where)
}

// Decision is an answer and what decided it.
type Decision struct {
	Allowed bool
	// Binding and Role name what allowed it, when the decider can say.
	Binding string
	Role    string
	// Reason is the decider's explanation, for refusals and for vela access why.
	Reason string
	// Decider is "local" or "review".
	Decider string
}

func (d Decision) String() string {
	if !d.Allowed {
		if d.Reason != "" {
			return "no: " + d.Reason
		}
		return "no"
	}
	if d.Binding != "" {
		return fmt.Sprintf("yes: %s binds %s", d.Binding, d.Role)
	}
	if d.Reason != "" {
		return "yes: " + d.Reason
	}
	return "yes"
}

// A Decider answers Requests.
type Decider interface {
	Decide(ctx context.Context, req Request) (Decision, error)
}

// Logged wraps a Decider so every decision is logged at verbosity 4, and refusals at 2.
func Logged(d Decider) Decider { return logged{d} }

type logged struct{ Decider }

func (l logged) Decide(ctx context.Context, req Request) (Decision, error) {
	dec, err := l.Decider.Decide(ctx, req)
	switch {
	case err != nil:
		klog.ErrorS(err, "access decision failed", "request", req.String())
	case !dec.Allowed:
		klog.V(2).InfoS("access refused", "request", req.String(), "decider", dec.Decider, "reason", dec.Reason)
	default:
		klog.V(4).InfoS("access allowed", "request", req.String(), "decider", dec.Decider, "binding", dec.Binding, "role", dec.Role)
	}
	return dec, err
}

// QualifiedName is how checks and roles name a namespaced thing: <namespace>.<name>.
func QualifiedName(namespace, name string) string {
	if namespace == "" {
		return name
	}
	return namespace + "." + name
}

// SplitQualifiedName is QualifiedName's inverse; namespaces cannot contain a dot.
func SplitQualifiedName(q string) (namespace, name string) {
	if i := strings.IndexByte(q, '.'); i >= 0 {
		return q[:i], q[i+1:]
	}
	return "", q
}
