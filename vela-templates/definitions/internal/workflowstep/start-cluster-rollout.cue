import (
	"vela/builtin"
	"vela/kube"
)

"start-cluster-rollout": {
	type: "workflow-step"
	attributes: idempotent: false
	annotations: {
		"category": "Cluster Management"
	}
	labels: {
		"scope.oam.dev/operation": "true"
	}
	description: "Create a ClusterRollout in the Operation's namespace, and wait until it is over. It fails when the rollout does."
}
template: {
	rollout: kube.#Apply & {
		$params: value: {
			apiVersion: "core.oam.dev/v1beta1"
			kind:       "ClusterRollout"
			metadata: {
				// Started again, the step makes another.
				name:      "\(context.name)-\(context.stepSessionID)"
				namespace: context.namespace
			}
			spec: {
				targetBlueprint: {
					name: parameter.blueprint
					if parameter.revision != "" {
						revision: parameter.revision
					}
				}
				if parameter.strategy != "" {
					strategyRef: name: parameter.strategy
				}
				if len(parameter.matchLabels) > 0 {
					clusterSelector: matchLabels: parameter.matchLabels
				}
			}
		}
	}

	_name: rollout.$params.value.metadata.name
	_phase: [if rollout.$returns.value.status.phase != _|_ {rollout.$returns.value.status.phase}, "Pending"][0]
	_message: [if rollout.$returns.value.status.message != _|_ {rollout.$returns.value.status.message}, ""][0]
	_says: "ClusterRollout \(_name) is \(_phase): \(_message)"

	end: {
		if _phase == "Failed" || _phase == "RolledBack" {
			fail: builtin.#Fail & {
				$params: message: _says
			}
		}
		if _phase == "Succeeded" {
			message: builtin.#Message & {
				$params: message: _says
			}
		}
		if _phase != "Failed" && _phase != "RolledBack" && _phase != "Succeeded" {
			wait: builtin.#ConditionalWait & {
				$params: {
					continue: false
					message:  _says
				}
			}
		}
	}

	parameter: {
		// +usage=The ClusterBlueprint, in the Operation's namespace
		blueprint: string
		// +usage=Its ClusterBlueprintRevision. The newest published, if left empty
		revision: *"" | string
		// +usage=The ClusterRolloutStrategy to go by. If left empty, every cluster is moved at once, and put back if one is not healthy in time
		strategy: *"" | string
		// +usage=Labels of the clusters to move. All that follow the blueprint, if left empty
		matchLabels: *{} | {[string]: string}
	}
}
