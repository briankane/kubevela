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

// Package onclusters works out what the Platform's people hold on joined clusters (KEP-2.37, Platform people on joined
// clusters).
package onclusters

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
)

const (
	// ConfigName is the Config in the system namespace that says who holds what on joined clusters, and its template.
	ConfigName = "cluster-access"
	// Label marks the ClusterRoles and ClusterRoleBindings written for it: "true" on a cluster, and "hub" for the way there
	// through the hub, which may be joined to itself.
	Label = "access.oam.dev/cluster-access"
	// OnCluster and OnHub are Label's values.
	OnCluster, OnHub = "true", "hub"
	// AnnotationDetaching on a cluster's credential Secret says the cluster is being detached, so nothing more is written there.
	AnnotationDetaching = "access.oam.dev/detaching"
	// FullRole is the hub role an install's Platform admins assume for full access to every cluster.
	FullRole = "clusters-full"

	// clustersOperator is tenancy.RoleClustersOperator: an Operation asks on the hub who may operate on a cluster.
	clustersOperator = "vela-clusters-operator"

	prefix = "vela-cluster-access:"
	reach  = "vela-cluster-reach:"
)

// everyCluster are the ClusterRoles Kubernetes itself puts on every cluster.
var everyCluster = []string{"cluster-admin", "admin", "edit", "view"}

// Subject is a person or a group.
type Subject struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}

// Rule gives people a ClusterRole on joined clusters.
type Rule struct {
	Name string `json:"name"`
	// Subjects hold it always, and AccessRoles, hub roles, for as long as somebody is in one.
	Subjects    []Subject `json:"subjects,omitempty"`
	AccessRoles []string  `json:"accessRoles,omitempty"`
	// Role is a ClusterRole on the hub.
	Role string `json:"role"`
	// Clusters or ClusterLabels narrow it. With neither, it is every joined cluster; an empty one is none, so that
	// taking the last name out does not widen it.
	Clusters      []string          `json:"clusters,omitempty"`
	ClusterLabels map[string]string `json:"clusterLabels,omitempty"`
}

// Config is the cluster-access Config's properties.
type Config struct {
	Rules []Rule `json:"rules,omitempty"`
}

// Parse reads the Config's properties, refusing what would give nobody anything or more than it says.
func Parse(raw []byte) (Config, error) {
	var c Config
	if len(raw) == 0 {
		return c, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return Config{}, err
	}
	seen := map[string]bool{}
	for _, r := range c.Rules {
		if r.Name == "" {
			return Config{}, errors.New("a rule needs a name")
		}
		if seen[r.Name] {
			return Config{}, fmt.Errorf("two rules are named %s", r.Name)
		}
		seen[r.Name] = true
		if err := r.check(); err != nil {
			return Config{}, fmt.Errorf("rule %s: %w", r.Name, err)
		}
	}
	return c, nil
}

func (r Rule) check() error {
	switch {
	case r.Role == "":
		return errors.New("it needs a role")
	case len(r.Subjects)+len(r.AccessRoles) == 0:
		return errors.New("it names nobody: give it subjects or accessRoles")
	case r.Clusters != nil && r.ClusterLabels != nil:
		return errors.New("it takes clusters or clusterLabels, not both")
	}
	for _, s := range r.Subjects {
		if (s.Kind != rbacv1.UserKind && s.Kind != rbacv1.GroupKind) || s.Name == "" {
			return fmt.Errorf("a subject is a User or Group with a name, not %s %q", s.Kind, s.Name)
		}
	}
	return nil
}

// Cluster is a joined cluster, with its credential Secret's labels.
type Cluster struct {
	Name   string
	Labels map[string]string
}

// Hub is what the rules are worked out from.
type Hub struct {
	Clusters []Cluster
	// Roles are the hub's ClusterRoles, by name.
	Roles map[string]rbacv1.ClusterRole
	// AccessRoles are the hub roles there are.
	AccessRoles map[string]bool
}

// Objects are what one cluster should have.
type Objects struct {
	Roles    []rbacv1.ClusterRole
	Bindings []rbacv1.ClusterRoleBinding
}

// Plan is what the rules come to: the way through the hub, and what is held on each cluster.
type Plan struct {
	Hub      Objects
	Clusters map[string]Objects
	// Problems are the rules, by name, that do not give all they name.
	Problems map[string]string
}

// Plan works the rules out.
func (c Config) Plan(hub Hub) Plan {
	p := Plan{Clusters: map[string]Objects{}, Problems: map[string]string{}}
	for _, r := range c.Rules {
		var problems []string
		subjects := make([]rbacv1.Subject, 0, len(r.Subjects)+len(r.AccessRoles))
		for _, s := range r.Subjects {
			subjects = append(subjects, rbacv1.Subject{Kind: s.Kind, APIGroup: rbacv1.GroupName, Name: s.Name})
		}
		for _, name := range r.AccessRoles {
			if !hub.AccessRoles[name] {
				problems = append(problems, "there is no AccessRole "+name+" in "+oam.SystemDefinitionNamespace)
				continue
			}
			subjects = append(subjects, rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Namespace: oam.SystemDefinitionNamespace, Name: sessions.RoleAccount(name)})
		}
		role, found := hub.Roles[r.Role]
		if !found {
			problems = append(problems, "there is no ClusterRole "+r.Role+" on the hub")
		}
		covered, missing := r.covers(hub.Clusters)
		if i := slices.Index(missing, multicluster.ClusterLocalName); i >= 0 {
			missing = slices.Delete(missing, i, i+1)
			problems = append(problems, "local is the hub, which this does not cover: bind them there, or give them a hub role")
		}
		if len(missing) > 0 {
			problems = append(problems, "not joined: "+strings.Join(missing, ", "))
		}
		if (r.Clusters != nil && len(r.Clusters) == 0) || (r.ClusterLabels != nil && len(r.ClusterLabels) == 0) {
			problems = append(problems, "it names no clusters: leave clusters and clusterLabels out for every joined one")
		}
		if len(problems) > 0 {
			p.Problems[r.Name] = strings.Join(problems, "; ")
		}
		// A proxy rule with no names would be one for every cluster.
		if !found || len(subjects) == 0 || len(covered) == 0 {
			continue
		}
		way := reach + r.Name
		p.Hub.Roles = append(p.Hub.Roles, rbacv1.ClusterRole{ObjectMeta: object(way, OnHub), Rules: []rbacv1.PolicyRule{{
			// The gateway authorises the proxied request's own verb.
			Verbs: []string{rbacv1.VerbAll}, APIGroups: []string{"cluster.core.oam.dev"}, Resources: []string{"clustergateways/proxy"}, ResourceNames: covered}}})
		p.Hub.Bindings = append(p.Hub.Bindings, binding(way, way, OnHub, subjects))
		there := r.Role
		if !slices.Contains(everyCluster, r.Role) {
			there = prefix + r.Role
		}
		for _, cluster := range covered {
			o := p.Clusters[cluster]
			if there != r.Role && !slices.ContainsFunc(o.Roles, func(have rbacv1.ClusterRole) bool { return have.Name == there }) {
				o.Roles = append(o.Roles, rbacv1.ClusterRole{ObjectMeta: object(there, OnCluster), Rules: role.Rules})
			}
			// A binding's role cannot be changed, so its name has the role in it.
			o.Bindings = append(o.Bindings, binding(prefix+r.Name+":"+r.Role, there, OnCluster, subjects))
			p.Clusters[cluster] = o
		}
	}
	return p
}

// covers are the joined clusters r is for, and those it names that are not joined.
func (r Rule) covers(joined []Cluster) (covered, missing []string) {
	if r.ClusterLabels != nil && len(r.ClusterLabels) == 0 {
		return nil, nil
	}
	for _, c := range joined {
		if (r.Clusters == nil || slices.Contains(r.Clusters, c.Name)) && labels.SelectorFromSet(r.ClusterLabels).Matches(labels.Set(c.Labels)) {
			covered = append(covered, c.Name)
		}
	}
	for _, name := range r.Clusters {
		if !slices.Contains(covered, name) {
			missing = append(missing, name)
		}
	}
	return covered, missing
}

func object(name, where string) metav1.ObjectMeta {
	return metav1.ObjectMeta{Name: name, Labels: map[string]string{Label: where}}
}

func binding(name, role, where string, subjects []rbacv1.Subject) rbacv1.ClusterRoleBinding {
	return rbacv1.ClusterRoleBinding{ObjectMeta: object(name, where), Subjects: subjects,
		RoleRef: rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: role}}
}

// Defaults are what an install's Platform admins start with on every cluster: reading always, and full access through a
// session of the hub role, which waits for another of them. With no admins named there are none.
func Defaults(admins []rbacv1.Subject) (*accessv1alpha1.AccessRole, *configv1alpha1.Config) {
	if len(admins) == 0 {
		return nil, nil
	}
	role := &accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Namespace: oam.SystemDefinitionNamespace, Name: FullRole},
		Spec: accessv1alpha1.AccessRoleSpec{Grants: []string{clustersOperator, roles.RoleOperationsAll}, MaxDuration: metav1.Duration{Duration: time.Hour}, RequireReason: true,
			RequireApproval: &accessv1alpha1.Approval{Approvers: admins, Count: 1}, AssumableBy: admins}}
	read := Rule{Name: "platform-read", Role: "view"}
	for _, a := range admins {
		read.Subjects = append(read.Subjects, Subject{Kind: a.Kind, Name: a.Name})
	}
	// Strings alone, which always marshal.
	raw, _ := json.Marshal(Config{Rules: []Rule{read, {Name: "platform-full", AccessRoles: []string{FullRole}, Role: "cluster-admin"}}})
	return role, &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: oam.SystemDefinitionNamespace, Name: ConfigName},
		Spec: configv1alpha1.ConfigSpec{TemplateRef: &configv1alpha1.ConfigTemplateReference{Name: ConfigName}, Properties: &runtime.RawExtension{Raw: raw}}}
}
