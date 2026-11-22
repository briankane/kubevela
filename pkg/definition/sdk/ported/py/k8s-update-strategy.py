"""k8s-update-strategy, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, def_,
                                     each, embed, eq, int_type, local, ne, not_, one_of, optional, or_, param_of,
                                     param_refs, patch_strategy, raw_param, string_type, usage)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()
rolling = def_("Rolling")
rolling_ = local("rolling")
s = local("s")
target = local("target")

print(define_trait(
	"k8s-update-strategy",
	helpers={
		# The rolling update bounds, each defaulted when left out.
		rolling: {
			"maxSurge": string_type.default("25%"),
			"maxUnavailable": string_type.default("25%"),
			"partition": int_type.default(0),
		},
	},
	more={
		Let("s"): p.strategy,
		Let("target"): p.targetKind,
		Let("rolling"): all_of(rolling, {
			If(s.rollingStrategy.is_set()): {
				embed(): s.rollingStrategy,
			},
		}),
	},
	description="Set k8s update strategy for Deployment/DaemonSet/StatefulSet",
	alias="",
	podDisruptive=False,
	appliesTo=[
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
	],
	conflictsWith=[],
	workloadRefPath="",
	params=decl({
		"targetAPIVersion": string().describe("Specify the apiVersion of target").default("apps/v1"),
		"targetKind": enum("Deployment", "StatefulSet", "DaemonSet").describe("Specify the kind of target").default("Deployment"),
		"strategy": param_of({
	Doc("type"): usage("Specify the strategy type"),
	"type": one_of("Recreate", "OnDelete").default("RollingUpdate"),
	Doc(optional("rollingStrategy")): usage("Specify the parameters of rollong update strategy"),
	optional("rollingStrategy"): rolling,
}).describe("Specify the strategy of update"),
	}),
	patch={
		"spec": {
			If(and_(eq(target, "Deployment"), ne(s.type, "OnDelete"))): {
				Doc("strategy"): patch_strategy("retainKeys"),
				"strategy": {
					"type": s.type,
					If(eq(s.type, "RollingUpdate")): {
						"rollingUpdate": {
							"maxSurge": rolling_.maxSurge,
							"maxUnavailable": rolling_.maxUnavailable,
						},
					},
				},
			},
			If(and_(eq(target, "StatefulSet"), ne(s.type, "Recreate"))): {
				Doc("updateStrategy"): patch_strategy("retainKeys"),
				"updateStrategy": {
					"type": s.type,
					If(eq(s.type, "RollingUpdate")): {
						"rollingUpdate": {
							"partition": rolling_.partition,
						},
					},
				},
			},
			If(and_(eq(target, "DaemonSet"), ne(s.type, "Recreate"))): {
				Doc("updateStrategy"): patch_strategy("retainKeys"),
				"updateStrategy": {
					"type": s.type,
					If(eq(s.type, "RollingUpdate")): {
						"rollingUpdate": {
							"maxSurge": rolling_.maxSurge,
							"maxUnavailable": rolling_.maxUnavailable,
						},
					},
				},
			},
		},
	},
))
