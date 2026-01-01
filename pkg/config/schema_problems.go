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
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// SchemaProblems says what is wrong with each property a template's schema refuses, naming it and never its value,
// which a SchemaError prints whole.
func SchemaProblems(err error) error {
	var all openapi3.MultiError
	if !errors.As(err, &all) {
		all = openapi3.MultiError{err}
	}
	var out []string
	for _, e := range all {
		var s *openapi3.SchemaError
		switch {
		case !errors.As(e, &s):
			out = append(out, "they do not match its schema")
		case s.SchemaField == "required":
			out = append(out, s.Reason)
		default:
			out = append(out, fmt.Sprintf("/%s: %s", strings.Join(s.JSONPointer(), "/"), s.Reason))
		}
	}
	return errors.New(strings.Join(out, "; "))
}

// CheckProperties says what is wrong with properties, by the schema of their template. One that has a default may be left out,
// though a schema made from CUE requires it.
func CheckProperties(schema *openapi3.Schema, properties map[string]any) error {
	b, err := json.Marshal(properties)
	if err != nil {
		return err
	}
	// The check fills in the defaults.
	filled := map[string]any{}
	if err := json.Unmarshal(b, &filled); err != nil {
		return err
	}
	if filled == nil {
		filled = map[string]any{}
	}
	if err := schema.VisitJSON(filled, openapi3.MultiErrors(), openapi3.VisitAsRequest(), openapi3.DefaultsSet(func() {})); err != nil {
		return SchemaProblems(err)
	}
	return nil
}
