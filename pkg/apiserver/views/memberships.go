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
package views

import (
	"context"

	authenticationv1 "k8s.io/api/authentication/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/accessrules"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/tenancy/grants"
)

// Members says what somebody belongs to (KEP-2.38, What you belong to).
type Members struct{ Client client.Client }

// Of is what user belongs to.
func (m *Members) Of(ctx context.Context, user authenticationv1.UserInfo) (*views.Membership, error) {
	tenants, projects, err := m.load(hub(ctx))
	if err != nil {
		return nil, err
	}
	conns, _, err := tenancy.PlatformConfigs(hub(ctx), m.Client)
	if err != nil {
		return nil, err
	}
	cfg, err := grants.Config(hub(ctx), m.Client)
	if err != nil {
		return nil, err
	}
	out := &views.Membership{TypeMeta: metav1.TypeMeta{APIVersion: views.SchemeGroupVersion.String(), Kind: "Membership"}}
	in, of := tenancy.Belongs(user.Username, user.Groups, tenants, projects)
	own := map[string][]string{}
	for _, b := range of {
		p := b.Project
		v := views.ProjectMembership{Tenant: tenancy.ProjectTenant(p), Name: p.Name, Alias: p.Annotations[tenancy.AnnotationAlias], Description: p.Spec.Description,
			Namespace: tenancy.ProjectNamespace(p), Destinations: p.Status.Destinations, Roles: b.Holds, Assumes: b.Assumes}
		if v.Description == "" {
			v.Description = p.Annotations[tenancy.AnnotationDescription]
		}
		v.Status, v.Message = tenancy.Readiness(p, p.Status.Conditions)
		for _, e := range p.Status.Environments {
			if v.Environments == nil {
				v.Environments = map[string]string{}
			}
			v.Environments[e.Name] = e.Namespace
		}
		own[v.Tenant] = append(own[v.Tenant], p.Name)
		out.Status.Projects = append(out.Status.Projects, v)
	}
	for _, b := range in {
		t := b.Tenant
		v := views.TenantMembership{Name: t.Name, Alias: t.Annotations[tenancy.AnnotationAlias], Parent: t.Spec.Parent, Projects: own[t.Name], Roles: b.Holds, Assumes: b.Assumes}
		if b.In() {
			v.Status, v.Message = tenancy.Readiness(t, t.Status.Conditions)
			for _, o := range tenancy.Operators(roles.Chain(t.Name, tenants), cfg) {
				v.Operators = append(v.Operators, views.TenantOperator{Role: o.Role, Runs: o.Run, Approves: o.Approve})
			}
			for _, r := range tenancy.SharesWith(tenants, conns, t.Name) {
				c := connection(r.Connection)
				c.To = r.Tenant
				v.Connections = append(v.Connections, c)
			}
			for _, x := range tenancy.SharedWithIt(tenants, conns, t.Name) {
				c := connection(x)
				c.From = x.From
				v.Connections = append(v.Connections, c)
			}
		}
		out.Status.Tenants = append(out.Status.Tenants, v)
	}
	return out, nil
}

func connection(c accessrules.Connection) views.TenantConnection {
	out := views.TenantConnection{Configs: c.Configs, ConfigMaps: c.ConfigMaps, Secrets: c.Secrets}
	for _, r := range c.Rules {
		out.Rules = append(out.Rules, views.TenantConnectionRule{Kinds: r.Kinds, Verbs: r.Verbs})
	}
	return out
}

// load is every Tenant, by name, and every project.
func (m *Members) load(ctx context.Context) (map[string]*v1alpha1.Tenant, []*v1alpha1.Project, error) {
	var tl v1alpha1.TenantList
	if err := m.Client.List(ctx, &tl); err != nil {
		return nil, nil, err
	}
	var pl v1alpha1.ProjectList
	if err := m.Client.List(ctx, &pl); err != nil {
		return nil, nil, err
	}
	tenants, projects := make(map[string]*v1alpha1.Tenant, len(tl.Items)), make([]*v1alpha1.Project, 0, len(pl.Items))
	for i := range tl.Items {
		tenants[tl.Items[i].Name] = &tl.Items[i]
	}
	for i := range pl.Items {
		projects = append(projects, &pl.Items[i])
	}
	return tenants, projects, nil
}
