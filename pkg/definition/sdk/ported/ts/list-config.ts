// list-config, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, Let, local, ne, not, or, parameterSchema, paramRefs, rawParam, stringType, t, workflowStepSchema } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { config } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const configNamespace = def("ConfigNamespace");
const configStep = local("ConfigStep");

console.log(defineWorkflowStep({
	name: "list-config",
	imports: ["vela/config"],
	helpers: {
		// A default read from the context is not concrete when the schema is
		// published, so required keeps the parameter listed as required there.
		[configNamespace]: all(parameterSchema, {
			type: stringType,
			default: ctx.namespace,
			required: true,
			description: "Specify the namespace of the config.",
		}),
		[Let("ConfigStep")]: all(workflowStepSchema, {
			category: "Config Management",
		}),
	},
	with: [configStep],
	description: "List the configs of a template, Config-backed and legacy, each once",
	params: decl({
		"template": t.string().describe("Specify the template of the config."),
		"namespace": rawParam("#ConfigNamespace"),
	}),
	run: {
		output: call(config.ListConfig, {
			template: p.template,
			namespace: p.namespace,
		}),
	},
}));
