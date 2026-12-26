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

package apptrigger

import (
	"bytes"
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation/field"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// Resolution is a trigger's source properties with their expressions answered,
// or why they are not answered yet.
type Resolution struct {
	// For is the properties as written that this resolution answers.
	For []byte
	// Properties are the answered properties; nil while Waiting.
	Properties *runtime.RawExtension
	// Waiting says what the trigger waits on before it runs.
	Waiting string
}

// Resolutions are the resolutions of an Application's triggers, by name. A
// trigger with none runs on its properties as written.
type Resolutions map[string]Resolution

// current is the resolution of at's properties as they are written now.
func (r Resolutions) current(at v1beta1.ApplicationTrigger) (Resolution, bool) {
	res, ok := r[at.Name]
	if !ok {
		return Resolution{}, false
	}
	if !bytes.Equal(res.For, rawOf(at.Source.Properties)) {
		return Resolution{Waiting: "waiting for its properties to resolve"}, true
	}
	return res, true
}

func rawOf(raw *runtime.RawExtension) []byte {
	if raw == nil {
		return nil
	}
	return raw.Raw
}

// ValidateSourceReads checks what each trigger's source properties read: no
// `triggers`, and no source that, through the sources it reads in turn, reads
// a trigger that reads it back, since each would wait on the other forever.
func ValidateSourceReads(app *v1beta1.Application, readsIn ReadsIn) field.ErrorList {
	var errs field.ErrorList
	for _, f := range sourceReadFaults(app, readsIn) {
		p := field.NewPath("spec", "triggers").Index(f.index).Child("source", "properties")
		errs = append(errs, field.Invalid(p, f.value, f.msg))
	}
	return errs
}

// RefusedSourceReads is ValidateSourceReads by trigger name, for a trigger
// stored without admission.
func RefusedSourceReads(app *v1beta1.Application, readsIn ReadsIn) map[string]string {
	out := map[string]string{}
	for _, f := range sourceReadFaults(app, readsIn) {
		out[app.Spec.Triggers[f.index].Name] = f.msg
	}
	return out
}

type sourceReadFault struct {
	index      int
	value, msg string
}

func sourceReadFaults(app *v1beta1.Application, readsIn ReadsIn) []sourceReadFault {
	sourceProps := map[string]*runtime.RawExtension{}
	for _, src := range app.Spec.Sources {
		sourceProps[src.Name] = src.Properties
	}
	names := func(root string, raw *runtime.RawExtension) []string {
		reads, err := readsIn(root, raw)
		if err != nil {
			return nil
		}
		var out []string
		for _, p := range reads {
			if len(p) > 0 {
				out = append(out, p[0])
			}
		}
		return out
	}
	// waitsOn is each trigger's triggers, by what the sources its properties
	// read, and the sources those read, read of `triggers`.
	waitsOn := map[string][]string{}
	for _, at := range app.Spec.Triggers {
		seen := map[string]bool{}
		queue := names("source", at.Source.Properties)
		for len(queue) > 0 {
			s := queue[0]
			queue = queue[1:]
			if seen[s] {
				continue
			}
			seen[s] = true
			queue = append(queue, names("source", sourceProps[s])...)
			waitsOn[at.Name] = append(waitsOn[at.Name], names("triggers", sourceProps[s])...)
		}
	}
	var out []sourceReadFault
	for i, at := range app.Spec.Triggers {
		if reads := names("triggers", at.Source.Properties); len(reads) > 0 {
			out = append(out, sourceReadFault{i, "triggers." + reads[0],
				"a trigger's properties are resolved before it runs, so they cannot read triggers"})
			continue
		}
		if loop := loopFrom(at.Name, waitsOn); loop != nil {
			out = append(out, sourceReadFault{i, at.Name, fmt.Sprintf(
				"trigger %s reads a source that waits on it (%s), so neither would ever resolve",
				at.Name, strings.Join(loop, " -> "))})
		}
	}
	return out
}

// loopFrom is a path of triggers from start back to itself, nil if none.
func loopFrom(start string, waitsOn map[string][]string) []string {
	seen := map[string]bool{}
	var walk func(at string, path []string) []string
	walk = func(at string, path []string) []string {
		for _, next := range waitsOn[at] {
			step := append(append([]string(nil), path...), next)
			if next == start {
				return step
			}
			if seen[next] {
				continue
			}
			seen[next] = true
			if loop := walk(next, step); loop != nil {
				return loop
			}
		}
		return nil
	}
	return walk(start, []string{start})
}
