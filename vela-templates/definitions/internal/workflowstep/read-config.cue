import (
	"vela/config"
)

"read-config": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Config Management"
	}
	labels: {}
	description: "Read a config, whichever holds it: a Config's Secret or a legacy one"
}
template: {
	// The Application's namespace. In a step of an Operation context.namespace is its target's, which
	// can be another; a WorkflowRun has no context.appNamespace.
	_appNamespace: [if context.appNamespace != _|_ {context.appNamespace}, context.namespace][0]

	output: config.#ReadConfig & {
		$params: parameter
	}
	parameter: {
		//+usage=Specify the name of the config.
		name: string

		//+usage=Specify the namespace of the config.
		namespace: *_appNamespace | string
	}
}
