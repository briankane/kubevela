"""k8s-update-strategy, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"trait",
	"k8s-update-strategy",
	{
		"description": "Set k8s update strategy for Deployment/DaemonSet/StatefulSet",
		"alias": "",
		"podDisruptive": False,
		"appliesTo": [
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
		],
		"conflictsWith": [],
		"workloadRefPath": "",
		"params": decl({
			"targetAPIVersion": string().describe("Specify the apiVersion of target").default("apps/v1"),
			"targetKind": enum("Deployment", "StatefulSet", "DaemonSet").describe("Specify the kind of target").default("Deployment"),
			"strategy": cue_type(r'''{
	// +usage=Specify the strategy type
	type: *"RollingUpdate" | "Recreate" | "OnDelete"
	// +usage=Specify the parameters of rollong update strategy
	rollingStrategy?: #Rolling
}''').describe("Specify the strategy of update"),
		}),
		Let("s"): p.strategy,
		Let("target"): p.targetKind,
		Let("rolling"): cue("#Rolling \u0026 {if s.rollingStrategy != _|_ {s.rollingStrategy}}"),
		"patch": {
			"spec": cue(r'''{
	if target == "Deployment" && s.type != "OnDelete" {
		// +patchStrategy=retainKeys
		strategy: {
			type: s.type
			if s.type == "RollingUpdate" {
				rollingUpdate: {
					maxSurge:       rolling.maxSurge
					maxUnavailable: rolling.maxUnavailable
				}
			}
		}
	}
	if target == "StatefulSet" && s.type != "Recreate" {
		// +patchStrategy=retainKeys
		updateStrategy: {
			type: s.type
			if s.type == "RollingUpdate" {
				rollingUpdate: partition: rolling.partition
			}
		}
	}
	if target == "DaemonSet" && s.type != "Recreate" {
		// +patchStrategy=retainKeys
		updateStrategy: {
			type: s.type
			if s.type == "RollingUpdate" {
				rollingUpdate: {
					maxSurge:       rolling.maxSurge
					maxUnavailable: rolling.maxUnavailable
				}
			}
		}
	}
}'''),
		},
	},
	prelude=r'''// The rolling update bounds, each defaulted when left out.
#Rolling: {
	maxSurge:       *"25%" | string
	maxUnavailable: *"25%" | string
	partition:      *0 | int
}
''',
))
