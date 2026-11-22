"""resource, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, any_type, call, clauses, context,
                                     cue, decl, def_, each, eq, first_of, list_type, local, ne, not_, number_type,
                                     one_of, or_, param_of, param_refs, patch_key, patch_strategy, raw_param,
                                     string_type, trait_schema, usage)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()
quantity = def_("Quantity")
podTrait = local("PodTrait")
both = local("both")
c = local("c")
content = local("content")
lim = local("lim")
m = local("m")
one = local("one")
onlyOne = local("onlyOne")
req = local("req")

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
		quantity: any_type.matches("^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)$"),
	},
	with_=[podTrait],
	more={
		Let("c"): p.cpu,
		Let("m"): p.memory,
		Let("req"): p.requests,
		Let("lim"): p.limits,
		Let("both"): {
			"resources": {
				If(and_(and_(and_(c.is_set(), m.is_set()), not_(req.is_set())), not_(lim.is_set()))): {
					Doc("requests"): patch_strategy("retainKeys"),
					"requests": {
						"cpu": c,
						"memory": m,
					},
					Doc("limits"): patch_strategy("retainKeys"),
					"limits": {
						"cpu": c,
						"memory": m,
					},
				},
				If(req.is_set()): {
					Doc("requests"): patch_strategy("retainKeys"),
					"requests": {
						"cpu": req.cpu,
						"memory": req.memory,
					},
				},
				If(lim.is_set()): {
					Doc("limits"): patch_strategy("retainKeys"),
					"limits": {
						"cpu": lim.cpu,
						"memory": lim.memory,
					},
				},
			},
		},
		# cpu or memory alone sets only itself, leaving whatever the workload asks of
		# the other. It is a patch of its own because CUE carries a field's
		# patch-strategy comment from every branch that declares it, taken or not,
		# and retainKeys would drop the other.
		Let("onlyOne"): and_(and_(ne(c.is_set(), m.is_set()), not_(req.is_set())), not_(lim.is_set())),
		# retainKeys on a scalar replaces it in place, where a plain patch would conflict.
		Let("one"): {
			If(c.is_set()): {
				Doc("cpu"): patch_strategy("retainKeys"),
				"cpu": c,
			},
			If(m.is_set()): {
				Doc("memory"): patch_strategy("retainKeys"),
				"memory": m,
			},
		},
		Let("content"): first_of(each(If(onlyOne), {
			"resources": {
				"requests": one,
				"limits": one,
			},
		}), each(If(not_(onlyOne)), both)),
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
		"cpu": param_of(one_of(number_type, string_type).default(1)).describe("Specify the amount of cpu for requests and limits; set alone, memory is left as the workload sets it").optional(),
		"memory": param_of(one_of(quantity).default("2048Mi")).describe("Specify the amount of memory for requests and limits; set alone, cpu is left as the workload sets it").optional(),
		"requests": param_of({
	Doc("cpu"): usage("Specify the amount of cpu for requests"),
	"cpu": one_of(number_type, string_type).default(1),
	Doc("memory"): usage("Specify the amount of memory for requests"),
	"memory": one_of(quantity).default("2048Mi"),
}).describe("Specify the resources in requests").optional(),
		"limits": param_of({
	Doc("cpu"): usage("Specify the amount of cpu for limits"),
	"cpu": one_of(number_type, string_type).default(1),
	Doc("memory"): usage("Specify the amount of memory for limits"),
	"memory": one_of(quantity).default("2048Mi"),
}).describe("Specify the resources in limits").optional(),
	}),
	patch={
		clauses(If(ctx.output.spec.is_set()), If(ctx.output.spec.template.is_set())): {
			"spec": {
				"template": {
					"spec": {
						Doc("containers"): patch_key("name"),
						"containers": [
							content,
						],
					},
				},
			},
		},
		clauses(If(ctx.output.spec.is_set()), If(ctx.output.spec.jobTemplate.is_set())): {
			"spec": {
				"jobTemplate": {
					"spec": {
						"template": {
							"spec": {
								Doc("containers"): patch_key("name"),
								"containers": [
									content,
								],
							},
						},
					},
				},
			},
		},
	},
))
