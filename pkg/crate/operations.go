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

package crate

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/util/validation"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// operationsDir is the folder of a line holding its OperationTemplates.
const operationsDir = "operations"

// members are the objects of a line an installer selects by name: its
// definitions and its operations.
func (l Line) members() []map[string]interface{} {
	return append(slices.Clone(l.Definitions), l.Operations...)
}

func isOperationTemplate(obj map[string]interface{}) bool {
	apiVersion, _ := obj["apiVersion"].(string)
	group, _, _ := strings.Cut(apiVersion, "/")
	return obj["kind"] == v2alpha1.OperationTemplateKind && group == v2alpha1.Group
}

func misplacedTemplate(p string) error {
	return fmt.Errorf("%s: an OperationTemplate goes in its line's operations/ folder, such as v1/operations/", p)
}

// readOperationsDir reads the OperationTemplates of every file directly in
// dir, in filename order. Files take the forms auxiliary/ takes. A missing
// dir means the line has no operations.
func readOperationsDir(fsys fs.FS, dir string, warnings *[]string) ([]map[string]interface{}, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read operations dir: %w", err)
	}
	var out []map[string]interface{}
	seen := map[string]bool{}
	for _, entry := range entries {
		p := path.Join(dir, entry.Name())
		if entry.IsDir() {
			notePlacement(warnings, fmt.Sprintf("%s is not read; operations/ does not recurse into sub-folders", p))
			continue
		}
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", p, err)
		}
		decoded, err := decodeAuxiliaryFile(entry.Name(), data)
		if err != nil {
			return nil, fmt.Errorf("decode %s: %w", p, err)
		}
		for _, obj := range decoded {
			if err := checkOperation(obj, p, warnings); err != nil {
				return nil, err
			}
			name := memberName(obj)
			if seen[name] {
				return nil, fmt.Errorf("%s: the line already has an operation %s", p, name)
			}
			seen[name] = true
			out = append(out, obj)
		}
	}
	return out, nil
}

// checkOperation rejects an object of operations/ that is not an
// OperationTemplate a crate can name, naming the file at p.
func checkOperation(obj map[string]interface{}, p string, warnings *[]string) error {
	if !isOperationTemplate(obj) {
		return fmt.Errorf("%s holds a %v; operations/ takes OperationTemplates only", p, obj["kind"])
	}
	name := memberName(obj)
	if name == "" {
		return fmt.Errorf("operation template in %s has an empty metadata.name", p)
	}
	if errs := validation.IsDNS1123Subdomain(name); len(errs) > 0 {
		return fmt.Errorf("operation template in %s has invalid metadata.name %q: %s", p, name, strings.Join(errs, "; "))
	}
	if len(name) > naming.MaxLabelValueLen {
		return fmt.Errorf("operation template in %s has metadata.name %q longer than %d characters; crate references use it as a label value", p, name, naming.MaxLabelValueLen)
	}
	if err := checkObjectPlacement(obj, p); err != nil {
		return err
	}
	if value, marked, _ := objectPlacementValue(obj); marked && value == oam.PlacementRuntime {
		notePlacement(warnings, fmt.Sprintf("%s has placement annotation %q; an operation stays on the hub, so the annotation is ignored", p, value))
	}
	return nil
}
