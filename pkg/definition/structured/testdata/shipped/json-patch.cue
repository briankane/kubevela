import "vela/definition"

"json-patch": definition.#Trait & {
	description:   "Patch the output following Json Patch strategy, following RFC 6902."
	labels: "ui-hidden": "true"
	podDisruptive: true
	appliesTo: ["*"]
	params: operations: {type: [...{...}], required: true}
	// +patchStrategy=jsonPatch
	patch: operations: params.operations.value
}
