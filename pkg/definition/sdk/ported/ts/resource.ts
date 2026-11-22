// resource, generated from its CUE by structured.GenerateSDK.
import { all, and, anyType, call, Clause, clauses, context, cue, decl, def, Doc, each, eq, firstOf, For, If, Let, listType, local, ne, not, numberType, oneOf, or, paramOf, paramRefs, patchKey, patchStrategy, rawParam, stringType, t, traitSchema, usage } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const quantity = def("Quantity");
const podTrait = local("PodTrait");
const both = local("both");
const c = local("c");
const content = local("content");
const lim = local("lim");
const m = local("m");
const one = local("one");
const onlyOne = local("onlyOne");
const req = local("req");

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
		[quantity]: anyType.matches("^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)$"),
	},
	with: [podTrait],
	more: {
		[Let("c")]: p.cpu,
		[Let("m")]: p.memory,
		[Let("req")]: p.requests,
		[Let("lim")]: p.limits,
		[Let("both")]: {
			resources: {
				[If(and(and(and(c.isSet(), m.isSet()), not(req.isSet())), not(lim.isSet())))]: {
					[Doc("requests")]: patchStrategy("retainKeys"),
					requests: {
						cpu: c,
						memory: m,
					},
					[Doc("limits")]: patchStrategy("retainKeys"),
					limits: {
						cpu: c,
						memory: m,
					},
				},
				[If(req.isSet())]: {
					[Doc("requests")]: patchStrategy("retainKeys"),
					requests: {
						cpu: req.cpu,
						memory: req.memory,
					},
				},
				[If(lim.isSet())]: {
					[Doc("limits")]: patchStrategy("retainKeys"),
					limits: {
						cpu: lim.cpu,
						memory: lim.memory,
					},
				},
			},
		},
		// cpu or memory alone sets only itself, leaving whatever the workload asks of
		// the other. It is a patch of its own because CUE carries a field's
		// patch-strategy comment from every branch that declares it, taken or not,
		// and retainKeys would drop the other.
		[Let("onlyOne")]: and(and(ne(c.isSet(), m.isSet()), not(req.isSet())), not(lim.isSet())),
		// retainKeys on a scalar replaces it in place, where a plain patch would conflict.
		[Let("one")]: {
			[If(c.isSet())]: {
				[Doc("cpu")]: patchStrategy("retainKeys"),
				cpu: c,
			},
			[If(m.isSet())]: {
				[Doc("memory")]: patchStrategy("retainKeys"),
				memory: m,
			},
		},
		[Let("content")]: firstOf(each(If(onlyOne), {
			resources: {
				requests: one,
				limits: one,
			},
		}), each(If(not(onlyOne)), both)),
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
		"cpu": paramOf(oneOf(numberType, stringType).default(1)).describe("Specify the amount of cpu for requests and limits; set alone, memory is left as the workload sets it").optional(),
		"memory": paramOf(oneOf(quantity).default("2048Mi")).describe("Specify the amount of memory for requests and limits; set alone, cpu is left as the workload sets it").optional(),
		"requests": paramOf({
	[Doc("cpu")]: usage("Specify the amount of cpu for requests"),
	cpu: oneOf(numberType, stringType).default(1),
	[Doc("memory")]: usage("Specify the amount of memory for requests"),
	memory: oneOf(quantity).default("2048Mi"),
}).describe("Specify the resources in requests").optional(),
		"limits": paramOf({
	[Doc("cpu")]: usage("Specify the amount of cpu for limits"),
	cpu: oneOf(numberType, stringType).default(1),
	[Doc("memory")]: usage("Specify the amount of memory for limits"),
	memory: oneOf(quantity).default("2048Mi"),
}).describe("Specify the resources in limits").optional(),
	}),
	patch: {
		[clauses(If(ctx.output.spec.isSet()), If(ctx.output.spec.template.isSet()))]: {
			spec: {
				template: {
					spec: {
						[Doc("containers")]: patchKey("name"),
						containers: [
							content,
						],
					},
				},
			},
		},
		[clauses(If(ctx.output.spec.isSet()), If(ctx.output.spec.jobTemplate.isSet()))]: {
			spec: {
				jobTemplate: {
					spec: {
						template: {
							spec: {
								[Doc("containers")]: patchKey("name"),
								containers: [
									content,
								],
							},
						},
					},
				},
			},
		},
	},
}));
