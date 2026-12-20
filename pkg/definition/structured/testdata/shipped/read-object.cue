import (
	"vela/definition"
	"vela/kube"
)

"read-object": definition.#WorkflowStep & {
	description: "Read Kubernetes objects from cluster for your workflow steps"
	category:    "Resource Management"
	params: {
		apiVersion: {type: string, default: "core.oam.dev/v1beta1", description: "Specify the apiVersion of the object, defaults to 'core.oam.dev/v1beta1'"}
		kind: {type: string, default: "Application", description: "Specify the kind of the object, defaults to Application"}
		name: {type: string, required: true, description: "Specify the name of the object"}
		namespace: {type: string, default: "default", description: "The namespace of the resource you want to read"}
		cluster: {type: string, default: "", description: "The cluster you want to apply the resource to, default is the current control plane cluster"}
	}
	run: output: kube.#Read & {
		$params: {
			cluster: params.cluster.value
			value: {
				apiVersion: params.apiVersion.value
				kind:       params.kind.value
				metadata: {
					name:      params.name.value
					namespace: params.namespace.value
				}
			}
		}
	}
}
