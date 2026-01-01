"apply-component": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Application Delivery"
	}
	labels: {
		"scope": "Application"
	}
	description: "Apply a specific component and its corresponding traits in application"
}
template: {
	parameter: {
		// +usage=Specify the component name to apply
		component: string
		// +usage=The project's environment to use, in place of a namespace
		environment?: string
		// +usage=Specify the cluster
		cluster: *"" | string
		// +usage=Specify the namespace
		namespace: *"" | string
	}
}
