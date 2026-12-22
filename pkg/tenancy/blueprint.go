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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/Masterminds/semver/v3"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
)

// Stamp is one Application a blueprint scope wants, in the blueprint's home.
type Stamp struct {
	Namespace string
	Name      string
	Labels    map[string]string
	Revision  string
	Spec      v1beta1.ApplicationSpec
}

// BlueprintProblem is a blueprint a tenant names that cannot be stamped, and why.
type BlueprintProblem struct {
	Tenant, Blueprint, Reason string
}

// Blueprints are the TenantBlueprints a hub holds, by <home>.<name>.
type Blueprints map[string]*v1alpha1.TenantBlueprint

// BlueprintKey is a blueprint's <home>.<name>.
func BlueprintKey(b *v1alpha1.TenantBlueprint) string { return b.Namespace + "." + b.Name }

// Revision resolves a ref's version: the one pinned, or the latest published.
func (bs Blueprints) Revision(ref v1alpha1.BlueprintRef) (*v1alpha1.BlueprintRevision, string) {
	b, ok := bs[ref.Name]
	if !ok {
		return nil, fmt.Sprintf("no TenantBlueprint %s (written <home>.<name>)", ref.Name)
	}
	var best *v1alpha1.BlueprintRevision
	var bestV *semver.Version
	for i := range b.Status.Revisions {
		r := &b.Status.Revisions[i]
		if ref.Version != "" {
			if strings.TrimPrefix(r.Version, "v") == strings.TrimPrefix(ref.Version, "v") {
				return r, ""
			}
			continue
		}
		v, err := semver.NewVersion(r.Version)
		if err == nil && (bestV == nil || v.GreaterThan(bestV)) {
			best, bestV = r, v
		}
	}
	if ref.Version != "" {
		return nil, fmt.Sprintf("%s has no published version %s", ref.Name, ref.Version)
	}
	if best == nil {
		return nil, fmt.Sprintf("%s has no published version yet", ref.Name)
	}
	return best, ""
}

// SpecHash identifies a blueprint spec, for telling a republished version from a new one.
func SpecHash(spec v1alpha1.TenantBlueprintSpec) string {
	b, _ := json.Marshal(spec)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])[:16]
}

// Stamps works out every stamp the tenants' blueprints want. destinations are each planned project's allowed destinations
// as cluster/env; a project not in it (namespace not ready, being retired) gets no stamps. A blueprint's tenant
// scope is stamped for the tenant naming it; its project and destination scopes for every project at or below it, with
// the naming tenant's properties, so a child cannot change a parent's.
func Stamps(tenants map[string]*v1alpha1.Tenant, projects map[string]*v1alpha1.Project, destinations map[string][]string, bs Blueprints) ([]Stamp, []BlueprintProblem) {
	var out []Stamp
	var problems []BlueprintProblem
	for _, tn := range sortedKeys(tenants) {
		t := tenants[tn]
		if t.DeletionTimestamp != nil {
			continue
		}
		for _, ref := range t.Spec.Blueprints {
			rev, why := bs.Revision(ref)
			if rev == nil {
				problems = append(problems, BlueprintProblem{tn, ref.Name, why})
				continue
			}
			params, err := blueprintParameter(rev.Spec.Parameter, ref.Properties)
			if err != nil {
				problems = append(problems, BlueprintProblem{tn, ref.Name, err.Error()})
				continue
			}
			home := bs[ref.Name].Namespace
			base := map[string]string{LabelManaged: "true", LabelBlueprint: ref.Name, LabelTenant: tn}
			add := func(scope v1alpha1.BlueprintScopeName, sc *v1alpha1.BlueprintScope, info tenancyctx.Info, subject string, extra map[string]string, place *v1beta1.AppPolicy) {
				if sc == nil {
					return
				}
				st, err := stamp(sc, info, params, place, ref.Name)
				if err != nil {
					problems = append(problems, BlueprintProblem{tn, ref.Name, fmt.Sprintf("scope %s for %s: %v", scope, subject, err)})
					return
				}
				labels := map[string]string{LabelScope: string(scope)}
				for k, v := range base {
					labels[k] = v
				}
				for k, v := range extra {
					labels[k] = v
				}
				st.Namespace, st.Labels, st.Revision = home, labels, rev.Version
				st.Name = stampName(bs[ref.Name].Name, string(scope), tn+"/"+subject)
				out = append(out, st)
			}
			chain := roles.Chain(tn, tenants)
			add(v1alpha1.BlueprintScopeTenant, rev.Spec.Scopes.Tenant, chainInfo(chain, nil), tn, nil, nil)
			for _, pn := range sortedKeys(projects) {
				p := projects[pn]
				ts, planned := destinations[pn]
				if !planned || p.DeletionTimestamp != nil || !inChain(roles.Chain(ProjectTenant(p), tenants), tn) {
					continue
				}
				info := chainInfo(roles.Chain(ProjectTenant(p), tenants), p)
				add(v1alpha1.BlueprintScopeProject, rev.Spec.Scopes.Project, info, pn, map[string]string{LabelProject: pn},
					topology(multicluster.ClusterLocalName, pn))
				for _, destination := range ts {
					cluster, env, _ := strings.Cut(destination, "/")
					tinfo := info
					tinfo.Destination = tenancyctx.Destination{Cluster: cluster, Env: env}
					add(v1alpha1.BlueprintScopeDestination, rev.Spec.Scopes.Destination, tinfo, pn+"/"+destination,
						map[string]string{LabelProject: pn, LabelDestination: cluster + "." + env}, topology(cluster, env))
				}
			}
		}
	}
	return out, problems
}

// chainInfo is the render context a stamp is resolved with: the project's tenant chain, or the naming tenant's.
func chainInfo(chain []*v1alpha1.Tenant, p *v1alpha1.Project) tenancyctx.Info {
	m := Membership{Project: p, Chain: chain}
	if p == nil {
		m.Project = &v1alpha1.Project{}
	}
	info := m.Info()
	if p == nil {
		info.Project = tenancyctx.Project{}
	}
	return info.Filled()
}

func topology(cluster, namespace string) *v1beta1.AppPolicy {
	raw, _ := json.Marshal(map[string]any{"clusters": []string{cluster}, "namespace": namespace})
	return &v1beta1.AppPolicy{Name: "tenancy-destination", Type: "topology", Properties: &runtime.RawExtension{Raw: raw}}
}

// stampName is readable where it fits and unique through a hash of what it is for. It stays within 49 characters:
// KubeVela labels what an Application makes with its revision, <name>-v<N>, and a label value is at most 63.
func stampName(blueprint, scope, subject string) string {
	sum := sha256.Sum256([]byte(blueprint + "|" + scope + "|" + subject))
	readable := strings.ToLower(regexp.MustCompile(`[^a-zA-Z0-9-]+`).ReplaceAllString(blueprint+"-"+scope+"-"+subject, "-"))
	if len(readable) > 40 {
		readable = readable[:40]
	}
	return strings.Trim(readable, "-") + "-" + hex.EncodeToString(sum[:])[:8]
}

// blueprintParameter evaluates a blueprint's CUE parameter with a ref's properties, defaults applied.
func blueprintParameter(parameter string, props *runtime.RawExtension) (map[string]any, error) {
	if strings.TrimSpace(parameter) == "" {
		return map[string]any{}, nil
	}
	cctx := cuecontext.New()
	v := cctx.CompileString("parameter: " + parameter)
	if v.Err() != nil {
		return nil, fmt.Errorf("parameter: %w", v.Err())
	}
	if props != nil && len(props.Raw) > 0 {
		v = v.FillPath(cue.ParsePath("parameter"), cctx.CompileBytes(props.Raw))
	}
	pv := v.LookupPath(cue.ParsePath("parameter"))
	if err := pv.Validate(cue.Concrete(true)); err != nil {
		return nil, fmt.Errorf("parameter: %w", err)
	}
	b, err := pv.MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("parameter: %w", err)
	}
	out := map[string]any{}
	return out, json.Unmarshal(b, &out)
}

var expr = regexp.MustCompile(`\$\(((?:context|parameter)(?:\.[A-Za-z0-9_-]+)+)\)`)

// stamp builds a scope's Application spec, resolving $(context.*) and $(parameter.*) in its properties: a string
// that is one expression takes the value as it is, one with text around it the value as a string.
func stamp(sc *v1alpha1.BlueprintScope, info tenancyctx.Info, params map[string]any, place *v1beta1.AppPolicy, blueprint string) (Stamp, error) {
	vars := map[string]any{"parameter": params, "context": map[string]any{
		"tenant":      map[string]any{"name": info.Tenant.Name, "path": info.Tenant.Path, "attributes": info.Tenant.Attributes},
		"project":     map[string]any{"name": info.Project.Name, "attributes": info.Project.Attributes, "environments": info.Project.Environments},
		"destination": map[string]any{"cluster": info.Destination.Cluster, "env": info.Destination.Env},
	}}
	raw, err := json.Marshal(struct {
		Components []common.ApplicationComponent `json:"components"`
		Policies   []v1alpha1.BlueprintPolicy    `json:"policies,omitempty"`
		Workflow   *runtime.RawExtension         `json:"workflow,omitempty"`
	}{sc.Components, sc.Policies, sc.Workflow})
	if err != nil {
		return Stamp{}, err
	}
	var tree any
	if err := json.Unmarshal(raw, &tree); err != nil {
		return Stamp{}, err
	}
	resolved, err := resolve(tree, vars)
	if err != nil {
		return Stamp{}, err
	}
	if raw, err = json.Marshal(resolved); err != nil {
		return Stamp{}, err
	}
	var spec v1beta1.ApplicationSpec
	if err := json.Unmarshal(raw, &spec); err != nil {
		return Stamp{}, err
	}
	// Everything a stamp makes carries its blueprint, which the admission guard keeps project people off.
	mark, _ := json.Marshal(map[string]string{LabelBlueprint: blueprint})
	names := make([]string, 0, len(spec.Components))
	for i := range spec.Components {
		names = append(names, spec.Components[i].Name)
		spec.Components[i].Traits = append(spec.Components[i].Traits, common.ApplicationTrait{Type: "labels", Properties: &runtime.RawExtension{Raw: mark}})
	}
	if place != nil {
		spec.Policies = append(spec.Policies, *place)
	}
	// A stamp takes over what it renders, so a project's new tenant adopts what its old one's blueprint made.
	takeOver, _ := json.Marshal(map[string]any{"rules": []any{map[string]any{"selector": map[string]any{"componentNames": names}}}})
	spec.Policies = append(spec.Policies, v1beta1.AppPolicy{Name: "tenancy-take-over", Type: "take-over", Properties: &runtime.RawExtension{Raw: takeOver}})
	return Stamp{Spec: spec}, nil
}

func resolve(v any, vars map[string]any) (any, error) {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			r, err := resolve(e, vars)
			if err != nil {
				return nil, err
			}
			x[k] = r
		}
		return x, nil
	case []any:
		for i, e := range x {
			r, err := resolve(e, vars)
			if err != nil {
				return nil, err
			}
			x[i] = r
		}
		return x, nil
	case string:
		if m := expr.FindStringSubmatch(x); m != nil && m[0] == x {
			return lookupPath(vars, m[1])
		}
		var firstErr error
		out := expr.ReplaceAllStringFunc(x, func(s string) string {
			val, err := lookupPath(vars, expr.FindStringSubmatch(s)[1])
			if err != nil {
				firstErr = err
				return s
			}
			if str, ok := val.(string); ok {
				return str
			}
			b, _ := json.Marshal(val)
			return string(b)
		})
		return out, firstErr
	}
	return v, nil
}

func lookupPath(vars map[string]any, path string) (any, error) {
	var cur any = vars
	for _, part := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("$(%s): %s is not an object", path, part)
		}
		switch t := m[part].(type) {
		case nil:
			return nil, fmt.Errorf("$(%s) is not set", path)
		case map[string]string:
			conv := map[string]any{}
			for k, v := range t {
				conv[k] = v
			}
			cur = conv
		default:
			cur = t
		}
	}
	return cur, nil
}

// StampKey is what identifies a stamp across reconciles: namespace and name.
func StampKey(o metav1.Object) string { return o.GetNamespace() + "/" + o.GetName() }

// StampHealthy is a stamp running with every component healthy.
func StampHealthy(app *v1beta1.Application) bool {
	if app.Status.Phase != common.ApplicationRunning {
		return false
	}
	for _, s := range app.Status.Services {
		if !s.Healthy {
			return false
		}
	}
	return true
}

// StampInfo is the render context of a stamped Application: its project's (or, for a tenant stamp, its naming
// tenant's) and its destination. It reports false for anything else, and for a stamp outside its blueprint's home,
// which only the hub's admins can write.
func StampInfo(ctx context.Context, c client.Reader, app *v1beta1.Application) (tenancyctx.Info, bool) {
	bp := app.Labels[LabelBlueprint]
	home, _, ok := strings.Cut(bp, ".")
	if !ok || app.Labels[LabelManaged] != "true" || app.Namespace != home {
		return tenancyctx.Info{}, false
	}
	var info tenancyctx.Info
	if pn := app.Labels[LabelProject]; pn != "" {
		m, err := LookupOnHub(ctx, c, pn)
		if err != nil || !m.IsProject() {
			return tenancyctx.Info{}, false
		}
		info = m.Info()
	} else {
		var tl v1alpha1.TenantList
		if err := c.List(ctx, &tl); err != nil {
			return tenancyctx.Info{}, false
		}
		tenants := map[string]*v1alpha1.Tenant{}
		for i := range tl.Items {
			tenants[tl.Items[i].Name] = &tl.Items[i]
		}
		info = chainInfo(roles.Chain(app.Labels[LabelTenant], tenants), nil)
	}
	if t := app.Labels[LabelDestination]; t != "" {
		if i := strings.LastIndex(t, "."); i > 0 {
			info.Destination = tenancyctx.Destination{Cluster: t[:i], Env: t[i+1:]}
		}
	}
	return info.Filled(), true
}
