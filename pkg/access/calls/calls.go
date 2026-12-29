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

// Package calls checks a render's provider calls as the home of the definition making them (KEP-2.37, Authors
// and what their definitions do): a definition calls a package function with its home's grants, not with those
// of the project using it.
package calls

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"cuelang.org/go/cue"
	"k8s.io/apiserver/pkg/endpoints/request"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// ResourceFunctions is what a function call is checked against: use on cue.oam.dev packages/functions, named
// <package path>.<function>, as vela/kube.#Apply.
const ResourceFunctions = "packages/functions"

// Check decides each provider call in a render. Reader reads Namespaces, Projects and Tenants on the hub;
// Decider answers as the home's project.
type Check struct {
	Reader  client.Reader
	Decider access.Decider

	functions sync.Map // cuexruntime.CUETemplater -> map[string]cuexruntime.Function
}

// Call is a cuex.CallCheck. A call is checked only under --access-mode, only to a function that is not pure
// computation, and only when the definition making it is a project's or a Tenant's: vela-system holds vela:system,
// and a definition in a namespace that is neither keeps the hub's rules from before tenants. Under audit a refusal
// is logged and the call runs.
func (c *Check) Call(ctx context.Context, provider cuexruntime.Provider, do string, call cue.Value) error {
	pkg, ok := provider.(cuexruntime.CUETemplater)
	if !ok {
		return nil
	}
	fn := c.function(pkg, do)
	if readOnly(ctx) && fn.Effect == cuexruntime.EffectWrite {
		return fmt.Errorf("a render writes nothing, and %s writes", FunctionName(pkg, fn))
	}
	if access.AccessMode == access.ModeOff || fn.Effect == cuexruntime.EffectNone {
		return nil
	}
	if err := c.holdsNoCode(ctx, call); err != nil {
		if access.AccessMode != access.ModeAudit {
			return err
		}
		klog.InfoS("--access-mode=enforce would refuse a call", "reason", err.Error())
	}
	def, ok := Home(ctx)
	if !ok || def.Namespace == oam.SystemDefinitionNamespace {
		return nil
	}
	hub := multicluster.ContextWithClusterName(request.WithUser(ctx, nil), multicluster.ClusterLocalName)
	subject, home, ok, err := c.homeSubject(hub, def.Namespace)
	if err != nil {
		return fmt.Errorf("reading the project of %s: %w", describe(def), err)
	}
	if !ok {
		return nil
	}
	name := FunctionName(pkg, fn)
	d, err := c.Decider.Decide(hub, access.Request{Subject: subject, Verb: access.VerbUse, Group: roles.GroupCue,
		Resource: ResourceFunctions, Name: name, Namespace: home})
	if err != nil {
		return fmt.Errorf("checking %s's call to %s: %w", describe(def), name, err)
	}
	if d.Allowed {
		return nil
	}
	refusal := fmt.Errorf("%s may not call %s: its home %s holds no role granting use of packages/functions %s",
		describe(def), name, def.Namespace, name)
	if access.AccessMode == access.ModeAudit {
		klog.InfoS("--access-mode=enforce would refuse a call", "reason", refusal.Error())
		return nil
	}
	return refusal
}

// Definition says why the definition making a call may not use another, of resource, in namespace, or "". Who may is as
// for an Application: a Tenant's own are for all below it unless they are privileged, and any other needs a grant.
func (c *Check) Definition(ctx context.Context, resource, namespace, name string, privileged bool) (string, error) {
	def, ok := Home(ctx)
	if access.AccessMode == access.ModeOff || !ok || def.Namespace == oam.SystemDefinitionNamespace {
		return "", nil
	}
	hub := multicluster.ContextWithClusterName(request.WithUser(ctx, nil), multicluster.ClusterLocalName)
	subject, home, ok, err := c.homeSubject(hub, def.Namespace)
	if err != nil || !ok {
		return "", err
	}
	if namespace != oam.SystemDefinitionNamespace && !privileged {
		tenant, err := access.TenantOf(hub, c.Reader, namespace)
		if err != nil || tenant != "" || namespace == def.Namespace {
			return "", err
		}
	}
	why, err := (access.Checker{Decider: c.Decider}).Use(hub, subject, home, v1beta1.Group, resource, access.QualifiedName(namespace, name))
	if err != nil || why == "" {
		return "", err
	}
	if access.AccessMode == access.ModeAudit {
		klog.InfoS("--access-mode=enforce would refuse a definition", "by", describe(def), "definition", namespace+"/"+name, "reason", why)
		return "", nil
	}
	return why, nil
}

// calledObjects are where a call says which object it is for: kube.#Get, #List and #Patch, then #Read and #Apply, and
// the forms before $params.
var calledObjects = []cue.Path{cue.ParsePath("$params.resource"), cue.ParsePath("$params.value"), cue.ParsePath("resource"), cue.ParsePath("value")}

// holdsNoCode refuses a call for an ApplicationRevision in a project's render, whoever wrote the definition making it.
// The revision holds the code of every definition its Application used, which the project's people may not read, and
// what a render reads can end up where they do.
func (c *Check) holdsNoCode(ctx context.Context, call cue.Value) error {
	named := false
	for _, p := range calledObjects {
		v := call.LookupPath(p)
		if !v.Exists() {
			continue
		}
		if items, err := v.List(); err == nil {
			for items.Next() {
				named = named || isApplicationRevision(items.Value())
			}
			continue
		}
		named = named || isApplicationRevision(v)
	}
	s, ok := renderscope.From(ctx)
	if !named || !ok || s.AppNamespace == "" || s.AppNamespace == oam.SystemDefinitionNamespace {
		return nil
	}
	hub := multicluster.ContextWithClusterName(request.WithUser(ctx, nil), multicluster.ClusterLocalName)
	m, err := tenancy.Lookup(hub, c.Reader, s.AppNamespace)
	if err != nil {
		return fmt.Errorf("reading the project of %s: %w", s.AppNamespace, err)
	}
	if !m.IsProject() {
		return nil
	}
	return fmt.Errorf("an Application in %s may not read an ApplicationRevision: it holds the code of the definitions it was rendered from", s.AppNamespace)
}

func isApplicationRevision(v cue.Value) bool {
	apiVersion, err := v.LookupPath(cue.ParsePath("apiVersion")).String()
	if err != nil {
		return false
	}
	kind, err := v.LookupPath(cue.ParsePath("kind")).String()
	return err == nil && strings.HasPrefix(apiVersion, "core.oam.dev/") && strings.TrimSuffix(kind, "List") == v1beta1.ApplicationRevisionKind
}

// homeSubject is who a definition in ns is checked as: a Tenant's definitions as the Tenant, a project's as the
// project, and those in a namespace the two share as the Tenant, which the Tenant reports (SharedWithProject).
// home is where its roles are bound. ok is false for a namespace that is neither.
func (c *Check) homeSubject(ctx context.Context, ns string) (access.Subject, string, bool, error) {
	tenant, err := access.TenantOf(ctx, c.Reader, ns)
	if err != nil {
		return access.Subject{}, "", false, err
	}
	if tenant != "" {
		above, err := access.TenantsAbove(ctx, c.Reader, access.TenantNamespace(tenant))
		if err != nil {
			return access.Subject{}, "", false, err
		}
		var names []string
		for _, a := range above {
			names = append(names, a.Tenant)
		}
		limited, err := tenancy.TenantLimited(ctx, c.Reader, append([]string{tenant}, names...))
		if err != nil {
			return access.Subject{}, "", false, err
		}
		if limited {
			return access.LimitedTenantSubject(tenant), ns, true, nil
		}
		return access.TenantSubject(tenant, names).WithDefault(), ns, true, nil
	}
	m, err := tenancy.Lookup(ctx, c.Reader, ns)
	if err != nil || !m.IsProject() {
		return access.Subject{}, "", false, err
	}
	return m.Subject(), tenancy.ProjectNamespace(m.Project), true, nil
}

type readOnlyKey struct{}

// ReadOnly marks ctx so that no call whose function writes is made under it, whoever's home makes it: a render
// for a person shows what would be applied and changes nothing.
func ReadOnly(ctx context.Context) context.Context {
	return context.WithValue(ctx, readOnlyKey{}, true)
}

// Planning lifts ReadOnly for a composition's plan, which records the calls that would change something and sends none.
func Planning(ctx context.Context) context.Context {
	return context.WithValue(ctx, readOnlyKey{}, false)
}

func readOnly(ctx context.Context) bool { return ctx.Value(readOnlyKey{}) == true }

// Home is the definition whose template is making a call: the one a render is for, else the running workflow step's,
// with a source's own definition in place of the render it resolves inside. A definition's namespace is its home; one
// with none is taken to live in the Application's namespace. ok is false outside a render.
func Home(ctx context.Context) (renderscope.DefinitionRef, bool) {
	s, ok := renderscope.From(ctx)
	if !ok {
		return renderscope.DefinitionRef{}, false
	}
	def := s.Definition
	// A component, trait or policy the step renders is recorded as the render's definition, and is not the step's.
	if def == (renderscope.DefinitionRef{}) || def.Kind == v1beta1.WorkflowStepDefinitionKind {
		if step, ok := providers.StepDefinition(ctx); ok {
			def = step
		}
	}
	if s.Reader.Kind != "" {
		def = s.Reader
	}
	if def.Namespace == "" {
		def.Namespace = s.AppNamespace
	}
	return def, def.Namespace != ""
}

// FunctionName is how a check and a role name a function: its package's path and the definition declaring it.
func FunctionName(pkg cuexruntime.CUETemplater, fn cuexruntime.Function) string {
	return pkg.GetPath() + "." + fn.Name
}

func (c *Check) function(pkg cuexruntime.CUETemplater, do string) cuexruntime.Function {
	fns, ok := c.functions.Load(pkg)
	if !ok {
		fns, _ = c.functions.LoadOrStore(pkg, cuexruntime.FunctionsOf(pkg))
	}
	if fn, ok := fns.(map[string]cuexruntime.Function)[do]; ok {
		return declared(pkg.GetPath(), fn)
	}
	return cuexruntime.Function{Name: "#" + do, Effect: cuexruntime.EffectWrite}
}

func describe(d renderscope.DefinitionRef) string {
	kind := d.Kind
	if kind == "" {
		kind = "the definition"
	}
	if d.Name == "" {
		return kind + " in " + d.Namespace
	}
	return kind + " " + d.Namespace + "/" + d.Name
}
