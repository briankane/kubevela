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

package crate

import (
	"bytes"
	"encoding/json"
	"fmt"

	"k8s.io/apimachinery/pkg/util/validation"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	defv2 "github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
	"github.com/oam-dev/kubevela/pkg/workflow/step"
)

// TemplateDocument is an OperationTemplate or ApplicationTemplate member:
// its name, which it installs under as <crate>-<apiVersion>-<name> as a
// definition does, its metadata, and its spec as the kind has it.
type TemplateDocument struct {
	Name        string            `json:"name"`
	Labels      map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
	Spec        json.RawMessage   `json:"spec"`
}

// templateKinds are the kinds a template member is, by the line key it is
// listed under, and how to read its spec.
var templateKinds = []struct {
	key, kind, apiVersion string
	refs                  func(spec json.RawMessage) ([]definitionRef, error)
}{
	{"operationTemplates", "OperationTemplate", v2alpha1.SchemeGroupVersion.String(), operationTemplateRefs},
	{"applicationTemplates", "ApplicationTemplate", v1alpha1.SchemeGroupVersion.String(), applicationTemplateRefs},
}

// templateRefs are the definitions one template names, and where it is.
type templateRefs struct {
	where string
	refs  []definitionRef
}

// definitionRef is a definition a template names, by the type a
// definition of its kind has in its header: workflow-step, component.
type definitionRef struct {
	typ, name string
}

// strictly decodes data into out, refusing a field out does not have: a
// misspelt field would otherwise be dropped on the way to the cluster.
func strictly(data json.RawMessage, out any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(out)
}

func operationTemplateRefs(data json.RawMessage) ([]definitionRef, error) {
	var spec v2alpha1.OperationTemplateSpec
	if err := strictly(data, &spec); err != nil {
		return nil, err
	}
	if len(spec.Workflow.Steps) == 0 {
		return nil, fmt.Errorf("has no workflow steps")
	}
	var refs []definitionRef
	for _, s := range spec.Workflow.Steps {
		types := []string{s.Type}
		for _, sub := range s.SubSteps {
			types = append(types, sub.Type)
		}
		for _, typ := range types {
			if !step.IsBuiltinWorkflowStepType(typ) {
				refs = append(refs, definitionRef{"workflow-step", typ})
			}
		}
	}
	for _, s := range spec.Sources {
		refs = append(refs, definitionRef{"source", s.Type})
	}
	return refs, nil
}

// headerTypes are a required definition's kind as its header type.
var headerTypes = map[v1alpha1.DefinitionKind]string{
	v1alpha1.DefinitionKindComponent: "component", v1alpha1.DefinitionKindTrait: "trait",
	v1alpha1.DefinitionKindPolicy: "policy", v1alpha1.DefinitionKindWorkflowStep: "workflow-step",
	v1alpha1.DefinitionKindSource: "source", v1alpha1.DefinitionKindTrigger: "trigger",
	v1alpha1.DefinitionKindAction: "action",
}

func applicationTemplateRefs(data json.RawMessage) ([]definitionRef, error) {
	var spec v1alpha1.ApplicationTemplateSpec
	if err := strictly(data, &spec); err != nil {
		return nil, err
	}
	if len(spec.Files) == 0 {
		return nil, fmt.Errorf("has no files")
	}
	var refs []definitionRef
	for _, d := range spec.Requires.Definitions {
		typ, ok := headerTypes[d.Kind]
		if !ok {
			return nil, fmt.Errorf("requires a %q, which is not a kind of definition", d.Kind)
		}
		refs = append(refs, definitionRef{typ, d.Name})
	}
	return refs, nil
}

// templateMember is a template member as the object it installs as, its
// name the member's own, and the definitions it names.
func templateMember(kind, apiVersion string, refsOf func(json.RawMessage) ([]definitionRef, error), t TemplateDocument) (map[string]interface{}, []definitionRef, error) {
	if errs := validation.IsDNS1123Label(t.Name); len(errs) > 0 {
		return nil, nil, fmt.Errorf("name %q: %s", t.Name, errs[0])
	}
	refs, err := refsOf(t.Spec)
	if err != nil {
		return nil, nil, fmt.Errorf("%s %q: %w", kind, t.Name, err)
	}
	var spec map[string]interface{}
	if err := json.Unmarshal(t.Spec, &spec); err != nil {
		return nil, nil, err
	}
	meta := map[string]interface{}{"name": t.Name}
	if len(t.Labels) > 0 {
		meta["labels"] = anyMap(t.Labels)
	}
	if len(t.Annotations) > 0 {
		meta["annotations"] = anyMap(t.Annotations)
	}
	return map[string]interface{}{"apiVersion": apiVersion, "kind": kind, "metadata": meta, "spec": spec}, refs, nil
}

func anyMap(m map[string]string) map[string]interface{} {
	out := make(map[string]interface{}, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// checkCrateRefs refuses a reference to this crate, crate/v<N>/name, that
// names no member of that type on line v<N>: one the crate itself would
// install, so the template could never run. A reference to another crate,
// or to a definition by its own name, is left to the cluster.
func checkCrateRefs(crateName string, lines map[string]Line, where string, refs []definitionRef) error {
	for _, r := range refs {
		c, apiVersion, name, ok := naming.ParseReference(r.name)
		if !ok || c != crateName {
			continue
		}
		line, ok := lines[apiVersion]
		if !ok {
			return fmt.Errorf("%s: names %s, and the crate has no line %s", where, r.name, apiVersion)
		}
		found := false
		for _, d := range line.Definitions {
			if nameOf(d) == name && definitionType(d) == r.typ {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("%s: names %s, and line %s has no %s %s", where, r.name, apiVersion, r.typ, name)
		}
	}
	return nil
}

// definitionType is a line definition's type as its header has it:
// component, workflow-step and so on, for a v2 Definition and a legacy one.
func definitionType(obj map[string]interface{}) string {
	if obj["kind"] == defv2.DefinitionKind {
		spec, _ := obj["spec"].(map[string]interface{})
		header, _ := spec["header"].(map[string]interface{})
		typ, _ := header["type"].(string)
		return typ
	}
	kind, _ := obj["kind"].(string)
	return map[string]string{"ComponentDefinition": "component", "TraitDefinition": "trait",
		"PolicyDefinition": "policy", "WorkflowStepDefinition": "workflow-step",
		"SourceDefinition": "source"}[kind]
}
