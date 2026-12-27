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

// Package form is the form a definition's parameters are filled in with, as
// VelaUX and the vela CLI both draw it: where its UI schema comes from
// (Resolve), and which fields it shows, locks and refuses as values change
// (Evaluate). VelaUX's TypeScript keeps its own copy of the rules; the cases
// in testdata/fixtures are the contract both copies run.
package form

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/kubevela/pkg/util/stringtools"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	k8stypes "k8s.io/apimachinery/pkg/types"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/types"
	pschema "github.com/oam-dev/kubevela/pkg/schema"
	"github.com/oam-dev/kubevela/pkg/utils/schema"
)

// ErrNotFound is returned for a definition version that has no schema.
var ErrNotFound = errors.New("no schema for this definition version")

// Definition names the definition whose form to resolve.
type Definition struct {
	// Type is the definition type as its schema ConfigMap is named:
	// component, trait, policy, workflowstep or source.
	Type string
	Name string
	// Namespace is where the definition and its ConfigMaps live.
	Namespace string
	// Version, if set, reads the schema of that definition revision.
	Version string
}

// Resolved is a definition's parameter schema and the form drawn from it.
type Resolved struct {
	// APISchema is the parameter's OpenAPI schema, nil when the definition has none.
	APISchema *openapi3.Schema
	// UISchema is the form: the one the controller generated, or one drawn from
	// APISchema where the controller predates that, patched by the definition's
	// custom UI schema.
	UISchema schema.UISchema
	// OutputSchema is a SourceDefinition's output, nil for other kinds.
	OutputSchema *openapi3.Schema
}

// SchemaConfigMapName is the ConfigMap the controller writes a definition's schemas to.
func SchemaConfigMapName(d Definition) string {
	name := fmt.Sprintf("%s-schema-%s", d.Type, d.Name)
	if d.Version != "" {
		name = fmt.Sprintf("%s-%s", name, d.Version)
	}
	return name
}

// CustomUISchemaConfigMapName is the ConfigMap holding a definition's custom UI schema.
func CustomUISchemaConfigMapName(d Definition) string {
	return fmt.Sprintf("%s-uischema-%s", d.Type, d.Name)
}

// Resolve reads a definition's schemas and its custom UI schema through cli.
// A definition with no schema ConfigMap resolves to an empty Resolved, unless a
// Version was asked for, which is ErrNotFound. A custom UI schema that cannot be
// read or parsed is skipped, leaving the generated form.
func Resolve(ctx context.Context, cli client.Reader, d Definition) (*Resolved, error) {
	var cm corev1.ConfigMap
	if err := cli.Get(ctx, k8stypes.NamespacedName{Namespace: d.Namespace, Name: SchemaConfigMapName(d)}, &cm); err != nil {
		if !apierrors.IsNotFound(err) {
			return nil, err
		}
		if d.Version != "" {
			return nil, ErrNotFound
		}
		return &Resolved{}, nil
	}
	out := &Resolved{}
	if data, ok := cm.Data[types.OpenapiV3JSONSchema]; ok {
		api := &openapi3.Schema{}
		if err := api.UnmarshalJSON([]byte(data)); err != nil {
			return nil, err
		}
		out.APISchema = api
		ui := Generated(cm)
		if ui == nil {
			ui = FromOpenAPI(api)
		}
		out.UISchema = ApplyCustom(ctx, cli, d.Namespace, d.Type, d.Name, ui)
	}
	if data, ok := cm.Data[types.SourceOutputSchema]; ok {
		output := &openapi3.Schema{}
		if err := output.UnmarshalJSON([]byte(data)); err != nil {
			return nil, err
		}
		out.OutputSchema = output
	}
	return out, nil
}

// Generated is the form the controller generated into a schema ConfigMap, or
// nil where the controller predates it.
func Generated(cm corev1.ConfigMap) schema.UISchema {
	data, ok := cm.Data[types.DefaultUISchema]
	if !ok {
		return nil
	}
	var ui schema.UISchema
	if err := json.Unmarshal([]byte(data), &ui); err != nil {
		klog.Warningf("ignoring the generated ui schema in %s/%s: %s", cm.Namespace, cm.Name, err.Error())
		return nil
	}
	return ui
}

// ApplyCustom patches base with the custom UI schema in namespace's
// <kind>-uischema-<name> ConfigMap, as Merge does. kind is a definition type
// or config, for a config template. With no such ConfigMap, or one that cannot
// be read or parsed, base is returned as it is.
func ApplyCustom(ctx context.Context, cli client.Reader, namespace, kind, name string, base schema.UISchema) schema.UISchema {
	var cm corev1.ConfigMap
	key := k8stypes.NamespacedName{Namespace: namespace, Name: CustomUISchemaConfigMapName(Definition{Type: kind, Name: name})}
	if err := cli.Get(ctx, key, &cm); err != nil {
		if !apierrors.IsNotFound(err) {
			klog.Errorf("reading the custom ui schema of %s %s: %s", kind, name, err.Error())
		}
		return base
	}
	data, ok := cm.Data[types.UISchema]
	if !ok {
		return base
	}
	var custom schema.UISchema
	if err := json.Unmarshal([]byte(data), &custom); err != nil {
		klog.Errorf("parsing the custom ui schema of %s %s: %s", kind, name, err.Error())
		return base
	}
	return Merge(base, custom)
}

// Merge patches base with custom, matched by jsonKey: each field custom sets
// replaces base's, and sub-parameters merge the same way. A field custom names
// that base lacks is dropped; with no base at all, custom is the form. The
// result is sorted by Sort. base is changed in place.
func Merge(base, custom schema.UISchema) schema.UISchema {
	byKey := make(map[string]*schema.UIParameter, len(custom))
	for i, c := range custom {
		byKey[c.JSONKey] = custom[i]
	}
	if len(base) == 0 {
		return custom
	}
	for _, b := range base {
		c, ok := byKey[b.JSONKey]
		if !ok {
			continue
		}
		if c.Description != "" {
			b.Description = c.Description
		}
		if c.Label != "" {
			b.Label = c.Label
		}
		if c.SubParameterGroupOption != nil {
			b.SubParameterGroupOption = c.SubParameterGroupOption
		}
		if c.Validate != nil {
			b.Validate = c.Validate
		}
		if c.UIType != "" {
			b.UIType = c.UIType
		}
		if c.Disable != nil {
			b.Disable = c.Disable
		}
		if c.SubParameters != nil {
			b.SubParameters = Merge(b.SubParameters, c.SubParameters)
		}
		if c.Sort != 0 {
			b.Sort = c.Sort
		}
		if c.Additional != nil {
			b.Additional = c.Additional
		}
		if c.Style != nil {
			b.Style = c.Style
		}
		if c.Conditions != nil {
			b.Conditions = c.Conditions
		}
	}
	sort.Slice(base, func(i, j int) bool { return base[i].Sort < base[j].Sort })
	return base
}

// FromOpenAPI draws a form from an OpenAPI schema, for definitions whose
// controller wrote no generated UI schema: required fields first, then by how
// many sub-parameters each has, then by label.
func FromOpenAPI(api *openapi3.Schema) schema.UISchema {
	if api == nil {
		return nil
	}
	var params schema.UISchema
	for key, property := range api.Properties {
		if property.Value != nil {
			params = append(params, fromProperty(key, stringtools.Capitalize(key), property, api.Required))
		}
	}
	sortDefault(params)
	return params
}

// sortDefault orders a drawn form and numbers it from 100: required fields
// first, then fewer sub-parameters first, then by label.
func sortDefault(params schema.UISchema) {
	sort.Slice(params, func(i, j int) bool {
		switch {
		case params[i].Validate.Required && !params[j].Validate.Required:
			return true
		case !params[i].Validate.Required && params[j].Validate.Required:
			return false
		case len(params[i].SubParameters) != len(params[j].SubParameters):
			return len(params[i].SubParameters) < len(params[j].SubParameters)
		default:
			return params[i].Label < params[j].Label
		}
	})
	for i, p := range params {
		p.Sort += uint(i)
	}
}

func fromProperty(key, label string, property *openapi3.SchemaRef, required []string) *schema.UIParameter {
	var p schema.UIParameter
	subType := ""
	if property.Value.Items != nil {
		if property.Value.Items.Value != nil {
			subType = schemaType(property.Value.Items.Value)
		}
		p.SubParameters = FromOpenAPI(property.Value.Items.Value)
	}
	if property.Value.Properties != nil {
		p.SubParameters = FromOpenAPI(property.Value)
	}
	if ap := property.Value.AdditionalProperties; ap.Schema != nil && ap.Schema.Value != nil {
		value := ap.Schema.Value
		p.SubParameters = FromOpenAPI(value)
		enable := true
		p.AdditionalParameter = fromProperty(value.Title, stringtools.Capitalize(value.Title), ap.Schema, value.Required)
		p.Additional = &enable
	}
	p.Validate = &schema.Validate{DefaultValue: property.Value.Default}
	for _, enum := range property.Value.Enum {
		p.Validate.Options = append(p.Validate.Options, schema.Option{Label: optionLabel(enum, property.Value.Default), Value: enum})
	}
	p.JSONKey = key
	p.Description = property.Value.Description
	p.Label = label
	p.UIType = schema.GetDefaultUIType(schemaType(property.Value), len(p.Validate.Options) != 0, subType, len(property.Value.Properties) > 0)
	p.Validate.Max = property.Value.Max
	p.Validate.MaxLength = property.Value.MaxLength
	p.Validate.Min = property.Value.Min
	p.Validate.MinLength = property.Value.MinLength
	p.Validate.Pattern = property.Value.Pattern
	p.Validate.Required = slices.Contains(required, key) && needsInput(property.Value)
	p.Validate.Immutable, _ = property.Value.Extensions[pschema.ExtensionImmutable].(bool)
	p.Sort = 100
	return &p
}

// needsInput reports whether a value must be filled in: always for a scalar or
// list, and for a struct only when some field it requires has no default and
// needs input itself. CUE marks a struct whose fields all default as required.
func needsInput(s *openapi3.Schema) bool {
	if len(s.Properties) == 0 {
		return true
	}
	for _, name := range s.Required {
		field, ok := s.Properties[name]
		if !ok || field.Value == nil {
			return true
		}
		if field.Value.Default == nil && needsInput(field.Value) {
			return true
		}
	}
	return false
}

// schemaType is a schema's first type, or empty for one that sets none, as CUE
// emits for an open value such as `{...}` or `[string]: _`.
func schemaType(s *openapi3.Schema) string {
	if s.Type == nil || len(*s.Type) == 0 {
		return ""
	}
	return (*s.Type)[0]
}

// optionLabel is the label of an enum choice: the choice as written. An empty
// string is a real choice (the storage trait's emptyDir medium, for one), so it
// is labelled rather than left blank.
func optionLabel(value, defaultValue interface{}) string {
	if value != "" {
		return fmt.Sprint(value)
	}
	if defaultValue == "" {
		return "Default"
	}
	return "(empty)"
}
