// resource, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, listType, ne, not, or, paramRefs, rawParam, stringType, t, traitSchema } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(defineTrait({
	name: "resource",
	helpers: {
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		[Let("PodTrait")]: all(traitSchema, {
			podDisruptive: true,
			appliesTo: listType(stringType).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		"#Quantity": cue("=~\"^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)$\""),
	},
	with: [cue("PodTrait")],
	more: {
		[Let("c")]: p.cpu,
		[Let("m")]: p.memory,
		[Let("req")]: p.requests,
		[Let("lim")]: p.limits,
		[Let("both")]: {
			resources: {
				[If(and(and(and(cue("c").isSet(), cue("m").isSet()), not(cue("req").isSet())), not(cue("lim").isSet())))]: {
					[Doc("requests")]: "+patchStrategy=retainKeys",
					requests: {
						cpu: cue("c"),
						memory: cue("m"),
					},
					[Doc("limits")]: "+patchStrategy=retainKeys",
					limits: {
						cpu: cue("c"),
						memory: cue("m"),
					},
				},
				[If(cue("req").isSet())]: {
					[Doc("requests")]: "+patchStrategy=retainKeys",
					requests: {
						cpu: cue("req.cpu"),
						memory: cue("req.memory"),
					},
				},
				[If(cue("lim").isSet())]: {
					[Doc("limits")]: "+patchStrategy=retainKeys",
					limits: {
						cpu: cue("lim.cpu"),
						memory: cue("lim.memory"),
					},
				},
			},
		},
		// cpu or memory alone sets only itself, leaving whatever the workload asks of
		// the other. It is a patch of its own because CUE carries a field's
		// patch-strategy comment from every branch that declares it, taken or not,
		// and retainKeys would drop the other.
		[Let("onlyOne")]: and(and(ne(cue("c").isSet(), cue("m").isSet()), not(cue("req").isSet())), not(cue("lim").isSet())),
		// retainKeys on a scalar replaces it in place, where a plain patch would conflict.
		[Let("one")]: {
			[If(cue("c").isSet())]: {
				[Doc("cpu")]: "+patchStrategy=retainKeys",
				cpu: cue("c"),
			},
			[If(cue("m").isSet())]: {
				[Doc("memory")]: "+patchStrategy=retainKeys",
				memory: cue("m"),
			},
		},
		[Let("content")]: cue("[if onlyOne {{resources: {requests: one, limits: one}}}, if !onlyOne {both}][0]"),
	},
	description: "Add resource requests and limits on K8s pod for your workload which follows the pod spec in path 'spec.template.'",
	appliesTo: [
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
		"cronjobs.batch",
	],
	// cpu and memory are optional, so their defaults sit in their types: a default
	// would set them, and either one set alone patches only itself.
	params: decl({
		"cpu": t.cue("*1 | number | string").describe("Specify the amount of cpu for requests and limits; set alone, memory is left as the workload sets it").optional(),
		"memory": t.cue("*\"2048Mi\" | #Quantity").describe("Specify the amount of memory for requests and limits; set alone, cpu is left as the workload sets it").optional(),
		"requests": t.cue(String.raw`{
	// +usage=Specify the amount of cpu for requests
	cpu: *1 | number | string
	// +usage=Specify the amount of memory for requests
	memory: *"2048Mi" | #Quantity
}`).describe("Specify the resources in requests").optional(),
		"limits": t.cue(String.raw`{
	// +usage=Specify the amount of cpu for limits
	cpu: *1 | number | string
	// +usage=Specify the amount of memory for limits
	memory: *"2048Mi" | #Quantity
}`).describe("Specify the resources in limits").optional(),
	}),
	patch: {
		[Clause("if context.output.spec != _|_ if context.output.spec.template != _|_")]: {
			spec: {
				template: {
					spec: {
						[Doc("containers")]: "+patchKey=name",
						containers: [
							cue("content"),
						],
					},
				},
			},
		},
		[Clause("if context.output.spec != _|_ if context.output.spec.jobTemplate != _|_")]: {
			spec: {
				jobTemplate: {
					spec: {
						template: {
							spec: {
								[Doc("containers")]: "+patchKey=name",
								containers: [
									cue("content"),
								],
							},
						},
					},
				},
			},
		},
	},
}));
