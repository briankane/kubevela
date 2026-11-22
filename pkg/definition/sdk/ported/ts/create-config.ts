// create-config, generated from its CUE by structured.GenerateSDK.
import { all, and, anyType, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, Let, local, ne, not, objectType, open, or, parameterSchema, paramRefs, paramsSchema, rawParam, stringType, t, workflowStepSchema } from "../../ts/typed";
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
	name: "create-config",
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
	description: "Create or update a config: a Config the Config controller renders into its Secret, written through the application and garbage-collected with it (a legacy Secret where the cluster does not serve the Config kind)",
	params: all(configParams, {
		template: {
			type: stringType,
			description: "Specify the template of the config.",
		},
		config: {
			type: objectType,
			required: true,
			description: "Specify the content of the config.",
		},
	}),
	run: {
		deploy: all(config.CreateConfig, {
			$params: all(configRef, {
				[params]: params_,
				[If(p.template.isSet())]: {
					template: p.template,
				},
				config: p.config,
			}),
		}),
	},
}));
