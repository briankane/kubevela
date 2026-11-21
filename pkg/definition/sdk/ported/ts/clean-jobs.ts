// clean-jobs, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "clean-jobs",
	imports: ["vela/kube"],
	spec: {
		description: "clean applied jobs in the cluster",
		category: "Resource Management",
		params: decl({
			"labelselector": t.cue("{...}").optional(),
			"namespace": t.string().default(cue("context.namespace")),
		}),
		run: {
			// Interpolating resolves the parameter's default before it meets kube.#Delete's own default.
			[Let("targetNamespace")]: cue("\"\\(params.namespace.value)\""),
			[Let("filter")]: {
				namespace: cue("targetNamespace"),
				[If(p.labelselector.isSet())]: {
					matchingLabels: p.labelselector,
				},
				[If(not(p.labelselector.isSet()))]: {
					matchingLabels: {
						"workflow.oam.dev/name": ctx.name,
					},
				},
			},
			cleanJobs: all(cue("kube.#Delete"), {
				$params: {
					value: {
						apiVersion: "batch/v1",
						kind: "Job",
						metadata: {
							name: ctx.name,
							namespace: cue("targetNamespace"),
						},
					},
					filter: cue("filter"),
				},
			}),
			cleanPods: all(cue("kube.#Delete"), {
				$params: {
					value: {
						apiVersion: "v1",
						kind: "pod",
						metadata: {
							name: ctx.name,
							namespace: cue("targetNamespace"),
						},
					},
					filter: cue("filter"),
				},
			}),
		},
	},
}));
