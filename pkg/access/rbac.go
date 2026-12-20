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

	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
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
	var crbs rbacv1.ClusterRoleBindingList
	if err := l.Reader.List(ctx, &crbs); err != nil {
		return Decision{}, err
	}
	for i := range crbs.Items {
		b := &crbs.Items[i]
		if !subjectsMatch(b.Subjects, req.Subject, "") {
			continue
		}
		ok, err := l.roleAllows(ctx, b.RoleRef, "", req)
		if err != nil {
			return Decision{}, err
		}
		if ok {
			return Decision{Allowed: true, Binding: "ClusterRoleBinding " + b.Name, Role: b.RoleRef.Name, Decider: "local"}, nil
		}
	}
	if req.Namespace != "" {
		var rbs rbacv1.RoleBindingList
		if err := l.Reader.List(ctx, &rbs, client.InNamespace(req.Namespace)); err != nil {
			return Decision{}, err
		}
		for i := range rbs.Items {
			b := &rbs.Items[i]
			if !subjectsMatch(b.Subjects, req.Subject, b.Namespace) {
				continue
			}
			ok, err := l.roleAllows(ctx, b.RoleRef, b.Namespace, req)
			if err != nil {
				return Decision{}, err
			}
			if ok {
				return Decision{Allowed: true, Binding: fmt.Sprintf("RoleBinding %s/%s", b.Namespace, b.Name), Role: b.RoleRef.Name, Decider: "local"}, nil
			}
		}
	}
	return Decision{Allowed: false, Reason: "no binding grants it", Decider: "local"}, nil
}

func (l Local) roleAllows(ctx context.Context, ref rbacv1.RoleRef, namespace string, req Request) (bool, error) {
	var rules []rbacv1.PolicyRule
	switch ref.Kind {
	case "ClusterRole":
		var cr rbacv1.ClusterRole
		if err := l.Reader.Get(ctx, client.ObjectKey{Name: ref.Name}, &cr); err != nil {
			if apierrors.IsNotFound(err) {
				return false, nil // a binding to a missing role grants nothing
			}
			return false, err
		}
		rules = cr.Rules
	case "Role":
		var r rbacv1.Role
		if err := l.Reader.Get(ctx, client.ObjectKey{Namespace: namespace, Name: ref.Name}, &r); err != nil {
			if apierrors.IsNotFound(err) {
				return false, nil
			}
			return false, err
		}
		rules = r.Rules
	default:
		return false, nil
	}
	for i := range rules {
		if RuleAllows(rules[i], req) {
			return true, nil
		}
	}
	return false, nil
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
			if ServiceAccountUser(ns, sub.Name) == s.User {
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
