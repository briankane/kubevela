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

package tenancy

import (
	"context"

	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apiserver/pkg/endpoints/request"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
)

// ReachBinding names the binding, in a project's namespace, that a reads or a uses gives the project whose hub namespace
// is receiver.
func ReachBinding(receiver, verb string) string { return ShareRole(receiver) + ":" + verb }

// SharedObjects reports whether the project holding consumer may reach an object in another namespace of the hub because
// its reads or uses, or a sharing rule there, says so (renderscope.Grants.Shared). Only their bindings count: one that
// lets the project deploy to a namespace does not let its Applications elsewhere read there.
func SharedObjects(c client.Client) func(ctx context.Context, a renderscope.Access, consumer string, t renderscope.Target) (bool, error) {
	return func(ctx context.Context, a renderscope.Access, consumer string, t renderscope.Target) (bool, error) {
		ctx = multicluster.ContextWithClusterName(request.WithUser(ctx, nil), multicluster.ClusterLocalName)
		p, err := access.HolderOf(ctx, c, consumer)
		if err != nil || p == nil {
			return false, err
		}
		mapping, err := c.RESTMapper().RESTMapping(t.GroupKind)
		if meta.IsNoMatchError(err) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		verbs := []string{"get"}
		switch {
		case a == renderscope.Write:
			// A definition's write may be any of these, and the check is not told which.
			verbs = []string{"create", "patch", "delete"}
		case t.List:
			verbs = []string{"list"}
		}
		project := access.ProjectNamespace(p)
		for _, name := range []string{ReachBinding(project, access.VerbRead), ReachBinding(project, access.VerbUse), ShareRole(project)} {
			rules, err := boundRules(ctx, c, t.Namespace, name, project)
			if err != nil {
				return false, err
			}
			if allowsAll(rules, verbs, access.Request{Group: mapping.Resource.Group, Resource: mapping.Resource.Resource, Name: t.Name}) {
				return true, nil
			}
		}
		return false, nil
	}
}

// boundRules are what the binding name in namespace gives project's own ServiceAccount: nothing where either is not there.
func boundRules(ctx context.Context, c client.Reader, namespace, name, project string) ([]rbacv1.PolicyRule, error) {
	var b rbacv1.RoleBinding
	if err := c.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, &b); err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	holds := false
	for _, s := range b.Subjects {
		holds = holds || s.Kind == rbacv1.ServiceAccountKind && s.Namespace == project && s.Name == access.ProjectServiceAccount
	}
	if !holds {
		return nil, nil
	}
	if b.RoleRef.Kind == "Role" {
		var r rbacv1.Role
		err := c.Get(ctx, client.ObjectKey{Namespace: namespace, Name: b.RoleRef.Name}, &r)
		return r.Rules, client.IgnoreNotFound(err)
	}
	var r rbacv1.ClusterRole
	err := c.Get(ctx, client.ObjectKey{Name: b.RoleRef.Name}, &r)
	return r.Rules, client.IgnoreNotFound(err)
}

// allowsAll reports whether rules allow every one of verbs on what req names.
func allowsAll(rules []rbacv1.PolicyRule, verbs []string, req access.Request) bool {
	for _, req.Verb = range verbs {
		ok := false
		for i := range rules {
			ok = ok || access.RuleAllows(rules[i], req)
		}
		if !ok {
			return false
		}
	}
	return true
}
