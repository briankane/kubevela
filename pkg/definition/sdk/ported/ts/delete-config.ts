// delete-config, generated from its CUE by structured.GenerateSDK.
import { all, anyType, context, def, Let, local, open, parameterSchema, paramRefs, paramsSchema, stringType, workflowStepSchema } from "../../ts/typed";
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
	name: "delete-config",
	imports: ["vela/config"],
	helpers: {
		[configName]: parameterSchema.with({
			type: stringType,
			required: true,
			description: "Specify the name of the config.",
		}),
		// A default read from the context is not concrete when the schema is
		// published, so required keeps the parameter listed as required there.
		[configNamespace]: parameterSchema.with({
			type: stringType,
			default: ctx.namespace,
			required: true,
			description: "Specify the namespace of the config.",
		}),
		// The parameters naming one config.
		[configParams]: paramsSchema.with({
			name: configName,
			namespace: configNamespace,
		}),
		// The $params naming one config, from a step's params.
		[configRef]: open({
			[params]: anyType,
			name: params.name.value,
			namespace: params.namespace.value,
		}),
		[Let("ConfigStep")]: workflowStepSchema.with({
			category: "Config Management",
		}),
	},
	with: [configStep],
	description: "Delete a config: the Config, and with it its Secret and outputs, or the legacy Secret and its outputs",
	params: configParams,
	run: {
		deploy: all(config.DeleteConfig, {
			$params: configRef.with({
				[params]: params_,
			}),
		}),
	},
}));
