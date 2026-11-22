"""resource, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     list_type, ne, not_, or_, param_refs, raw_param, string_type, trait_schema)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

print(define_trait(
	"resource",
	helpers={
		# A trait patching the pod template of the common pod-owning workloads, which
		# restarts their pods.
		Let("PodTrait"): all_of(trait_schema, {
			"podDisruptive": True,
			"appliesTo": list_type(string_type).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		"#Quantity": cue("=~\"^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)$\""),
	},
	with_=[cue("PodTrait")],
	more={
		Let("c"): p.cpu,
		Let("m"): p.memory,
		Let("req"): p.requests,
		Let("lim"): p.limits,
		Let("both"): {
			"resources": {
				If(and_(and_(and_(cue("c").is_set(), cue("m").is_set()), not_(cue("req").is_set())), not_(cue("lim").is_set()))): {
					Doc("requests"): "+patchStrategy=retainKeys",
					"requests": {
						"cpu": cue("c"),
						"memory": cue("m"),
					},
					Doc("limits"): "+patchStrategy=retainKeys",
					"limits": {
						"cpu": cue("c"),
						"memory": cue("m"),
					},
				},
				If(cue("req").is_set()): {
					Doc("requests"): "+patchStrategy=retainKeys",
					"requests": {
						"cpu": cue("req.cpu"),
						"memory": cue("req.memory"),
					},
				},
				If(cue("lim").is_set()): {
					Doc("limits"): "+patchStrategy=retainKeys",
					"limits": {
						"cpu": cue("lim.cpu"),
						"memory": cue("lim.memory"),
					},
				},
			},
		},
		# cpu or memory alone sets only itself, leaving whatever the workload asks of
		# the other. It is a patch of its own because CUE carries a field's
		# patch-strategy comment from every branch that declares it, taken or not,
		# and retainKeys would drop the other.
		Let("onlyOne"): and_(and_(ne(cue("c").is_set(), cue("m").is_set()), not_(cue("req").is_set())), not_(cue("lim").is_set())),
		# retainKeys on a scalar replaces it in place, where a plain patch would conflict.
		Let("one"): {
			If(cue("c").is_set()): {
				Doc("cpu"): "+patchStrategy=retainKeys",
				"cpu": cue("c"),
			},
			If(cue("m").is_set()): {
				Doc("memory"): "+patchStrategy=retainKeys",
				"memory": cue("m"),
			},
		},
		Let("content"): cue("[if onlyOne {{resources: {requests: one, limits: one}}}, if !onlyOne {both}][0]"),
	},
	description="Add resource requests and limits on K8s pod for your workload which follows the pod spec in path 'spec.template.'",
	appliesTo=[
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
		"cronjobs.batch",
	],
	# cpu and memory are optional, so their defaults sit in their types: a default
	# would set them, and either one set alone patches only itself.
	params=decl({
		"cpu": cue_type("*1 | number | string").describe("Specify the amount of cpu for requests and limits; set alone, memory is left as the workload sets it").optional(),
		"memory": cue_type("*\"2048Mi\" | #Quantity").describe("Specify the amount of memory for requests and limits; set alone, cpu is left as the workload sets it").optional(),
		"requests": cue_type(r'''{
	// +usage=Specify the amount of cpu for requests
	cpu: *1 | number | string
	// +usage=Specify the amount of memory for requests
	memory: *"2048Mi" | #Quantity
}''').describe("Specify the resources in requests").optional(),
		"limits": cue_type(r'''{
	// +usage=Specify the amount of cpu for limits
	cpu: *1 | number | string
	// +usage=Specify the amount of memory for limits
	memory: *"2048Mi" | #Quantity
}''').describe("Specify the resources in limits").optional(),
	}),
	patch={
		Clause("if context.output.spec != _|_ if context.output.spec.template != _|_"): {
			"spec": {
				"template": {
					"spec": {
						Doc("containers"): "+patchKey=name",
						"containers": [
							cue("content"),
						],
					},
				},
			},
		},
		Clause("if context.output.spec != _|_ if context.output.spec.jobTemplate != _|_"): {
			"spec": {
				"jobTemplate": {
					"spec": {
						"template": {
							"spec": {
								Doc("containers"): "+patchKey=name",
								"containers": [
									cue("content"),
								],
							},
						},
					},
				},
			},
		},
	},
))
