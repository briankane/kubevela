import "vela/definition"

// The rolling update bounds, each defaulted when left out.
#Rolling: {
	maxSurge:       *"25%" | string
	maxUnavailable: *"25%" | string
	partition:      *0 | int
}

"k8s-update-strategy": definition.#Trait & {
	description:   "Set k8s update strategy for Deployment/DaemonSet/StatefulSet"
	alias:         ""
	podDisruptive: false
	appliesTo: ["deployments.apps", "statefulsets.apps", "daemonsets.apps"]
	conflictsWith: []
	workloadRefPath: ""
	params: {
		targetAPIVersion: {type: string, default: "apps/v1", description: "Specify the apiVersion of target"}
		targetKind: {type: "Deployment" | "StatefulSet" | "DaemonSet", default: "Deployment", description: "Specify the kind of target"}
		strategy: {
			required:    true
			description: "Specify the strategy of update"
			type: {
				// +usage=Specify the strategy type
				type: *"RollingUpdate" | "Recreate" | "OnDelete"
				// +usage=Specify the parameters of rollong update strategy
				rollingStrategy?: #Rolling
			}
		}
	}

	let s = params.strategy.value
	let target = params.targetKind.value
	let rolling = #Rolling & {if s.rollingStrategy != _|_ {s.rollingStrategy}}
	patch: spec: {
		if target == "Deployment" && s.type != "OnDelete" {
			// +patchStrategy=retainKeys
			strategy: {
				type: s.type
				if s.type == "RollingUpdate" {
					rollingUpdate: {
						maxSurge:       rolling.maxSurge
						maxUnavailable: rolling.maxUnavailable
					}
				}
			}
		}
		if target == "StatefulSet" && s.type != "Recreate" {
			// +patchStrategy=retainKeys
			updateStrategy: {
				type: s.type
				if s.type == "RollingUpdate" {
					rollingUpdate: partition: rolling.partition
				}
			}
		}
		if target == "DaemonSet" && s.type != "Recreate" {
			// +patchStrategy=retainKeys
			updateStrategy: {
				type: s.type
				if s.type == "RollingUpdate" {
					rollingUpdate: {
						maxSurge:       rolling.maxSurge
						maxUnavailable: rolling.maxUnavailable
					}
				}
			}
		}
	}
}
