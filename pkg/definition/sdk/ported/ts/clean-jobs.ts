// clean-jobs, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, local, ne, not, objectType, or, paramOf, paramRefs, rawParam, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { job } from "../../ts/kinds";
import { kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const filter = local("filter");
const targetNamespace = local("targetNamespace");

console.log(defineWorkflowStep({
	name: "clean-jobs",
	imports: ["vela/kube"],
	description: "clean applied jobs in the cluster",
	category: "Resource Management",
	params: decl({
		"labelselector": paramOf(objectType).optional(),
		"namespace": t.string().default(ctx.namespace),
	}),
	run: {
		// Interpolating resolves the parameter's default before it meets kube.#Delete's own default.
		[Let("targetNamespace")]: cue("\"\\(params.namespace.value)\""),
		[Let("filter")]: {
			namespace: targetNamespace,
			[If(p.labelselector.isSet())]: {
				matchingLabels: p.labelselector,
			},
			[If(not(p.labelselector.isSet()))]: {
				matchingLabels: {
					"workflow.oam.dev/name": ctx.name,
				},
			},
		},
		cleanJobs: call(kube.Delete, {
			value: job({
				metadata: {
					name: ctx.name,
					namespace: targetNamespace,
				},
			}),
			filter: filter,
		}),
		cleanPods: call(kube.Delete, {
			value: {
				apiVersion: "v1",
				kind: "pod",
				metadata: {
					name: ctx.name,
					namespace: targetNamespace,
				},
			},
			filter: filter,
		}),
	},
}));
