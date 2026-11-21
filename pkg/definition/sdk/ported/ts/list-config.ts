// list-config, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "list-config",
	imports: ["vela/config"],
	prelude: String.raw`// A default read from the context is not concrete when the schema is
// published, so required keeps the parameter listed as required there.
#ConfigNamespace: definition.#Parameter & {type: string, default: context.namespace, required: true, description: "Specify the namespace of the config."}

let ConfigStep = definition.#WorkflowStep & {category: "Config Management"}
`,
	spec: all(cue("ConfigStep"), {
		description: "List the configs of a template, Config-backed and legacy, each once",
		params: decl({
			"template": t.string().describe("Specify the template of the config."),
			"namespace": rawParam("#ConfigNamespace"),
		}),
		run: {
			output: cue(String.raw`config.#ListConfig & {
	$params: {
		template:  params.template.value
		namespace: params.namespace.value
	}
}`),
		},
	}),
}));
