"""k8s-update-strategy, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)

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
			"spec": {
				If(and_(eq(cue("target"), "Deployment"), ne(cue("s.type"), "OnDelete"))): {
					Doc("strategy"): "+patchStrategy=retainKeys",
					"strategy": {
						"type": cue("s.type"),
						If(eq(cue("s.type"), "RollingUpdate")): {
							"rollingUpdate": {
								"maxSurge": cue("rolling.maxSurge"),
								"maxUnavailable": cue("rolling.maxUnavailable"),
							},
						},
					},
				},
				If(and_(eq(cue("target"), "StatefulSet"), ne(cue("s.type"), "Recreate"))): {
					Doc("updateStrategy"): "+patchStrategy=retainKeys",
					"updateStrategy": {
						"type": cue("s.type"),
						If(eq(cue("s.type"), "RollingUpdate")): {
							"rollingUpdate": {
								"partition": cue("rolling.partition"),
							},
						},
					},
				},
				If(and_(eq(cue("target"), "DaemonSet"), ne(cue("s.type"), "Recreate"))): {
					Doc("updateStrategy"): "+patchStrategy=retainKeys",
					"updateStrategy": {
						"type": cue("s.type"),
						If(eq(cue("s.type"), "RollingUpdate")): {
							"rollingUpdate": {
								"maxSurge": cue("rolling.maxSurge"),
								"maxUnavailable": cue("rolling.maxUnavailable"),
							},
						},
					},
				},
			},
		},
	},
	helpers={
		# The rolling update bounds, each defaulted when left out.
		"#Rolling": {
			"maxSurge": cue("*\"25%\" | string"),
			"maxUnavailable": cue("*\"25%\" | string"),
			"partition": cue("*0 | int"),
		},
	},
))
