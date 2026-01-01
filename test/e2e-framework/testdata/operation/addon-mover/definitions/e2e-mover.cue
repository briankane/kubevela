"e2e-mover": {
	type:        "trait"
	description: "of version VERSION"
	attributes: appliesToWorkloads: ["*"]
}

template: {
	patch: metadata: annotations: "e2e.oam.dev/mover": "VERSION"
	parameter: {}
}
