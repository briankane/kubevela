// export2config, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, Let, ne, not, or, parameterSchema, paramOf, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { configMap } from "../../ts/kinds";
import { kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const exportCluster = def("ExportCluster");

console.log(defineWorkflowStep({
	name: "export2config",
	imports: ["vela/kube"],
	helpers: {
		[exportCluster]: all(parameterSchema, {
			type: stringType,
			default: "",
		}),
	},
	description: "Export data to specified Kubernetes ConfigMap in your workflow.",
	category: "Resource Management",
	params: decl({
		"configName": t.string().describe("Specify the name of the config map"),
		"namespace": t.string().describe("Specify the namespace of the config map").optional(),
		"data": paramOf({}).describe("Specify the data of config map"),
		"cluster": all(exportCluster, {
			description: "Specify the cluster of the config map",
		}),
	}),
	run: {
		apply: call(kube.Apply, {
			value: configMap({
				metadata: {
					namespace: stringType.default(ctx.namespace),
					name: p.configName,
					[If(p.namespace.isSet())]: {
						namespace: p.namespace,
					},
				},
				data: p.data,
			}),
			cluster: p.cluster,
		}),
	},
}));
