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
	"vela/registry":   effect(cuexruntime.EffectRead, "#ReadFile"),
	"vela/terraform":  effect(cuexruntime.EffectRead, "#GetConnectionStatus"),
	"vela/metrics":    effect(cuexruntime.EffectRead, "#PromCheck"),
	"vela/multicluster": merged(effect(cuexruntime.EffectRead, "#GetPlacementsFromTopologyPolicies"),
		effect(cuexruntime.EffectList, "#ListClusters")),
	"vela/oam": effect(cuexruntime.EffectRead, "#LoadComponets", "#LoadComponetsInOrder", "#LoadPolicies", "#RenderComponent"),
	// Renders read a chart, an addon or a crate and write nothing.
	"vela/helm":  effect(cuexruntime.EffectRead, "#Render"),
	"vela/addon": effect(cuexruntime.EffectRead, "#Render"),
	"vela/crate": effect(cuexruntime.EffectRead, "#Render"),
	"vela/ql":    queryReads,
	"vela/query": queryReads,
	"vela/op": merged(pureWorkflow, effect(cuexruntime.EffectRead, "#Read", "#ReadConfig", "#GetConnectionStatus",
		"#GetPlacementsFromTopologyPolicies", "#LoadComponets", "#LoadComponetsInOrder", "#LoadPolicies", "#RenderComponent",
		"#PromCheck"), effect(cuexruntime.EffectList, "#List", "#ListConfig", "#ListClusters")),
}

// declared is fn with the effect BuiltinEffects gives it in path.
func declared(path string, fn cuexruntime.Function) cuexruntime.Function {
	if e, ok := BuiltinEffects[path][fn.Name]; ok {
		fn.Effect = e
	}
	return fn
}
