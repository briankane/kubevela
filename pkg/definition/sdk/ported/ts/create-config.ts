// create-config, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "create-config",
	imports: ["vela/config"],
	prelude: String.raw`#ConfigName: definition.#Parameter & {type: string, required: true, description: "Specify the name of the config."}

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
	#params:   _
	name:      #params.name.value
	namespace: #params.namespace.value
	...
}

let ConfigStep = definition.#WorkflowStep & {category: "Config Management"}
`,
	spec: all(cue("ConfigStep"), {
		description: "Create or update a config: a Config the Config controller renders into its Secret, written through the application and garbage-collected with it (a legacy Secret where the cluster does not serve the Config kind)",
		params: cue(String.raw`#ConfigParams & {
	template: {type: string, description: "Specify the template of the config."}
	config: {type: {...}, required: true, description: "Specify the content of the config."}
}`),
		run: {
			deploy: cue(String.raw`config.#CreateConfig & {
	$params: #ConfigRef & {
		#params: params
		if params.template.value != _|_ {
			template: params.template.value
		}
		config: params.config.value
	}
}`),
		},
	}),
}));
