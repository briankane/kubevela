"when": {
	type: "trait"
	attributes: appliesToWorkloads: ["*"]
	description: "A trait named when."
}
template: {
	patch: metadata: labels: "keywords/when": parameter.return
	parameter: return: *"r" | string
}
