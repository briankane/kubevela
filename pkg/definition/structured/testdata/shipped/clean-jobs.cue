import (
	"vela/definition"
	"vela/kube"
)

"clean-jobs": definition.#WorkflowStep & {
	description: "clean applied jobs in the cluster"
	category:    "Resource Management"
	params: {
		labelselector: {type: {...}}
		// A default read from the context is not concrete when the schema is
		// published, so required keeps the parameter listed as required there.
		namespace: {type: string, default: context.namespace, required: true}
	}
	run: {
		// Interpolating resolves the parameter's default before it meets kube.#Delete's own default.
		let targetNamespace = "\(params.namespace.value)"
		let filter = {
			namespace: targetNamespace
			if params.labelselector.value != _|_ {
				matchingLabels: params.labelselector.value
			}
			if params.labelselector.value == _|_ {
				matchingLabels: "workflow.oam.dev/name": context.name
			}
		}

		cleanJobs: kube.#Delete & {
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
		}

		cleanPods: kube.#Delete & {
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
		}
	}
}
