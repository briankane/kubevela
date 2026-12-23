import (
	"list"
	"vela/kube"
)

"clean-jobs": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {}
	labels: {}
	annotations: {
		"category": "Resource Management"
	}
	description: "clean applied jobs in the cluster"
}
template: {

	parameter: {
		labelselector?: {...}
		namespace: *context.namespace | string
		// +usage=The cluster to clean, default is the current control plane cluster
		cluster: *"" | string
		// +usage=The project's environment to use, in place of a namespace
		environment?: string
	}

	// The environment's namespace and cluster, or those given.
	_place: {
		if parameter.environment == _|_ {
			namespace: parameter.namespace
			cluster:   parameter.cluster
		}
		if parameter.environment != _|_ {
			let at = [
				if context.project.environments[parameter.environment] != _|_ {context.project.environments[parameter.environment]},
				error("the project has no environment \(parameter.environment)"),
			][0]
			namespace: at.namespace
			cluster: [
				if parameter.cluster == "" && len(at.clusters) == 1 {at.clusters[0]},
				if parameter.cluster == "" {error("environment \(parameter.environment) is on several clusters: set cluster")},
				if list.Contains(at.clusters, parameter.cluster) {parameter.cluster},
				error("environment \(parameter.environment) is not on cluster \(parameter.cluster)"),
			][0]
		}
	}

	// Interpolating resolves the parameter's default before it meets kube.#Delete's own default.
	let targetNamespace = "\(_place.namespace)"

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
			filter: {
				namespace: targetNamespace
				if parameter.labelselector != _|_ {
					matchingLabels: parameter.labelselector
				}
				if parameter.labelselector == _|_ {
					matchingLabels: {
						"workflow.oam.dev/name": context.name
					}
				}
			}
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
			filter: {
				namespace: targetNamespace
				if parameter.labelselector != _|_ {
					matchingLabels: parameter.labelselector
				}
				if parameter.labelselector == _|_ {
					matchingLabels: {
						"workflow.oam.dev/name": context.name
					}
				}
			}
		}
	}
}
