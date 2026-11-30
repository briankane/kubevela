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

package addon

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velatypes "github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// definitionKinds are the kinds of definition an addon or a crate installs.
var definitionKinds = []string{v1beta1.ComponentDefinitionKind, v1beta1.TraitDefinitionKind, v1beta1.PolicyDefinitionKind,
	v1beta1.WorkflowStepDefinitionKind, "SourceDefinition"}

// KeepCrateLinesInUse records on pkg's plan each crate line the plan leaves
// out that stays installed, deprecated, because an Application uses one of
// its definitions. The crate Application collects a line it no longer
// renders, so a line is kept by rendering it; once nothing uses it, it is
// left out and collected.
func KeepCrateLinesInUse(ctx context.Context, cli client.Client, pkg *InstallPackage) error {
	plan := pkg.Plan
	if plan == nil {
		return nil
	}
	var names []string
	for _, c := range pkg.InlineCrates {
		names = append(names, c.Name)
	}
	for _, imp := range pkg.Imports {
		if imp.Enabled {
			names = append(names, imp.Crate)
		}
	}
	var users map[string][]types.NamespacedName
	for _, name := range names {
		if cp, ok := plan.Crates[name]; ok {
			cp.Deprecated = nil
			plan.Crates[name] = cp
		}
		lines, _ := plan.CrateSelection(name)
		for _, line := range sortedKeys(lines) {
			if lines[line] {
				continue
			}
			defs, err := lineDefinitions(ctx, cli, name, line)
			if err != nil {
				return err
			}
			if len(defs) == 0 {
				continue
			}
			if users == nil {
				if users, err = definitionUsers(ctx, cli); err != nil {
					return err
				}
			}
			by, used := pkg.Name+"@"+pkg.Version, false
			for _, d := range defs {
				used = used || len(users[d.GetKind()+"/"+d.GetName()]) > 0
				if first := d.GetAnnotations()[oam.AnnotationAddonDeprecatedBy]; first != "" {
					by = first
				}
			}
			if !used {
				continue
			}
			cp := plan.Crates[name]
			if cp.Deprecated == nil {
				cp.Deprecated = map[string]string{}
			}
			cp.Deprecated[line] = by
			if plan.Crates == nil {
				plan.Crates = map[string]CratePlan{}
			}
			plan.Crates[name] = cp
		}
	}
	return nil
}

// lineDefinitions are the installed definitions of one crate line, in any
// namespace.
func lineDefinitions(ctx context.Context, cli client.Client, crateName, line string) ([]unstructured.Unstructured, error) {
	var out []unstructured.Unstructured
	for _, kind := range definitionKinds {
		list := &unstructured.UnstructuredList{}
		list.SetGroupVersionKind(v1beta1.SchemeGroupVersion.WithKind(kind + "List"))
		err := cli.List(ctx, list, client.MatchingLabels{velatypes.LabelDefinitionCrate: crateName, velatypes.LabelDefinitionCrateAPIVersion: line})
		if meta.IsNoMatchError(err) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("list the %ss of crate %s line %s: %w", kind, crateName, line, err)
		}
		for _, d := range list.Items {
			d.SetKind(kind)
			out = append(out, d)
		}
	}
	return out, nil
}
