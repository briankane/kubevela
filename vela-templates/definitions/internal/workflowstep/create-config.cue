import (
	"vela/config"
)

"create-config": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Config Management"
	}
	labels: {}
	description: "Create or update a config: a Config the Config controller renders into its Secret, written through the application and garbage-collected with it (a legacy Secret where the cluster does not serve the Config kind)"
}
template: {
	// The Application's namespace. In a step of an Operation context.namespace is its target's, which
	// can be another; a WorkflowRun has no context.appNamespace.
	_appNamespace: [if context.appNamespace != _|_ {context.appNamespace}, context.namespace][0]

	deploy: config.#CreateConfig & {
		$params: parameter
	}
	parameter: {
		//+usage=Specify the name of the config.
		name: string

		//+usage=Specify the namespace of the config.
		namespace: *_appNamespace | string

		//+usage=Specify the template of the config.
		template?: string

		//+usage=Specify the content of the config.
		config: {...}
	}
}
