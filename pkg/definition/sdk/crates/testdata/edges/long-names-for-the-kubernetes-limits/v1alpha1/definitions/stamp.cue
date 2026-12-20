"stamp": {
	type: "trait"
	attributes: appliesToWorkloads: ["*"]
	description: "A trait with a long installed name."
}
template: {
	patch: metadata: labels: stamped: "yes"
	parameter: {}
}
