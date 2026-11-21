"""clean-jobs, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"clean-jobs",
	{
		"description": "clean applied jobs in the cluster",
		"category": "Resource Management",
		"params": decl({
			"labelselector": cue_type("{...}").optional(),
			"namespace": string().default(cue("context.namespace")),
		}),
		"run": {
			Let("targetNamespace"): cue("\"\\(params.namespace.value)\""),
			Let("filter"): cue(r'''{
	namespace: targetNamespace
	if params.labelselector.value != _|_ {
		matchingLabels: params.labelselector.value
	}
	if params.labelselector.value == _|_ {
		matchingLabels: "workflow.oam.dev/name": context.name
	}
}'''),
			"cleanJobs": cue(r'''kube.#Delete & {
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
}'''),
			"cleanPods": cue(r'''kube.#Delete & {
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
}'''),
		},
	},
	imports=["vela/kube"],
))
