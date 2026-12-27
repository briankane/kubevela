import (
	"list"
	"vela/definition"
	"vela/kube"
)

"clean-jobs": definition.#WorkflowStep & {
	idempotent:  true
	description: "clean applied jobs in the cluster"
	category:    "Resource Management"
	params: {
		labelselector: {type: {...}}
		// A default read from the context is not concrete when the schema is
		// published, so required keeps the parameter listed as required there.
		namespace: {type: string, default: context.namespace, required: true}
		cluster: {type: string, default: "", description: "The cluster to clean, default is the current control plane cluster"}
		environment: {type: string, description: "The project's environment to use, in place of a namespace"}
	}
	run: {
		// The environment's namespace and cluster, or those given.
		_place: {
			if params.environment.value == _|_ {
				namespace: params.namespace.value
				cluster:   params.cluster.value
			}
			if params.environment.value != _|_ {
				let at = [
					if context.project.environments[params.environment.value] != _|_ {context.project.environments[params.environment.value]},
					error("the project has no environment \(params.environment.value)"),
				][0]
				namespace: at.namespace
				cluster: [
					if params.cluster.value == "" && len(at.clusters) == 1 {at.clusters[0]},
					if params.cluster.value == "" {error("environment \(params.environment.value) is on several clusters: set cluster")},
					if list.Contains(at.clusters, params.cluster.value) {params.cluster.value},
					error("environment \(params.environment.value) is not on cluster \(params.cluster.value)"),
				][0]
			}
		}
		// Interpolating resolves the parameter's default before it meets kube.#Delete's own default.
		let targetNamespace = "\(_place.namespace)"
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
				cluster: _place.cluster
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
				cluster: _place.cluster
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
