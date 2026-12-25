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
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/kubevela/pkg/cel/template"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/appfile"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/sources"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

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
	readers := []any{spec.Components, spec.Policies, spec.Workflow}
	read, err := sourceReads(readers)
	if err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(read)) {
		if _, ok := depends[name]; !ok {
			return fmt.Errorf("$(source.%s) is read, but the plane has no source %s", name, name)
		}
	}
	raw, err := json.Marshal([]any{spec.Sources, readers})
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

// sourceState is how the Application last read a source.
func sourceState(all []common.ApplicationSourceStatus, name string) v1beta1.SpokeClusterPlaneSource {
	out := v1beta1.SpokeClusterPlaneSource{Name: name}
	i := slices.IndexFunc(all, func(s common.ApplicationSourceStatus) bool { return s.Name == name })
	if i < 0 {
		return out
	}
	out.UpdateAvailable = all[i].UpdateAvailable
	if all[i].Phase == "Failed" || all[i].Phase == "Stale" {
		out.Message = cmp.Or(all[i].Message, "it could not be read")
	}
	for _, r := range all[i].Resolutions {
		if out.Message != "" && r.Message != "" {
			out.Message = r.Message
		}
	}
	out.Message = plainly(out.Message)
	return out
}

// applicationSources are the plane's as its Application has them: each type at the revision it was published with.
func applicationSources(rev *v1beta1.ClusterPlaneRevision, vars map[string]any) ([]v1beta1.ApplicationSource, error) {
	ordered, err := sourcesInOrder(rev.Spec.Plane.Sources)
	if err != nil {
		return nil, err
	}
	var out []v1beta1.ApplicationSource
	for _, s := range ordered {
		at := v1beta1.ApplicationSource{Name: s.Name, Type: s.Type, AutoUpdate: ptr.To(s.AutoUpdate)}
		for _, pin := range rev.Spec.SourceDefinitions {
			if _, version, ok := strings.Cut(pin.Revision, s.Type+"-"); ok && pin.Type == s.Type && !strings.ContainsAny(s.Type, "@/") {
				at.Type = s.Type + "@" + version
			}
		}
		if at.Properties, err = fillIn(s.Properties, vars); err != nil {
			return nil, fmt.Errorf("source %s: %w", s.Name, err)
		}
		out = append(out, at)
	}
	return out, nil
}

// fillIn is a copy of v with its $(context...) and $(parameter...) worked out. Its $(source...) stays, for the Application.
func fillIn[T any](v T, vars map[string]any) (T, error) {
	paths, err := tenancy.Expressions(v)
	if err != nil {
		return v, err
	}
	for _, path := range paths {
		if strings.HasPrefix(path, "source.") {
			continue
		}
		if value, err := tenancy.ReadPath(vars, path); err == nil && holdsExpression(value) {
			return v, fmt.Errorf("$(%s) is itself an expression", path)
		}
	}
	if v, err = tenancy.ResolvePlaneBeforeSources(v, vars); err != nil {
		return v, err
	}
	return readsAsCEL(v)
}

var sourceRead = regexp.MustCompile(`\$\(source\.([A-Za-z0-9_.-]+)\)`)

// readsAsCEL is a copy of v with its $(source...) as the Application reads them: a field with a hyphen needs brackets there.
func readsAsCEL[T any](v T) (T, error) {
	var out T
	raw, err := json.Marshal(v)
	if err != nil {
		return out, err
	}
	raw = sourceRead.ReplaceAllFunc(raw, func(found []byte) []byte {
		path := string(sourceRead.FindSubmatch(found)[1])
		expr := template.Reference{Root: "source", Path: strings.Split(path, ".")}.String()
		quoted, _ := json.Marshal("$(" + expr + ")")
		return quoted[1 : len(quoted)-1]
	})
	return out, json.Unmarshal(raw, &out)
}

// sensitiveReaders are the components that read a field their source's definition marks sensitive.
func (r *Reconciler) sensitiveReaders(ctx context.Context, rev *v1beta1.ClusterPlaneRevision, components []common.ApplicationComponent) (map[string]bool, error) {
	if len(rev.Spec.Plane.Sources) == 0 || len(rev.Spec.Plane.Outputs) == 0 {
		return nil, nil
	}
	masks := map[string][]string{}
	for _, pin := range rev.Spec.SourceDefinitions {
		def := &v1beta1.DefinitionRevision{}
		if err := r.Client.Get(ctx, client.ObjectKey{Namespace: pin.Namespace, Name: pin.Revision}, def); err != nil {
			return nil, fmt.Errorf("source type %s: %w", pin.Type, err)
		}
		if at := def.Spec.SourceDefinition.Spec.Schematic; at != nil && at.CUE != nil {
			masks[pin.Type] = sources.ExtractSensitiveOutputPaths(at.CUE.Template)
		}
	}
	types := map[string]string{}
	for _, s := range rev.Spec.Plane.Sources {
		types[s.Name] = s.Type
	}
	out := map[string]bool{}
	for _, c := range components {
		reads, err := sourceReads(c)
		if err != nil {
			return nil, err
		}
		for name, fields := range reads {
			for _, f := range fields {
				for _, mask := range masks[types[name]] {
					out[c.Name] = out[c.Name] || f == mask || strings.HasPrefix(f, mask+".") || strings.HasPrefix(mask, f+".")
				}
			}
		}
	}
	return out, nil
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
