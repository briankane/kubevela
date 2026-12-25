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

package clusterblueprint

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	pkgmulticluster "github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/appfile"
	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/sources"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// SourceCache is the cache of what sources gave, for a reader in namespace of the sources in defs, by type.
type SourceCache func(ctx context.Context, cli client.Client, namespace string, defs map[string]*v1beta1.SourceDefinition) velaprocess.SourceCacheStore

// sourceLike is any expression that begins with a source, whatever follows.
var sourceLike = regexp.MustCompile(`\$\(\s*source[.\[][^)]*\)?`)

// sourceReads are the fields read of each source in v, such as "data.host", which may each be there twice.
func sourceReads(v any) (map[string][]string, error) {
	paths, err := tenancy.Expressions(v)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for _, path := range paths {
		if rest, ok := strings.CutPrefix(path, "source."); ok {
			name, field, _ := strings.Cut(rest, ".")
			out[name] = append(out[name], field)
		}
	}
	return out, nil
}

// sourcesProblem says what is wrong with the sources of a plane as written, or with how they are read.
func sourcesProblem(spec v1beta1.ClusterPlaneSpec) error {
	depends := map[string][]string{}
	for _, s := range spec.Sources {
		reads, err := sourceReads(s.Properties)
		if err != nil {
			return fmt.Errorf("source %s: %w", s.Name, err)
		}
		if _, twice := depends[s.Name]; twice {
			return fmt.Errorf("source %s is declared twice", s.Name)
		}
		depends[s.Name] = slices.Sorted(maps.Keys(reads))
	}
	if err := orderProblem("source", depends); err != nil {
		return err
	}
	read, err := sourceReads(spec.Components)
	if err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(read)) {
		if _, ok := depends[name]; !ok {
			return fmt.Errorf("$(source.%s) is read, but the plane has no source %s", name, name)
		}
	}
	raw, err := json.Marshal([]any{spec.Sources, spec.Components})
	if err != nil {
		return err
	}
	for _, found := range sourceLike.FindAllString(string(raw), -1) {
		if paths, _ := tenancy.Expressions(found); len(paths) == 0 || strings.Count(paths[0], ".") < 2 {
			return fmt.Errorf("%s can't be read: write $(source.<name>.<field>)", found)
		}
	}
	return nil
}

// sourcesInOrder are all with each after those it reads.
func sourcesInOrder(all []v1beta1.ClusterPlaneSource) ([]v1beta1.ClusterPlaneSource, error) {
	out, done := make([]v1beta1.ClusterPlaneSource, 0, len(all)), map[string]bool{}
	var visit func(s v1beta1.ClusterPlaneSource) error
	visit = func(s v1beta1.ClusterPlaneSource) error {
		if done[s.Name] {
			return nil
		}
		done[s.Name] = true
		reads, err := sourceReads(s.Properties)
		if err != nil {
			return err
		}
		for _, o := range all {
			if len(reads[o.Name]) > 0 {
				if err := visit(o); err != nil {
					return err
				}
			}
		}
		out = append(out, s)
		return nil
	}
	for _, s := range all {
		if err := visit(s); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// pinSources are the revisions that the types of all have now, looked up from namespace.
func pinSources(ctx context.Context, cli client.Client, namespace string, all []v1beta1.ClusterPlaneSource) ([]v1beta1.ClusterPlaneSourceDefinition, error) {
	ctx = oamutil.SetNamespaceInCtx(ctx, namespace)
	var out []v1beta1.ClusterPlaneSourceDefinition
	for _, s := range all {
		if slices.ContainsFunc(out, func(d v1beta1.ClusterPlaneSourceDefinition) bool { return d.Type == s.Type }) {
			continue
		}
		resolved, err := appfile.ResolveType(ctx, cli, s.Type, types.TypeSource)
		if err != nil {
			return nil, fmt.Errorf("source type %s: %w", s.Type, err)
		}
		rev, err := oamutil.ResolveSourceRevision(ctx, cli, resolved.Name, nil)
		if err != nil {
			return nil, fmt.Errorf("source type %s: %w", s.Type, err)
		}
		out = append(out, v1beta1.ClusterPlaneSourceDefinition{Type: s.Type, Namespace: rev.Namespace, Revision: rev.Name})
	}
	return out, nil
}

// heldRevision is what the planes of one blueprint revision read of their sources, by plane and source.
type heldRevision struct {
	Revision string                          `json:"revision"`
	Planes   map[string]map[string]heldValue `json:"planes"`
}

// heldValue is what a source gave.
type heldValue struct {
	// Inputs is the hash of what the source was asked with.
	Inputs string      `json:"inputs"`
	ReadAt metav1.Time `json:"readAt"`
	// Fields are those that the plane reads.
	Fields map[string]any `json:"fields"`
}

const (
	heldCurrent  = "current"
	heldPrevious = "previous"
)

// held are the values that one cluster's planes run with, in a Secret beside the cluster: a source may give a credential.
// Those of the blueprint revision before are there too, for a cluster that is put back.
type held struct {
	cli client.Client
	sc  *v1beta1.SpokeCluster
	// secret is nil until a plane with sources needs it.
	secret *corev1.Secret
	now    heldRevision
}

// heldName is the Secret's: a cluster and shared infrastructure may share a name.
func heldName(sc *v1beta1.SpokeCluster) string {
	if clusterrequires.IsShared(sc) {
		return "shared-sources." + sc.Name
	}
	return "cluster-sources." + sc.Name
}

// heldFor is what sc holds for a blueprint revision, still to be opened.
func (r *Reconciler) heldFor(sc *v1beta1.SpokeCluster, revision string) *held {
	return &held{cli: r.Client, sc: sc, now: heldRevision{Revision: revision}}
}

// open reads it, once.
func (h *held) open(ctx context.Context, reader client.Reader) error {
	if h.secret != nil {
		return nil
	}
	sc, secret := h.sc, &corev1.Secret{}
	err := reader.Get(pkgmulticluster.WithCluster(ctx, pkgmulticluster.Local), client.ObjectKey{Namespace: sc.Namespace, Name: heldName(sc)}, secret)
	switch {
	case apierrors.IsNotFound(err):
		secret = &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: sc.Namespace, Name: heldName(sc),
			OwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(self(sc), v1beta1.SchemeGroupVersion.WithKind(kindOf(sc)))}}}
	case err != nil:
		return err
	case !metav1.IsControlledBy(secret, self(sc)):
		return fmt.Errorf("secret %s is not the one for this %s: delete it", secret.Name, kindOf(sc))
	}
	for _, key := range []string{heldCurrent, heldPrevious} {
		var at heldRevision
		if raw := secret.Data[key]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &at); err != nil {
				return fmt.Errorf("secret %s: %w", secret.Name, err)
			}
		}
		if at.Revision == h.now.Revision {
			h.now = at
			break
		}
	}
	if h.now.Planes == nil {
		h.now.Planes = map[string]map[string]heldValue{}
	}
	h.secret = secret
	return nil
}

func kindOf(sc *v1beta1.SpokeCluster) string {
	if clusterrequires.IsShared(sc) {
		return v1beta1.SharedInfrastructureKind
	}
	return "SpokeCluster"
}

// keep writes what a plane is about to be set up with.
func (h *held) keep(ctx context.Context, plane string, values map[string]heldValue) error {
	if reflect.DeepEqual(h.now.Planes[plane], values) {
		return nil
	}
	h.now.Planes[plane] = values
	raw, err := json.Marshal(h.now)
	if err != nil {
		return err
	}
	var current heldRevision
	if was := h.secret.Data[heldCurrent]; len(was) > 0 {
		if err := json.Unmarshal(was, &current); err != nil {
			return err
		}
	}
	if h.secret.Data == nil {
		h.secret.Data = map[string][]byte{}
	}
	if current.Revision != "" && current.Revision != h.now.Revision {
		h.secret.Data[heldPrevious] = h.secret.Data[heldCurrent]
	}
	h.secret.Data[heldCurrent] = raw
	ctx = pkgmulticluster.WithCluster(ctx, pkgmulticluster.Local)
	if h.secret.ResourceVersion == "" {
		return h.cli.Create(ctx, h.secret)
	}
	return h.cli.Update(ctx, h.secret)
}

// forget deletes what sc held, once it follows no blueprint.
func (r *Reconciler) forget(ctx context.Context, sc *v1beta1.SpokeCluster) error {
	h := r.heldFor(sc, "")
	if err := h.open(ctx, r.uncached()); err != nil || h.secret.ResourceVersion == "" {
		return err
	}
	return client.IgnoreNotFound(r.Client.Delete(pkgmulticluster.WithCluster(ctx, pkgmulticluster.Local), h.secret))
}

// sourced is what a plane's sources give a cluster.
type sourced struct {
	// values are by source, then as nested as the fields read.
	values map[string]any
	// secret are the strings among them that their definitions mark sensitive.
	secret []string
	status []v1beta1.SpokeClusterPlaneSource
}

// readSources works out what each of the plane's sources gives. A cluster keeps what it read when it moved to its blueprint
// revision, unless the source is updated automatically or is now asked something else. vars are what the properties may read.
func (r *Reconciler) readSources(ctx context.Context, h *held, plane string, rev *v1beta1.ClusterPlaneRevision, components []common.ApplicationComponent, vars map[string]any, cluster string) (sourced, error) {
	out := sourced{values: map[string]any{}}
	spec := rev.Spec.Plane
	if len(spec.Sources) == 0 {
		return out, nil
	}
	if err := h.open(ctx, r.uncached()); err != nil {
		return out, err
	}
	defs, err := r.sourceDefinitions(ctx, rev.Spec.SourceDefinitions)
	if err != nil {
		return out, err
	}
	reads, err := sourceReads([]any{components, spec.Sources})
	if err != nil {
		return out, err
	}
	ordered, err := sourcesInOrder(spec.Sources)
	if err != nil {
		return out, err
	}
	scope := maps.Clone(vars)
	scope["source"] = out.values
	keep := map[string]heldValue{}
	for _, s := range ordered {
		fields := slices.Compact(slices.Sorted(slices.Values(reads[s.Name])))
		if len(fields) == 0 {
			continue
		}
		props := map[string]any{}
		if s.Properties != nil && len(s.Properties.Raw) > 0 {
			if err := json.Unmarshal(s.Properties.Raw, &props); err != nil {
				return out, fmt.Errorf("source %s: %w", s.Name, err)
			}
		}
		if props, err = tenancy.ResolvePlane(props, scope); err != nil {
			return out, fmt.Errorf("source %s: %w", s.Name, err)
		}
		if holdsExpression(props) {
			return out, fmt.Errorf("source %s: its properties can only have $(context...), $(parameter...) and $(source...) in them", s.Name)
		}
		def := defs[s.Type]
		was, has := h.now.Planes[plane][s.Name]
		inputs := tenancy.SpecHash([]any{s.Type, rev.Spec.SourceDefinitions, props})
		has = has && was.Inputs == inputs && !slices.ContainsFunc(fields, func(f string) bool { _, ok := was.Fields[f]; return !ok })

		live, readErr := r.readSource(ctx, s, def, props, fields, plane, spec.Namespace, rev.Namespace, cluster, !has)
		status := v1beta1.SpokeClusterPlaneSource{Name: s.Name}
		use := was
		switch {
		case !has && readErr != nil:
			return out, fmt.Errorf("source %s: %w", s.Name, readErr)
		case !has, readErr == nil && s.AutoUpdate && !sameFields(was.Fields, live):
			use = heldValue{Inputs: inputs, ReadAt: metav1.Now().Rfc3339Copy(), Fields: live}
		case readErr != nil:
			status.Message = readErr.Error()
		default:
			status.UpdateAvailable = !sameFields(was.Fields, live)
		}
		status.ReadAt = use.ReadAt.DeepCopy()
		keep[s.Name] = use
		out.status = append(out.status, status)
		masks := map[string]struct{}{}
		for _, path := range sources.ExtractSensitiveOutputPaths(def.Spec.Schematic.CUE.Template) {
			masks[path] = struct{}{}
		}
		value := map[string]any{}
		for _, field := range fields {
			v := use.Fields[field]
			nest(value, strings.Split(field, "."), v)
			out.secret = append(out.secret, sensitiveStrings(field, v, masks)...)
		}
		out.values[s.Name] = value
	}
	slices.SortFunc(out.status, func(a, b v1beta1.SpokeClusterPlaneSource) int { return strings.Compare(a.Name, b.Name) })
	return out, h.keep(ctx, plane, keep)
}

// readSource reads fields of a source. fresh passes over what is cached.
func (r *Reconciler) readSource(ctx context.Context, s v1beta1.ClusterPlaneSource, def *v1beta1.SourceDefinition, props map[string]any, fields []string, plane, namespace, home, cluster string, fresh bool) (map[string]any, error) {
	ctx = renderscope.WithPlacements(renderscope.WithAppNamespace(ctx, home), map[string][]string{cluster: {namespace}})
	ctx = pkgmulticluster.WithCluster(ctx, pkgmulticluster.Local)
	defs := map[string]*v1beta1.SourceDefinition{s.Type: def}
	var cache velaprocess.SourceCacheStore
	if r.SourceCache != nil {
		cache = r.SourceCache(ctx, r.Client, home, defs)
	}
	if fresh {
		// A cluster keeps what it reads now, so it is not to be what was so some minutes ago.
		cache = sources.ReadSince(cache, time.Now())
	}
	engine, err := sources.NewSourceEngine(sources.SourceEngineOptions{
		Surface:    sources.SurfaceComponent,
		Context:    map[string]any{"appName": plane, "appNamespace": home, "namespace": namespace, "cluster": cluster},
		Bindings:   map[string]map[string]any{s.Name: props},
		Types:      map[string]string{s.Name: s.Type},
		Templates:  map[string]string{s.Type: def.Spec.Schematic.CUE.Template},
		Namespaces: map[string]string{s.Type: def.Namespace},
		Store:      cache,
	})
	if err != nil {
		return nil, err
	}
	res, err := engine.Resolve(ctx, map[string]any{"value": fmt.Sprintf("$(source[%q])", s.Name)})
	if err != nil {
		return nil, err
	}
	if at := res.Statuses[s.Name]; at.Stale {
		return nil, cmp.Or(at.Cause, errors.New(at.Message))
	}
	// As it is once kept, so what is read later compares.
	raw, err := json.Marshal(res.Properties)
	if err != nil {
		return nil, err
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		return nil, err
	}
	out := map[string]any{}
	for _, field := range fields {
		v, err := tenancy.ReadPath(got, "value."+field)
		if err != nil {
			return nil, fmt.Errorf("it has no %s", field)
		}
		out[field] = v
	}
	return out, nil
}

// sourceDefinitions reads the revisions a plane was published with, by type.
func (r *Reconciler) sourceDefinitions(ctx context.Context, pins []v1beta1.ClusterPlaneSourceDefinition) (map[string]*v1beta1.SourceDefinition, error) {
	out := map[string]*v1beta1.SourceDefinition{}
	for _, pin := range pins {
		rev := &v1beta1.DefinitionRevision{}
		if err := r.Client.Get(ctx, client.ObjectKey{Namespace: pin.Namespace, Name: pin.Revision}, rev); err != nil {
			return nil, fmt.Errorf("source type %s: %w", pin.Type, err)
		}
		def := rev.Spec.SourceDefinition.DeepCopy()
		if def.Spec.Schematic == nil || def.Spec.Schematic.CUE == nil {
			return nil, fmt.Errorf("source type %s: %s has no template", pin.Type, pin.Revision)
		}
		def.Namespace = pin.Namespace
		out[pin.Type] = def
	}
	return out, nil
}

func sameFields(a, b map[string]any) bool { return reflect.DeepEqual(a, b) }

// nest puts v at path in m. What a field is within comes before it.
func nest(m map[string]any, path []string, v any) {
	for _, part := range path[:len(path)-1] {
		next, ok := m[part].(map[string]any)
		if !ok {
			next = map[string]any{}
			m[part] = next
		}
		m = next
	}
	m[path[len(path)-1]] = v
}

// holdsExpression says whether any string in v has a $( in it.
func holdsExpression(v any) bool {
	switch x := v.(type) {
	case string:
		return strings.Contains(x, "$(")
	case []any:
		return slices.ContainsFunc(x, holdsExpression)
	case map[string]any:
		for k, e := range x {
			if strings.Contains(k, "$(") || holdsExpression(e) {
				return true
			}
		}
	}
	return false
}

// sensitiveStrings are the values in v, which was read at path, that masks cover, as an output would have them.
func sensitiveStrings(path string, v any, masks map[string]struct{}) []string {
	switch x := v.(type) {
	case nil:
		return nil
	case map[string]any:
		var out []string
		for k, e := range x {
			out = append(out, sensitiveStrings(path+"."+k, e, masks)...)
		}
		return out
	case []any:
		var out []string
		for _, e := range x {
			out = append(out, sensitiveStrings(path, e, masks)...)
		}
		return out
	case string:
		if sources.MaskedPath(path, masks) && x != "" {
			return []string{x}
		}
	default:
		if sources.MaskedPath(path, masks) {
			raw, _ := json.Marshal(x)
			return []string{string(raw)}
		}
	}
	return nil
}

// tellingLength is how long a sensitive value is before finding it within an output means that the output gives it away: "eu"
// is in many that do not.
const tellingLength = 8

var errSensitiveOutput = errors.New("it would show a sensitive value of a source, and outputs are kept in status")

// givesAway says whether an output is, or has in it, one of the sensitive values.
func givesAway(output string, secret []string) bool {
	return slices.ContainsFunc(secret, func(s string) bool {
		return output == s || (len(s) >= tellingLength && strings.Contains(output, s))
	})
}
