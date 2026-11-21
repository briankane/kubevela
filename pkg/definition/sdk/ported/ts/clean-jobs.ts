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
			[Let("targetNamespace")]: cue("\"\\(params.namespace.value)\""),
			[Let("filter")]: cue(String.raw`{
	namespace: targetNamespace
	if params.labelselector.value != _|_ {
		matchingLabels: params.labelselector.value
	}
	if params.labelselector.value == _|_ {
		matchingLabels: "workflow.oam.dev/name": context.name
	}
}`),
			cleanJobs: cue(String.raw`kube.#Delete & {
	$params: {
		value: {
			apiVersion: "batch/v1"
			kind:       "Job"
			metadata: {
				name:      context.name
				namespace: targetNamespace
			}
		}
		"filter": filter
	}
}`),
			cleanPods: cue(String.raw`kube.#Delete & {
	$params: {
		value: {
			apiVersion: "v1"
			kind:       "pod"
			metadata: {
				name:      context.name
				namespace: targetNamespace
			}
		}
		"filter": filter
	}
}`),
		},
	},
}));
