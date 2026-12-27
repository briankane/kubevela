import (
	"vela/definition"
	"vela/config"
)

#ConfigName: definition.#Parameter & {type: string, required: true, description: "Specify the name of the config."}

// A default read from the context is not concrete when the schema is
// published, so required keeps the parameter listed as required there.
#ConfigNamespace: definition.#Parameter & {type: string, default: context.namespace, required: true, description: "Specify the namespace of the config."}

// The parameters naming one config.
#ConfigParams: definition.#Params & {
	name:      #ConfigName
	namespace: #ConfigNamespace
}

// The $params naming one config, from a step's params.
#ConfigRef: {
	#params: _
	name:      #params.name.value
	namespace: #params.namespace.value
	...
}

let ConfigStep = definition.#WorkflowStep & {category: "Config Management"}

"create-config": ConfigStep & {
	idempotent: true
	description: "Create or update a config: a Config the Config controller renders into its Secret, written through the application and garbage-collected with it (a legacy Secret where the cluster does not serve the Config kind)"
	params: #ConfigParams & {
		template: {type: string, description: "Specify the template of the config."}
		config: {type: {...}, required: true, description: "Specify the content of the config."}
	}
	run: deploy: config.#CreateConfig & {
		$params: #ConfigRef & {
			#params: params
			if params.template.value != _|_ {
				template: params.template.value
			}
			config: params.config.value
		}
	}
}

"delete-config": ConfigStep & {
	idempotent: true
	description: "Delete a config: the Config, and with it its Secret and outputs, or the legacy Secret and its outputs"
	params:      #ConfigParams
	run: deploy: config.#DeleteConfig & {$params: #ConfigRef & {#params: params}}
}

"read-config": ConfigStep & {
	idempotent: true
	description: "Read a config, whichever holds it: a Config's Secret or a legacy one"
	params:      #ConfigParams
	run: output: config.#ReadConfig & {$params: #ConfigRef & {#params: params}}
}

"list-config": ConfigStep & {
	idempotent: true
	description: "List the configs of a template, Config-backed and legacy, each once"
	params: {
		template: {type: string, required: true, description: "Specify the template of the config."}
		namespace: #ConfigNamespace
	}
	run: output: config.#ListConfig & {
		$params: {
			template:  params.template.value
			namespace: params.namespace.value
		}
	}
}
