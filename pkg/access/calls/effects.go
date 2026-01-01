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

package calls

import (
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
)

func effect(e string, fns ...string) map[string]string {
	out := map[string]string{}
	for _, f := range fns {
		out[f] = e
	}
	return out
}

func merged(ms ...map[string]string) map[string]string {
	out := map[string]string{}
	for _, m := range ms {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

var (
	pureWorkflow = effect(cuexruntime.EffectNone, "#Break", "#ConditionalWait", "#DoVar", "#Fail", "#Message", "#Suspend",
		"#Log", "#ConvertString", "#Truncate", "#PatchK8sObject", "#DateToTimestamp", "#TimestampToDate")
	queryReads = merged(effect(cuexruntime.EffectRead, "#Read", "#GetApplicationTree", "#CollectLogsInPod", "#CollectServices",
		"#CollectServiceEndpoints"), effect(cuexruntime.EffectList, "#List", "#ListResourcesInApp", "#SearchEvents"))
)

// BuiltinEffects are what the built-in packages' functions do, declared here because their CUE lives in several
// modules; a function not listed keeps what its package says, which is write when it says nothing.
var BuiltinEffects = map[string]map[string]string{
	"vela/base64":     effect(cuexruntime.EffectNone, "#Encode", "#Decode"),
	"vela/cue":        effect(cuexruntime.EffectNone, "#StrategyUnify"),
	"vela/time":       effect(cuexruntime.EffectNone, "#DateToTimestamp", "#TimestampToDate"),
	"vela/util":       pureWorkflow,
	"vela/builtin":    pureWorkflow,
	"vela/kube":       merged(effect(cuexruntime.EffectRead, "#Get", "#Read"), effect(cuexruntime.EffectList, "#List")),
	"vela/config":     merged(effect(cuexruntime.EffectRead, "#ReadConfig"), effect(cuexruntime.EffectList, "#ListConfig")),
	"vela/velaconfig": effect(cuexruntime.EffectRead, "#Read"),
	"vela/semver":     effect(cuexruntime.EffectNone, "#Highest", "#Satisfies"),
	"vela/registry": merged(effect(cuexruntime.EffectRead, "#ReadFile", "#Digest", "#PathCommit"),
		effect(cuexruntime.EffectList, "#ChartVersions", "#Tags", "#Refs", "#CrateVersions", "#AddonVersions")),
	"vela/application": merged(effect(cuexruntime.EffectRead, "#Get"), effect(cuexruntime.EffectList, "#List", "#Revisions")),
	"vela/cluster":     merged(effect(cuexruntime.EffectRead, "#Get"), effect(cuexruntime.EffectList, "#List")),
	"vela/platform": merged(effect(cuexruntime.EffectRead, "#Info", "#Definition", "#Addon"),
		effect(cuexruntime.EffectList, "#Definitions", "#Addons", "#Crates")),
	// What a composition does within its own component; the type of a part it asks for is checked as it is found.
	"vela/composition": effect(cuexruntime.EffectNone, "#Diff", "#Record", "#Forget", "#Claim", "#Component", "#Wait"),
	"vela/terraform":   effect(cuexruntime.EffectRead, "#GetConnectionStatus"),
	"vela/metrics":     effect(cuexruntime.EffectRead, "#PromCheck"),
	"vela/multicluster": merged(effect(cuexruntime.EffectRead, "#GetPlacementsFromTopologyPolicies", "#ComponentPlacements"),
		effect(cuexruntime.EffectList, "#ListClusters")),
	// What it starts, moves, scales and replaces are writes, whether or not the function then waits.
	"vela/fleet": merged(effect(cuexruntime.EffectRead, "#GetCluster", "#ClusterData", "#GetBlueprint", "#CurrentRollout", "#WaitClusters", "#GetRollout", "#WaitRollout",
		"#GetPool", "#WaitPool"), effect(cuexruntime.EffectList, "#ListClusters", "#ListPools")),
	"vela/oam": effect(cuexruntime.EffectRead, "#LoadComponets", "#LoadComponetsInOrder", "#LoadPolicies", "#RenderComponent"),
	// Renders read a chart, an addon or a crate and write nothing.
	"vela/helm":   effect(cuexruntime.EffectRead, "#Render"),
	"vela/addon":  effect(cuexruntime.EffectRead, "#Render"),
	"vela/crate":  effect(cuexruntime.EffectRead, "#Render"),
	"vela/access": effect(cuexruntime.EffectRead, "#Cluster", "#Application", "#OperationTemplate"),
	"vela/ql":     queryReads,
	"vela/query":  queryReads,
	"vela/op": merged(pureWorkflow, effect(cuexruntime.EffectRead, "#Read", "#ReadConfig", "#GetConnectionStatus",
		"#GetPlacementsFromTopologyPolicies", "#LoadComponets", "#LoadComponetsInOrder", "#LoadPolicies", "#RenderComponent",
		"#PromCheck"), effect(cuexruntime.EffectList, "#List", "#ListConfig", "#ListClusters")),
}

// declared is fn with the effect BuiltinEffects gives it in path.
func declared(path string, fn cuexruntime.Function) cuexruntime.Function {
	if e, ok := BuiltinEffects[path][fn.Name]; ok {
		fn.Effect = e
	}
	if g := builtinGroup(path, fn.Name); g != "" {
		fn.Groups = []string{g}
	}
	return fn
}

// groupsByFunction are what the built-in packages' functions work with, by name, since vela/op repeats the others'.
var groupsByFunction = map[string]string{
	"#Get": "objects", "#Read": "objects", "#List": "objects", "#Apply": "objects", "#ApplyInParallel": "objects", "#Patch": "objects", "#Delete": "objects", "#WriteSecret": "objects",
	"#ReadConfig": "configs", "#ListConfig": "configs", "#CreateConfig": "configs", "#DeleteConfig": "configs",
	"#Do": "network", "#HTTPDo": "network", "#SendEmail": "notifications",
	"#ApplyComponent": "applications", "#RenderComponent": "applications", "#LoadComponets": "applications", "#LoadComponetsInOrder": "applications",
	"#LoadPolicies": "applications", "#PatchApplication": "applications", "#GetApplicationTree": "applications", "#ListResourcesInApp": "applications",
	"#CollectServices": "applications", "#CollectServiceEndpoints": "applications",
	"#CollectLogsInPod": "observability", "#SearchEvents": "observability", "#PromCheck": "observability",
	"#Deploy": "clusters", "#ListClusters": "clusters", "#GetPlacementsFromTopologyPolicies": "clusters", "#MakePlacementDecisions": "clusters",
	"#PlaceComponents": "clusters", "#ComponentPlacements": "clusters",
	"#GetConnectionStatus": "terraform", "#LoadTerraformComponents": "terraform",
	"#Render": "registries", "#ReadFile": "registries",
	"#Dispatch": "operations", "#ControlWorkflow": "operations", "#WriteStatus": "operations", "#MigrateComponent": "operations", "#RemoveTarget": "operations", "#UpgradeTarget": "operations",
	"#Cluster": "operations", "#Application": "operations", "#OperationTemplate": "operations",
}

// builtinGroup is the group of a built-in function, or "" for one that reaches nothing.
func builtinGroup(path, name string) string {
	if g, ok := groupsByPackage[path]; ok {
		return g
	}
	return groupsByFunction[name]
}
