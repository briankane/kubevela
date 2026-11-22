// create-config, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, ne, not, or, parameterSchema, paramRefs, paramsSchema, rawParam, stringType, t, workflowStepSchema } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(defineWorkflowStep({
	name: "create-config",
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
	description: "Create or update a config: a Config the Config controller renders into its Secret, written through the application and garbage-collected with it (a legacy Secret where the cluster does not serve the Config kind)",
	params: all(cue("#ConfigParams"), {
		template: {
			type: stringType,
			description: "Specify the template of the config.",
		},
		config: {
			type: cue("{...}"),
			required: true,
			description: "Specify the content of the config.",
		},
	}),
	run: {
		deploy: all(cue("config.#CreateConfig"), {
			$params: all(cue("#ConfigRef"), {
				"#params": cue("params"),
				[If(p.template.isSet())]: {
					template: p.template,
				},
				config: p.config,
			}),
		}),
	},
}));
