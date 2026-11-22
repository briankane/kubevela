// read-config, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, ne, not, or, parameterSchema, paramRefs, paramsSchema, rawParam, stringType, t, workflowStepSchema } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(defineWorkflowStep({
	name: "read-config",
	imports: ["vela/config"],
	helpers: {
		"#ConfigName": all(parameterSchema, {
			type: stringType,
			required: true,
			description: "Specify the name of the config.",
		}),
		// A default read from the context is not concrete when the schema is
		// published, so required keeps the parameter listed as required there.
		"#ConfigNamespace": all(parameterSchema, {
			type: stringType,
			default: ctx.namespace,
			required: true,
			description: "Specify the namespace of the config.",
		}),
		// The parameters naming one config.
		"#ConfigParams": all(paramsSchema, {
			name: cue("#ConfigName"),
			namespace: cue("#ConfigNamespace"),
		}),
		// The $params naming one config, from a step's params.
		"#ConfigRef": cue(String.raw`{
	#params:   _
	name:      #params.name.value
	namespace: #params.namespace.value
	...
}`),
		[Let("ConfigStep")]: all(workflowStepSchema, {
			category: "Config Management",
		}),
	},
	with: [cue("ConfigStep")],
	description: "Read a config, whichever holds it: a Config's Secret or a legacy one",
	params: cue("#ConfigParams"),
	run: {
		output: all(cue("config.#ReadConfig"), {
			$params: all(cue("#ConfigRef"), {
				"#params": cue("params"),
			}),
		}),
	},
}));
