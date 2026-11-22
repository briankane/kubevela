// read-config, generated from its CUE by structured.GenerateSDK.
import { all, and, anyType, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, Let, local, ne, not, open, or, parameterSchema, paramRefs, paramsSchema, rawParam, stringType, t, workflowStepSchema } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { config } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const configName = def("ConfigName");
const configNamespace = def("ConfigNamespace");
const configParams = def("ConfigParams");
const configRef = def("ConfigRef");
const params = def("params");
const configStep = local("ConfigStep");
const params_ = local("params");

console.log(defineWorkflowStep({
	name: "read-config",
	imports: ["vela/config"],
	helpers: {
		[configName]: all(parameterSchema, {
			type: stringType,
			required: true,
			description: "Specify the name of the config.",
		}),
		// A default read from the context is not concrete when the schema is
		// published, so required keeps the parameter listed as required there.
		[configNamespace]: all(parameterSchema, {
			type: stringType,
			default: ctx.namespace,
			required: true,
			description: "Specify the namespace of the config.",
		}),
		// The parameters naming one config.
		[configParams]: all(paramsSchema, {
			name: configName,
			namespace: configNamespace,
		}),
		// The $params naming one config, from a step's params.
		[configRef]: open({
			[params]: anyType,
			name: params.name.value,
			namespace: params.namespace.value,
		}),
		[Let("ConfigStep")]: all(workflowStepSchema, {
			category: "Config Management",
		}),
	},
	with: [configStep],
	description: "Read a config, whichever holds it: a Config's Secret or a legacy one",
	params: configParams,
	run: {
		output: all(config.ReadConfig, {
			$params: all(configRef, {
				[params]: params_,
			}),
		}),
	},
}));
