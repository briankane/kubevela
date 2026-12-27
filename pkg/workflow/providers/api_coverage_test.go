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

package providers

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"sigs.k8s.io/yaml"
)

// apiCoverage is, for each kind KubeVela installs, the package a template
// reads it through, or why there is none. A new kind needs an entry.
var apiCoverage = map[string]struct {
	pkg     string
	without string
}{
	"Application":         {pkg: "application"},
	"ApplicationRevision": {pkg: "application"},
	"Config":              {pkg: "config"},

	"ResourceTracker": {without: "internal: vela/query reads what an Application deployed"},
	"Package":         {without: "a template imports a Package rather than reading it"},
	"Policy":          {without: "an Application's input, with no state of its own: vela/kube reads it"},
	"Workflow":        {without: "an Application's input, with no state of its own: vela/kube reads it"},

	"ConfigTemplate":              {pkg: "config"},
	"ComponentDefinition":         {pkg: "platform"},
	"DefinitionRevision":          {without: "vela/platform names the latest of each definition"},
	"PolicyDefinition":            {pkg: "platform"},
	"SourceDefinition":            {pkg: "platform"},
	"TraitDefinition":             {pkg: "platform"},
	"WorkflowStepDefinition":      {pkg: "platform"},
	"WorkloadDefinition":          {without: "deprecated"},
	"Definition":                  {without: "not covered yet"},
	"AccessApproval":              {without: "not covered yet"},
	"AccessRole":                  {without: "not covered yet"},
	"AccessSession":               {without: "not covered yet"},
	"ActionDefinition":            {without: "not covered yet"},
	"Project":                     {without: "not covered yet"},
	"Tenant":                      {without: "not covered yet"},
	"TenantBlueprint":             {without: "not covered yet"},
	"ClusterPool":                 {without: "not covered yet"},
	"SharedInfrastructure":        {without: "not covered yet"},
	"ClusterRollout":              {without: "not covered yet"},
	"ClusterRolloutStrategy":      {without: "not covered yet"},
	"ApplicationTemplate":         {without: "not covered yet"},
	"ApplicationTemplateRevision": {without: "not covered yet"},
	"SpokeCluster":                {without: "not covered yet"},
	"ClusterPlane":                {without: "not covered yet"},
	"ClusterPlaneRevision":        {without: "not covered yet"},
	"ClusterBlueprint":            {without: "not covered yet"},
	"ClusterBlueprintRevision":    {without: "not covered yet"},
	"TenantPlane":                 {without: "not covered yet"},
	"TenantPlaneRevision":         {without: "not covered yet"},
	"TenantBlueprintRevision":     {without: "not covered yet"},
	"TriggerDefinition":           {without: "not covered yet"},
	"Component":                   {without: "internal: how a component is dispatched; vela/application reads its health"},
	"Operation":                   {pkg: "operation"},
	"OperationTemplate":           {without: "a step dispatches one with vela/operation rather than reading it"},
}

func TestEveryKindIsCoveredOrExplained(t *testing.T) {
	packages := map[string]bool{}
	for _, p := range WorkflowPackages() {
		packages[p.GetName()] = true
	}
	files, err := filepath.Glob("../../../charts/vela-core/crds/*.yaml")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	installed := map[string]bool{}
	for _, f := range files {
		b, err := os.ReadFile(f) //nolint:gosec
		require.NoError(t, err)
		crd := &apiextensionsv1.CustomResourceDefinition{}
		require.NoError(t, yaml.Unmarshal(b, crd), f)
		kind := crd.Spec.Names.Kind
		installed[kind] = true
		c, ok := apiCoverage[kind]
		require.True(t, ok, "%s: name the package that reads it, or say why none does", kind)
		require.True(t, (c.pkg == "") != (c.without == ""), "%s: a package or a reason, not both", kind)
		if c.pkg != "" {
			require.True(t, packages[c.pkg], "%s: a workflow step cannot import vela/%s", kind, c.pkg)
		}
	}
	for kind := range apiCoverage {
		require.True(t, installed[kind], "%s is no longer installed", kind)
	}
}
