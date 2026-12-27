import (
	"vela/definition"
	"vela/kube"
	"vela/builtin"
	"encoding/yaml"
)

"depends-on-app": definition.#WorkflowStep & {
	idempotent: true
	description: "Wait for the specified Application to complete."
	category:    "Application Delivery"
	params: {
		name: {type: string, required: true, description: "Specify the name of the dependent Application"}
		namespace: {type: string, required: true, description: "Specify the namespace of the dependent Application"}
	}
	run: {
		dependsOn: kube.#Read & {
			$params: value: {
				apiVersion: "core.oam.dev/v1beta1"
				kind:       "Application"
				metadata: {
					name:      params.name.value
					namespace: params.namespace.value
				}
			}
		}
		// An Application has no status.status until it is first reconciled, and the step waits for it.
		load: {
			if dependsOn.$returns.err != _|_ {
				configMap: kube.#Read & {
					$params: value: {
						apiVersion: "v1"
						kind:       "ConfigMap"
						metadata: {
							name:      params.name.value
							namespace: params.namespace.value
						}
					}
				}
				template: configMap.$returns.value.data["application"]
				apply: kube.#Apply & {
					$params: value: yaml.Unmarshal(template)
				}
				wait: builtin.#ConditionalWait & {
					$params: continue: [if apply.$returns.value.status.status != _|_ {apply.$returns.value.status.status == "running"}, false][0]
				}
			}

			if dependsOn.$returns.err == _|_ {
				wait: builtin.#ConditionalWait & {
					$params: continue: [if dependsOn.$returns.value.status.status != _|_ {dependsOn.$returns.value.status.status == "running"}, false][0]
				}
			}
		}
	}
}
