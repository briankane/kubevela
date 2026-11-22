"""resource, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"trait",
	"resource",
	all_of(cue("PodTrait"), {
		"description": "Add resource requests and limits on K8s pod for your workload which follows the pod spec in path 'spec.template.'",
		"appliesTo": [
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
			"cronjobs.batch",
		],
		# cpu and memory are optional, so their defaults sit in their types: a default
		# would set them, and either one set alone patches only itself.
		"params": decl({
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
		"patch": {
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
	}),
	helpers={
		# A trait patching the pod template of the common pod-owning workloads, which
		# restarts their pods.
		Let("PodTrait"): all_of(cue("definition.#Trait"), {
			"podDisruptive": True,
			"appliesTo": cue("*[\"deployments.apps\", \"statefulsets.apps\", \"daemonsets.apps\", \"jobs.batch\"] | [...string]"),
		}),
		"#Quantity": cue("=~\"^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)$\""),
	},
))
