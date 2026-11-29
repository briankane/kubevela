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

// Package crategen writes random crate trees for tests: lines on and off,
// placement on the crate, its lines and its objects, objects at both levels
// and in hub/, and definitions in CUE and in YAML, drawn from a pool.
package crategen

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/pkg/definition"
)

// Member is a definition a generated crate may ship: its file name stem and
// its legacy CUE.
type Member struct {
	Name, CUE string
}

// Options bound what a tree holds.
type Options struct {
	// MaxLines is the most lines a crate has (at least one).
	MaxLines int
	// MaxDefinitions is the most definitions in a line.
	MaxDefinitions int
	// MaxObjects is the most objects at the crate level and in each line.
	MaxObjects int
}

var (
	apiVersions = []string{"v1", "v1alpha1", "v1beta1", "v1beta2", "v2", "v2alpha1", "v3"}
	placements  = []string{"", "", "hub", "runtime"}
	userKeys    = []string{"custom.definition.oam.dev/ui-hidden", "custom.definition.oam.dev/category", "custom.definition.oam.dev/owner"}
	strangeText = []string{"plain", "with space", "üñíçødé ✓", "line one\nline two", `quote " and backslash \`, "", "{not: cue}", "$(context.name)", "tab\there"}
)

// Write writes a random crate tree named name into dir, and returns the
// files it wrote, relative to dir.
func Write(r *rand.Rand, dir, name string, pool []Member, o Options) ([]string, error) {
	var files []string
	write := func(rel, data string) error {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			return err
		}
		files = append(files, rel)
		return os.WriteFile(p, []byte(data), 0o600)
	}
	crateCUE := fmt.Sprintf("crate: %q\nversion: %q\n", name, version(r))
	if p := pick(r, placements); p != "" {
		crateCUE += fmt.Sprintf("placement: %q\n", p)
	}
	if err := write("_crate.cue", crateCUE); err != nil {
		return nil, err
	}
	if err := objects(r, "auxiliary", name, o.MaxObjects, write); err != nil {
		return nil, err
	}
	lines := 1 + r.Intn(o.MaxLines)
	order := r.Perm(len(apiVersions))[:min(lines, len(apiVersions))]
	sort.Ints(order)
	for _, i := range order {
		v := apiVersions[i]
		vcue := fmt.Sprintf("apiVersion: %q\n", v)
		if r.Intn(4) == 0 {
			vcue += "enabled: false\n"
		}
		if p := pick(r, placements); p != "" {
			vcue += fmt.Sprintf("placement: %q\n", p)
		}
		if err := write(v+"/_version.cue", vcue); err != nil {
			return nil, err
		}
		if err := objects(r, v+"/auxiliary", name+"-"+v, o.MaxObjects, write); err != nil {
			return nil, err
		}
		// A line needs a definition; now and then one has none, which the
		// parser refuses.
		n := 1 + r.Intn(o.MaxDefinitions)
		if r.Intn(12) == 0 {
			n = 0
		}
		for _, j := range r.Perm(len(pool))[:min(n, len(pool))] {
			m := pool[j]
			if r.Intn(3) == 0 {
				y, err := asYAML(r, m)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", m.Name, err)
				}
				if err := write(v+"/definitions/"+m.Name+".yaml", y); err != nil {
					return nil, err
				}
				continue
			}
			if err := write(v+"/definitions/"+m.Name+".cue", m.CUE); err != nil {
				return nil, err
			}
		}
	}
	return files, nil
}

// objects writes up to n objects under dir: some in hub/, some with a
// placement annotation of their own, and now and then a file in a directory
// the parser skips.
func objects(r *rand.Rand, dir, prefix string, n int, write func(string, string) error) error {
	for i := 0; i < r.Intn(n+1); i++ {
		obj := object(r, fmt.Sprintf("%s-o%d", prefix, i))
		bs, err := yaml.Marshal(obj)
		if err != nil {
			return err
		}
		rel := fmt.Sprintf("%s/o%d.yaml", dir, i)
		switch r.Intn(6) {
		case 0:
			rel = fmt.Sprintf("%s/hub/o%d.yaml", dir, i)
		case 1:
			rel = fmt.Sprintf("%s/hub/nested/o%d.yaml", dir, i)
		case 2:
			rel = fmt.Sprintf("%s/skipped/o%d.yaml", dir, i)
		}
		if err := write(rel, string(bs)); err != nil {
			return err
		}
	}
	return nil
}

// object is a random object of a kind a crate commonly ships, with strange
// values in its data.
func object(r *rand.Rand, name string) map[string]any {
	meta := map[string]any{"name": name}
	if r.Intn(4) == 0 {
		meta["annotations"] = map[string]any{"resource.oam.dev/placement": pick(r, []string{"hub", "runtime"})}
	}
	if r.Intn(3) == 0 {
		meta["labels"] = map[string]any{"app.kubernetes.io/part-of": name}
	}
	switch r.Intn(4) {
	case 0:
		return map[string]any{"apiVersion": "v1", "kind": "ServiceAccount", "metadata": withNamespace(meta)}
	case 1:
		return map[string]any{"apiVersion": "rbac.authorization.k8s.io/v1", "kind": "ClusterRole", "metadata": meta,
			"rules": []any{map[string]any{"apiGroups": []any{""}, "resources": []any{"configmaps"}, "verbs": []any{"get", "list"}}}}
	case 2:
		return map[string]any{"apiVersion": "v1", "kind": "Secret", "metadata": withNamespace(meta), "type": "Opaque",
			"stringData": map[string]any{"token": pick(r, strangeText)}}
	}
	data := map[string]any{}
	for i := 0; i < 1+r.Intn(4); i++ {
		data[fmt.Sprintf("k%d", i)] = pick(r, strangeText)
	}
	return map[string]any{"apiVersion": "v1", "kind": "ConfigMap", "metadata": withNamespace(meta), "data": data}
}

func withNamespace(meta map[string]any) map[string]any {
	meta["namespace"] = "vela-system"
	return meta
}

// asYAML is m as the legacy X-Definition YAML it renders to, with user
// metadata added now and then.
func asYAML(r *rand.Rand, m Member) (string, error) {
	def := definition.Definition{}
	if err := def.FromCUEString(m.CUE, nil); err != nil {
		return "", err
	}
	if r.Intn(2) == 0 {
		labels := def.GetLabels()
		if labels == nil {
			labels = map[string]string{}
		}
		labels[pick(r, userKeys)] = "true"
		def.SetLabels(labels)
	}
	if r.Intn(2) == 0 {
		ann := def.GetAnnotations()
		if ann == nil {
			ann = map[string]string{}
		}
		ann[pick(r, userKeys)] = strings.ReplaceAll(pick(r, strangeText), "\n", " ")
		def.SetAnnotations(ann)
	}
	bs, err := yaml.Marshal(def.Object)
	return string(bs), err
}

func version(r *rand.Rand) string {
	v := fmt.Sprintf("%d.%d.%d", r.Intn(3), r.Intn(20), r.Intn(20))
	if r.Intn(4) == 0 {
		v += pick(r, []string{"-rc.1", "-alpha", "-beta.2+build.7"})
	}
	return v
}

func pick[T any](r *rand.Rand, xs []T) T { return xs[r.Intn(len(xs))] }
