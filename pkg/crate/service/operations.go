/*
Copyright 2021 The KubeVela Authors.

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

package service

import (
	"fmt"
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/crate"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
)

// operationsTier is one tier of a line's OperationTemplates. The webhook
// checks the steps a template uses and the templates it dispatches, so a tier
// installs after the definitions and the operations it names, in whichever
// line of the crate they are.
type operationsTier struct {
	line string
	// nth is the tier's place among its line's, from 1.
	nth     int
	objects []map[string]interface{}
	// definitions are the lines whose definitions it needs, its own included.
	definitions []string
	// operations are the tiers it needs.
	operations []*operationsTier
}

// numbered is base for the first tier of a line, and base-<n> for the nth.
func (t *operationsTier) numbered(base string) string {
	if t.nth == 1 {
		return base
	}
	return fmt.Sprintf("%s-%d", base, t.nth)
}

func (t *operationsTier) name(crateName string) string {
	return t.numbered(crateName + "-" + t.line + "-ops")
}

// component is t in the crate Application, each template carrying its crate
// identity in its metadata only.
func (t *operationsTier) component(crateName, namespace string) map[string]interface{} {
	objects := make([]interface{}, 0, len(t.objects))
	for _, o := range t.objects {
		out := deepCopyMap(o)
		stampMetadata(out, crateName, t.line, namespace)
		objects = append(objects, out)
	}
	return objectsTier(t.name(crateName), objects, "")
}

// plannedOperation is a template on its way to a tier.
type plannedOperation struct {
	line, ref   string
	object      map[string]interface{}
	definitions []string
	dispatches  []*plannedOperation
	// depth is how many templates must install before it, one after another;
	// 0 until it is known.
	depth int
	tier  *operationsTier
}

// operationsTiers arranges the operations of lines, those parsed installs,
// into tiers, each after every tier it needs.
func operationsTiers(parsed *crate.Crate, lines []string) ([]*operationsTier, error) {
	var all []*plannedOperation
	operations, definitions := map[string]*plannedOperation{}, map[string]string{}
	for _, v := range lines {
		line := parsed.Lines[v]
		if len(line.Definitions) == 0 {
			continue
		}
		for _, def := range line.Definitions {
			definitions[installedName(parsed.Name, v, def)] = v
		}
		for _, obj := range line.Operations {
			op := &plannedOperation{line: v, ref: naming.Reference(parsed.Name, v, shortName(obj)), object: obj, definitions: []string{v}}
			all = append(all, op)
			operations[installedName(parsed.Name, v, obj)] = op
		}
	}
	for _, op := range all {
		if err := op.link(operations, definitions); err != nil {
			return nil, fmt.Errorf("render crate %s: operation %s: %w", parsed.Name, op.ref, err)
		}
	}
	for _, op := range all {
		if err := op.settle(nil); err != nil {
			return nil, fmt.Errorf("render crate %s: %w", parsed.Name, err)
		}
	}

	slices.SortStableFunc(all, func(a, b *plannedOperation) int { return a.depth - b.depth })
	var tiers []*operationsTier
	last := map[string]*operationsTier{}
	depth := map[*operationsTier]int{}
	for _, op := range all {
		t := last[op.line]
		if t == nil || depth[t] != op.depth {
			nth := 1
			if t != nil {
				nth = t.nth + 1
			}
			t = &operationsTier{line: op.line, nth: nth}
			tiers = append(tiers, t)
			last[op.line], depth[t] = t, op.depth
		}
		op.tier = t
		t.objects = append(t.objects, op.object)
		for _, v := range op.definitions {
			if !slices.Contains(t.definitions, v) {
				t.definitions = append(t.definitions, v)
			}
		}
		for _, below := range op.dispatches {
			if !slices.Contains(t.operations, below.tier) {
				t.operations = append(t.operations, below.tier)
			}
		}
	}
	return tiers, nil
}

// link finds what of the crate op names: the lines of its step types, and the
// operations it dispatches. The webhook answers for a name that is not here.
func (p *plannedOperation) link(operations map[string]*plannedOperation, definitions map[string]string) error {
	tmpl := &v2alpha1.OperationTemplate{}
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(p.object, tmpl); err != nil {
		return err
	}
	uses := func(typ string) {
		typ, _, _ = strings.Cut(typ, "@")
		if v, ok := definitions[naming.DefinitionNameOf(typ)]; ok && !slices.Contains(p.definitions, v) {
			p.definitions = append(p.definitions, v)
		}
	}
	for _, s := range tmpl.Spec.Workflow.Steps {
		uses(s.Type)
		for _, sub := range s.SubSteps {
			uses(sub.Type)
		}
	}
	for _, s := range tmpl.Spec.Sources {
		uses(s.Type)
	}
	dispatches, err := operation.Dispatches(&tmpl.Spec)
	if err != nil {
		return err
	}
	for _, d := range dispatches {
		if below, ok := operations[naming.DefinitionNameOf(d.Template)]; ok {
			p.dispatches = append(p.dispatches, below)
		}
	}
	return nil
}

// settle works out p's depth, below the operations in above.
func (p *plannedOperation) settle(above []*plannedOperation) error {
	if p.depth > 0 {
		return nil
	}
	if i := slices.Index(above, p); i >= 0 {
		said := "operation " + p.ref
		for n, next := range append(slices.Clone(above[i+1:]), p) {
			if n > 0 {
				said += ", which"
			}
			said += " dispatches " + next.ref
		}
		return fmt.Errorf("%s again, which would never end", said)
	}
	deepest := 0
	for _, below := range p.dispatches {
		if err := below.settle(append(slices.Clone(above), p)); err != nil {
			return err
		}
		deepest = max(deepest, below.depth)
	}
	p.depth = deepest + 1
	return nil
}

func shortName(obj map[string]interface{}) string {
	meta, _ := obj["metadata"].(map[string]interface{})
	name, _ := meta["name"].(string)
	return name
}

func installedName(crateName, line string, obj map[string]interface{}) string {
	return naming.DefinitionName(crateName, line, shortName(obj))
}
