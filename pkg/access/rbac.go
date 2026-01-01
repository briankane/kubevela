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

package access

import (
	"context"
	"fmt"
	"strings"

	rbacv1 "k8s.io/api/rbac/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Local decides from the RBAC objects a reader holds, normally the controller's cache. It matches
// rules as the RBAC authorizer does: ClusterRoleBindings anywhere, RoleBindings only in the request's
// namespace, a rule's resourceNames ignored when empty, and an aggregated ClusterRole read with the
// rules the aggregation controller wrote into it. A removed grant is honoured until the cache sees it.
type Local struct {
	Reader client.Reader
}

// Decide implements Decider.
func (l Local) Decide(ctx context.Context, req Request) (Decision, error) {
	d := refused
	err := l.each(ctx, req.Subject, req.Namespace, func(g grant) bool {
		ok := g.allows(req)
		if ok {
			d = g.decision()
		}
		return !ok
	})
	if err != nil {
		return Decision{}, err
	}
	return d, nil
}

// Holding reads what s holds, across the cluster and in namespace, once, for many questions about the two together.
func (l Local) Holding(ctx context.Context, s Subject, namespace string) (Decider, error) {
	var grants []grant
	err := l.each(ctx, s, namespace, func(g grant) bool {
		grants = append(grants, g)
		return true
	})
	return newHeld(grants), err
}

var refused = Decision{Allowed: false, Reason: "no binding grants it", Decider: "local"}

// grant is a role bound to a subject.
type grant struct {
	binding, role string
	rules         []rbacv1.PolicyRule
}

func (g grant) allows(req Request) bool {
	for i := range g.rules {
		if RuleAllows(g.rules[i], req) {
			return true
		}
	}
	return false
}

func (g grant) decision() Decision {
	return Decision{Allowed: true, Binding: g.binding, Role: g.role, Decider: "local"}
}

// held decides for the subject and namespace it was read for. A level's role has a rule for each thing in it, so what
// names a thing is found by the name rather than by reading every rule.
type held struct {
	grants []grant
	// named is the first grant with a rule for exactly this; wide are the rules that need matching.
	named map[thing]int
	wide  []wideRule
}

type thing struct{ verb, group, resource, name string }

type wideRule struct {
	grant int
	rule  rbacv1.PolicyRule
}

func newHeld(grants []grant) held {
	h := held{grants: grants, named: map[thing]int{}}
	for i, g := range grants {
		for _, r := range g.rules {
			if len(r.ResourceNames) == 0 || hasWildcard(r.Verbs) || hasWildcard(r.APIGroups) || hasWildcard(r.Resources) {
				h.wide = append(h.wide, wideRule{i, r})
				continue
			}
			for _, verb := range r.Verbs {
				for _, group := range r.APIGroups {
					for _, resource := range r.Resources {
						for _, name := range r.ResourceNames {
							t := thing{verb, group, resource, name}
							if _, ok := h.named[t]; !ok {
								h.named[t] = i
							}
						}
					}
				}
			}
		}
	}
	return h
}

func hasWildcard(list []string) bool {
	for _, x := range list {
		if strings.Contains(x, "*") {
			return true
		}
	}
	return false
}

// Decide implements Decider.
func (h held) Decide(_ context.Context, req Request) (Decision, error) {
	first, ok := h.named[thing{req.Verb, req.Group, req.Resource, req.Name}]
	for _, w := range h.wide {
		if ok && w.grant >= first {
			break
		}
		if RuleAllows(w.rule, req) {
			first, ok = w.grant, true
			break
		}
	}
	if !ok {
		return refused, nil
	}
	return h.grants[first].decision(), nil
}

// each gives fn the roles bound to s across the cluster, then in namespace, until it returns false.
func (l Local) each(ctx context.Context, s Subject, namespace string, fn func(grant) bool) error {
	// Read in place, never changed: some cluster-wide bindings hold every project's people, and this is asked often.
	var crbs rbacv1.ClusterRoleBindingList
	if err := l.Reader.List(ctx, &crbs, client.UnsafeDisableDeepCopy); err != nil {
		return err
	}
	for i := range crbs.Items {
		b := &crbs.Items[i]
		if !subjectsMatch(b.Subjects, s, "") {
			continue
		}
		rules, err := l.rules(ctx, b.RoleRef, "")
		if err != nil {
			return err
		}
		if !fn(grant{"ClusterRoleBinding " + b.Name, b.RoleRef.Name, rules}) {
			return nil
		}
	}
	if namespace == "" {
		return nil
	}
	var rbs rbacv1.RoleBindingList
	if err := l.Reader.List(ctx, &rbs, client.InNamespace(namespace), client.UnsafeDisableDeepCopy); err != nil {
		return err
	}
	for i := range rbs.Items {
		b := &rbs.Items[i]
		if !subjectsMatch(b.Subjects, s, b.Namespace) {
			continue
		}
		rules, err := l.rules(ctx, b.RoleRef, b.Namespace)
		if err != nil {
			return err
		}
		if !fn(grant{fmt.Sprintf("RoleBinding %s/%s", b.Namespace, b.Name), b.RoleRef.Name, rules}) {
			return nil
		}
	}
	return nil
}

// rules are a bound role's; a binding to a missing role grants nothing.
func (l Local) rules(ctx context.Context, ref rbacv1.RoleRef, namespace string) ([]rbacv1.PolicyRule, error) {
	switch ref.Kind {
	case "ClusterRole":
		var cr rbacv1.ClusterRole
		err := l.Reader.Get(ctx, client.ObjectKey{Name: ref.Name}, &cr, client.UnsafeDisableDeepCopy)
		return cr.Rules, client.IgnoreNotFound(err)
	case "Role":
		var r rbacv1.Role
		err := l.Reader.Get(ctx, client.ObjectKey{Namespace: namespace, Name: ref.Name}, &r)
		return r.Rules, client.IgnoreNotFound(err)
	}
	return nil, nil
}

const serviceAccountPrefix = "system:serviceaccount:"

// isServiceAccount is user == ServiceAccountUser(namespace, name), without building the name to compare.
func isServiceAccount(user, namespace, name string) bool {
	rest, ok := strings.CutPrefix(user, serviceAccountPrefix)
	return ok && len(rest) == len(namespace)+1+len(name) && rest[len(namespace)] == ':' &&
		rest[:len(namespace)] == namespace && rest[len(namespace)+1:] == name
}

// subjectsMatch reports whether any of subjects is s. A ServiceAccount subject's empty namespace means
// the binding's own namespace.
func subjectsMatch(subjects []rbacv1.Subject, s Subject, bindingNamespace string) bool {
	for _, sub := range subjects {
		switch sub.Kind {
		case rbacv1.UserKind:
			if sub.Name == s.User {
				return true
			}
		case rbacv1.GroupKind:
			for _, g := range s.Groups {
				if g == sub.Name {
					return true
				}
			}
		case rbacv1.ServiceAccountKind:
			ns := sub.Namespace
			if ns == "" {
				ns = bindingNamespace
			}
			if isServiceAccount(s.User, ns, sub.Name) {
				return true
			}
		}
	}
	return false
}

// RuleAllows reports whether one PolicyRule covers the request, as the RBAC authorizer matches it.
func RuleAllows(rule rbacv1.PolicyRule, req Request) bool {
	return matches(rule.Verbs, req.Verb) &&
		matches(rule.APIGroups, req.Group) &&
		resourceMatches(rule.Resources, req.Resource) &&
		(len(rule.ResourceNames) == 0 || contains(rule.ResourceNames, req.Name))
}

func matches(list []string, v string) bool {
	for _, x := range list {
		if x == rbacv1.VerbAll || x == v {
			return true
		}
	}
	return false
}

// resourceMatches handles "*", "resource", "resource/subresource" and "*/subresource".
func resourceMatches(list []string, resource string) bool {
	sub := ""
	for i := 0; i < len(resource); i++ {
		if resource[i] == '/' {
			sub = resource[i:]
			break
		}
	}
	for _, x := range list {
		if x == rbacv1.ResourceAll || x == resource {
			return true
		}
		if sub != "" && x == "*"+sub {
			return true
		}
	}
	return false
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
