import (
	"vela/definition"
	"vela/kube"
)

"apply-object": definition.#WorkflowStep & {
	description: "Apply raw kubernetes objects for your workflow steps"
	category:    "Resource Management"
	params: {
		value: {type: {...}, required: true, description: "Specify Kubernetes native resource object to be applied"}
		cluster: {type: string, default: "", description: "The cluster you want to apply the resource to, default is the current control plane cluster"}
	}
	run: apply: kube.#Apply & {
		$params: {value: params.value.value, cluster: params.cluster.value}
	}
}
