// delete-config, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "delete-config",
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
		description: "Delete a config: the Config, and with it its Secret and outputs, or the legacy Secret and its outputs",
		params: cue("#ConfigParams"),
		run: {
			deploy: cue("config.#DeleteConfig \u0026 {$params: #ConfigRef \u0026 {#params: params}}"),
		},
	}),
}));
