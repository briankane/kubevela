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
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	cueerrors "cuelang.org/go/cue/errors"
	"github.com/Masterminds/semver/v3"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
)

// FromDefault is where a Tenant's blueprint comes from when no Tenant names one.
const FromDefault = "default"

// Following is the blueprint a Tenant follows.
type Following struct {
	Ref v1alpha1.BlueprintRef
	// From is the Tenant that names it, or FromDefault.
	From string
	// Top is the Tenant its tenant scope is set up for: the one naming it, or the top-level one on the default.
	Top string
	// Values are the Tenants', the outermost first.
	Values []*runtime.RawExtension
}

// Follow is what the last Tenant of chain (root first) follows: the nearest blueprint named, else def. It is nil where
// there is neither. The Platform is left out of the default.
func Follow(chain []*v1alpha1.Tenant, def *v1alpha1.BlueprintRef) *Following {
	if len(chain) == 0 {
		return nil
	}
	at := -1
	for i, t := range chain {
		if t.Spec.BlueprintRef != nil {
			at = i
		}
	}
	f := &Following{From: FromDefault}
	switch {
	case at >= 0:
		f.Ref, f.From = *chain[at].Spec.BlueprintRef, chain[at].Name
	case def == nil || def.Name == "" || chain[0].Name == PlatformTenant():
		return nil
	default:
		f.Ref, at = *def, 0
	}
	f.Ref.Namespace = cmp.Or(f.Ref.Namespace, oam.SystemDefinitionNamespace)
	f.Top = chain[at].Name
	for _, t := range chain[at:] {
		if t.Spec.Values != nil {
			f.Values = append(f.Values, t.Spec.Values)
		}
	}
	return f
}

// Published are the revisions a hub holds, by <namespace>/<name>.
type Published struct {
	Planes     map[string]*v1alpha1.TenantPlaneRevision
	Blueprints map[string]*v1alpha1.TenantBlueprintRevision
}

// RevisionName is the revision of name published at version.
func RevisionName(name, version string) string { return name + "-v" + strings.TrimPrefix(version, "v") }

// Newest is the highest version by semver, or empty.
func Newest(versions []string) string {
	var best *semver.Version
	out := ""
	for _, s := range versions {
		if v, err := semver.NewVersion(s); err == nil && (best == nil || v.GreaterThan(best)) {
			best, out = v, s
		}
	}
	return out
}

// Blueprint finds the revision ref names, or the newest published.
func (p Published) Blueprint(ref v1alpha1.BlueprintRef) (*v1alpha1.TenantBlueprintRevision, error) {
	if ref.Revision == "" {
		var versions []string
		for _, r := range p.Blueprints {
			if r.Namespace == ref.Namespace && r.Name == RevisionName(ref.Name, r.Spec.Version) {
				versions = append(versions, r.Spec.Version)
			}
		}
		if ref.Revision = RevisionName(ref.Name, Newest(versions)); len(versions) == 0 {
			return nil, fmt.Errorf("blueprint %s/%s has no published revision", ref.Namespace, ref.Name)
		}
	}
	if r := p.Blueprints[ref.Namespace+"/"+ref.Revision]; r != nil && r.Name == RevisionName(ref.Name, r.Spec.Version) {
		return r, nil
	}
	return nil, fmt.Errorf("blueprint %s/%s has no revision %s", ref.Namespace, ref.Name, ref.Revision)
}

// Plane is a plane as a Tenant gets it: its revision, with its values worked out.
type Plane struct {
	Name string
	// ID is the plane as what it makes is labelled, <home>.<name>, and Home the namespace it lives in and acts as.
	ID, Home  string
	Revision  *v1alpha1.TenantPlaneRevision
	DependsOn []string
	Params    map[string]any
	// Err is why it cannot be set up: its revision is missing, or its values do not fit.
	Err error
}

// For is what a blueprint gives a Tenant that follows it as f, in the blueprint's order.
func (p Published) For(rev *v1alpha1.TenantBlueprintRevision, f *Following) []Plane {
	out := make([]Plane, 0, len(rev.Spec.Blueprint.Planes))
	for _, bp := range rev.Spec.Blueprint.Planes {
		home := cmp.Or(bp.Ref.Namespace, rev.Namespace)
		pl := Plane{Name: bp.Name, ID: home + "." + bp.Ref.Name, Home: home, DependsOn: bp.DependsOn}
		pl.Revision = p.Planes[home+"/"+bp.Ref.Revision]
		if pl.Revision == nil || pl.Revision.Name != RevisionName(bp.Ref.Name, pl.Revision.Spec.Version) {
			pl.Revision, pl.Err = nil, fmt.Errorf("plane %s/%s has no revision %s", home, bp.Ref.Name, bp.Ref.Revision)
			out = append(out, pl)
			continue
		}
		pl.Params, pl.Err = pl.params(bp.Values, f.Values)
		out = append(out, pl)
	}
	return out
}

// Choose is the last Tenant of chain (root first) as it would be following ref, or with none the blueprint it gets from
// above, with values of its own for that blueprint's planes, by their name in it. It says what is wrong with them where the
// blueprint is not published, has no such plane, or a plane does not take them.
func (p Published) Choose(chain []*v1alpha1.Tenant, def, ref *v1alpha1.BlueprintRef, values map[string]map[string]any) (*v1alpha1.Tenant, error) {
	next := chain[len(chain)-1].DeepCopy()
	next.Spec.BlueprintRef, next.Spec.Values = ref, nil
	if len(values) > 0 {
		raw, err := json.Marshal(values)
		if err != nil {
			return nil, err
		}
		next.Spec.Values = &runtime.RawExtension{Raw: raw}
	}
	level := append(slices.Clone(chain[:len(chain)-1]), next)
	f := Follow(level, def)
	if f == nil {
		if len(values) > 0 {
			return nil, errors.New("it follows no blueprint, so there is nothing to set")
		}
		return next, nil
	}
	rev, err := p.Blueprint(f.Ref)
	if err != nil {
		return nil, err
	}
	planes := map[string]Plane{}
	for _, pl := range p.For(rev, f) {
		planes[pl.Name] = pl
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		pl, ok := planes[name]
		if !ok {
			return nil, fmt.Errorf("blueprint %s/%s has no plane %s", rev.Namespace, f.Ref.Name, name)
		}
		if pl.Err != nil {
			return nil, fmt.Errorf("plane %s: %w", name, pl.Err)
		}
	}
	return next, nil
}

// params are the plane's parameters: its defaults, then the blueprint's values, then each Tenant's.
func (p Plane) params(blueprint *runtime.RawExtension, tenants []*runtime.RawExtension) (map[string]any, error) {
	var values any = map[string]any{}
	if blueprint != nil && len(blueprint.Raw) > 0 {
		if err := json.Unmarshal(blueprint.Raw, &values); err != nil {
			return nil, fmt.Errorf("the blueprint's values: %w", err)
		}
	}
	for _, t := range tenants {
		var by map[string]any
		if err := json.Unmarshal(t.Raw, &by); err != nil {
			return nil, fmt.Errorf("the Tenant's values: %w", err)
		}
		if over, ok := by[p.Name]; ok {
			values = merged(values, over)
		}
	}
	raw, err := json.Marshal(values)
	if err != nil {
		return nil, err
	}
	return planeParameter(p.Revision.Spec.Plane.Parameter, raw)
}

// merged is over laid on base: objects merge, and anything else is replaced.
func merged(base, over any) any {
	b, ok := base.(map[string]any)
	o, both := over.(map[string]any)
	if !ok || !both {
		return over
	}
	for k, v := range o {
		if old, there := b[k]; there {
			v = merged(old, v)
		}
		b[k] = v
	}
	return b
}

// PlanePlace is one place a plane's scope is set up in.
type PlanePlace struct {
	Scope   v1alpha1.PlaneScopeName
	Cluster string
	// Namespace is the Tenant's shared one for the tenant scope, the project's for the project scope, and the env.
	Namespace string
	// Project is the project's hub namespace, or empty for the tenant scope.
	Project string
	Info    tenancyctx.Info
}

// String is the place as <cluster>/<namespace>.
func (p PlanePlace) String() string { return p.Cluster + "/" + p.Namespace }

// PlanePlaces are the places the last Tenant of chain sets up for f: itself, if the blueprint is set on it, and each of its
// own projects with what each may deploy to. A project whose namespace is not ready yet, or that is going, has none.
func PlanePlaces(chain []*v1alpha1.Tenant, f *Following, projects []*v1alpha1.Project, shared string) []PlanePlace {
	var out []PlanePlace
	tenant := chain[len(chain)-1].Name
	if f.Top == tenant {
		out = append(out, PlanePlace{Scope: v1alpha1.PlaneScopeTenant, Cluster: multicluster.ClusterLocalName, Namespace: shared, Info: ChainInfo(chain, nil)})
	}
	for _, p := range projects {
		if ProjectTenant(p) != tenant || Going(p) || p.Status.Phase != v1alpha1.NamespaceReady {
			continue
		}
		ns, info := ProjectNamespace(p), ChainInfo(chain, p)
		out = append(out, PlanePlace{Scope: v1alpha1.PlaneScopeProject, Cluster: multicluster.ClusterLocalName, Namespace: ns, Project: ns, Info: info})
		// Its own namespace is always somewhere it may deploy to, though its status does not list it.
		own := multicluster.ClusterLocalName + "/" + ns
		for _, d := range append([]string{own}, slices.DeleteFunc(slices.Clone(p.Status.Destinations), func(d string) bool { return d == own })...) {
			cluster, env, _ := strings.Cut(d, "/")
			at := info
			at.Destination = tenancyctx.Destination{Cluster: cluster, Env: env}
			out = append(out, PlanePlace{Scope: v1alpha1.PlaneScopeDestination, Cluster: cluster, Namespace: env, Project: ns, Info: at})
		}
	}
	return out
}

// Components are what the plane sets up at place, its $(context.*) and $(parameter.*) resolved. A string that is one
// expression takes the value as it is, one with text around it the value as a string.
func (p Plane) Components(place PlanePlace) ([]common.ApplicationComponent, error) {
	scope := p.Revision.Spec.Plane.Scopes.Get(place.Scope)
	if scope == nil {
		return nil, nil
	}
	info := place.Info.Filled()
	vars := map[string]any{"parameter": p.Params, "context": map[string]any{
		"tenant":      map[string]any{"name": info.Tenant.Name, "path": info.Tenant.Path, "attributes": info.Tenant.Attributes},
		"project":     map[string]any{"name": info.Project.Name, "attributes": info.Project.Attributes, "environments": info.Project.Environments},
		"destination": map[string]any{"cluster": info.Destination.Cluster, "env": info.Destination.Env},
	}}
	raw, err := json.Marshal(scope.Components)
	if err != nil {
		return nil, err
	}
	var tree any
	if err := json.Unmarshal(raw, &tree); err != nil {
		return nil, err
	}
	resolved, err := resolve(tree, vars)
	if err != nil {
		return nil, err
	}
	if raw, err = json.Marshal(resolved); err != nil {
		return nil, err
	}
	var out []common.ApplicationComponent
	return out, json.Unmarshal(raw, &out)
}

// BlueprintProblem says what is wrong with a blueprint's planes: one twice, or a dependsOn that names none or goes round.
func BlueprintProblem(spec v1alpha1.TenantBlueprintSpec, home string) error {
	depends, refs := map[string][]string{}, map[string]string{}
	for _, p := range spec.Planes {
		depends[p.Name] = p.DependsOn
		ref := cmp.Or(p.Ref.Namespace, home) + "/" + p.Ref.Name
		if other, ok := refs[ref]; ok {
			return fmt.Errorf("planes %s and %s are the same plane, %s", other, p.Name, ref)
		}
		refs[ref] = p.Name
	}
	done := map[string]bool{}
	var visit func(name string, path []string) error
	visit = func(name string, path []string) error {
		if slices.Contains(path, name) {
			return fmt.Errorf("planes depend on each other: %s", strings.Join(append(path[slices.Index(path, name):], name), " > "))
		}
		if done[name] {
			return nil
		}
		for _, d := range depends[name] {
			if _, ok := depends[d]; !ok {
				return fmt.Errorf("plane %s depends on %s, which is not in the blueprint", name, d)
			}
			if err := visit(d, append(slices.Clone(path), name)); err != nil {
				return err
			}
		}
		done[name] = true
		return nil
	}
	for _, p := range spec.Planes {
		if err := visit(p.Name, nil); err != nil {
			return err
		}
	}
	return nil
}

// SpecHash identifies a spec, for telling another one published under the same version.
func SpecHash(spec any) string {
	b, _ := json.Marshal(spec)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])[:16]
}

// ChainInfo is the render context of a project of the last Tenant of chain, or of that Tenant itself.
func ChainInfo(chain []*v1alpha1.Tenant, p *v1alpha1.Project) tenancyctx.Info {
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

// planeParameter evaluates a plane's CUE parameter with values, defaults applied.
func planeParameter(parameter string, values []byte) (map[string]any, error) {
	if strings.TrimSpace(parameter) == "" {
		parameter = "{}"
	}
	cctx := cuecontext.New()
	v := cctx.CompileString("#parameter: {\n" + parameter + "\n}\nparameter: #parameter")
	if v.Err() != nil {
		return nil, fmt.Errorf("parameter: %w", v.Err())
	}
	if len(values) > 0 {
		v = v.FillPath(cue.ParsePath("parameter"), cctx.CompileBytes(values))
	}
	pv := v.LookupPath(cue.ParsePath("parameter"))
	if err := pv.Validate(cue.Concrete(true)); err != nil {
		return nil, valueError(err)
	}
	b, err := pv.MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("parameter: %w", err)
	}
	out := map[string]any{}
	return out, json.Unmarshal(b, &out)
}

// valueError says which values do not fit and why. CUE's own message counts the ways a default was not met and stops there.
func valueError(err error) error {
	var out []string
	for _, e := range cueerrors.Errors(err) {
		format, args := e.Msg()
		msg := fmt.Sprintf(format, args...)
		if strings.Contains(msg, "empty disjunction") || strings.HasPrefix(msg, "conflicting values") && strings.Contains(msg, `"`) {
			continue
		}
		if line := strings.TrimPrefix(strings.TrimPrefix(strings.Join(e.Path(), "."), "#parameter."), "parameter.") + ": " + msg; !slices.Contains(out, line) {
			out = append(out, line)
		}
	}
	if len(out) == 0 {
		return fmt.Errorf("parameter: %w", err)
	}
	return errors.New(strings.Join(out, "; "))
}

var expr = regexp.MustCompile(`\$\(((?:context|parameter)(?:\.[A-Za-z0-9_-]+)+)\)`)

func resolve(v any, vars map[string]any) (any, error) { return resolveExpr(expr, v, vars) }

// resolveExpr looks the paths that re finds in v up in vars.
func resolveExpr(re *regexp.Regexp, v any, vars map[string]any) (any, error) {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			r, err := resolveExpr(re, e, vars)
			if err != nil {
				return nil, err
			}
			x[k] = r
		}
		return x, nil
	case []any:
		for i, e := range x {
			r, err := resolveExpr(re, e, vars)
			if err != nil {
				return nil, err
			}
			x[i] = r
		}
		return x, nil
	case string:
		if m := re.FindStringSubmatch(x); m != nil && m[0] == x {
			return lookupPath(vars, m[1])
		}
		var firstErr error
		out := re.ReplaceAllStringFunc(x, func(s string) string {
			val, err := lookupPath(vars, re.FindStringSubmatch(s)[1])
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

// ReadPath is what path, as in $(path), reads of vars.
func ReadPath(vars map[string]any, path string) (any, error) { return lookupPath(vars, path) }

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

// ConfigName is the Config in the system namespace that says what Tenants get by default.
const ConfigName = "tenancy"

// DefaultBlueprint is the blueprint of Tenants that name none, from the tenancy Config, or nil.
func DefaultBlueprint(ctx context.Context, c client.Reader) (*v1alpha1.BlueprintRef, error) {
	cfg := &configv1alpha1.Config{}
	if err := c.Get(ctx, client.ObjectKey{Namespace: oam.SystemDefinitionNamespace, Name: ConfigName}, cfg); err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	if cfg.Spec.Properties == nil {
		return nil, nil
	}
	var props struct {
		DefaultBlueprint *v1alpha1.BlueprintRef `json:"defaultBlueprint"`
	}
	if err := json.Unmarshal(cfg.Spec.Properties.Raw, &props); err != nil {
		return nil, fmt.Errorf("the %s Config: %w", ConfigName, err)
	}
	return props.DefaultBlueprint, nil
}

// LoadPublished reads every revision the hub holds.
func LoadPublished(ctx context.Context, c client.Reader) (Published, error) {
	p := Published{Planes: map[string]*v1alpha1.TenantPlaneRevision{}, Blueprints: map[string]*v1alpha1.TenantBlueprintRevision{}}
	var planes v1alpha1.TenantPlaneRevisionList
	if err := c.List(ctx, &planes); err != nil {
		return p, err
	}
	for i := range planes.Items {
		p.Planes[planes.Items[i].Namespace+"/"+planes.Items[i].Name] = &planes.Items[i]
	}
	var blueprints v1alpha1.TenantBlueprintRevisionList
	if err := c.List(ctx, &blueprints); err != nil {
		return p, err
	}
	for i := range blueprints.Items {
		p.Blueprints[blueprints.Items[i].Namespace+"/"+blueprints.Items[i].Name] = &blueprints.Items[i]
	}
	return p, nil
}
