import (
	"vela/config"
)

"list-config": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Config Management"
	}
	labels: {}
	description: "List the configs of a template, Config-backed and legacy, each once"
}
template: {
	// The Application's namespace. In a step of an Operation context.namespace is its target's, which
	// can be another; a WorkflowRun has no context.appNamespace.
	_appNamespace: [if context.appNamespace != _|_ {context.appNamespace}, context.namespace][0]

	output: config.#ListConfig & {
		$params: parameter
	}
	parameter: {
		//+usage=Specify the template of the config.
		template: string
		//+usage=Specify the namespace of the config.
		namespace: *_appNamespace | string
	}
}
