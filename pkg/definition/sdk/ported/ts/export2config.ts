// export2config, generated from its CUE by structured.GenerateSDK.
import { call, cast, context, decl, def, If, parameterSchema, paramOf, paramRefs, stringType, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { configMap } from "../../ts/kinds";
import type { ConfigMap } from "../../ts/k8s";
import { kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const exportCluster = def("ExportCluster");

console.log(defineWorkflowStep({
	name: "export2config",
	imports: ["vela/kube"],
	helpers: {
		[exportCluster]: parameterSchema.with({
			type: stringType,
			default: "",
		}),
	},
	description: "Export data to specified Kubernetes ConfigMap in your workflow.",
	params: decl({
		"configName": t.string().describe("Specify the name of the config map"),
		"namespace": t.string().describe("Specify the namespace of the config map").optional(),
		"data": paramOf({}).describe("Specify the data of config map"),
		"cluster": exportCluster.with({
			description: "Specify the cluster of the config map",
		}),
	}),
	category: "Resource Management",
	run: {
		apply: call(kube.Apply.of<ConfigMap>(), {
			cluster: p.cluster,
			value: cast<ConfigMap>(configMap({
				metadata: {
					namespace: stringType.default(ctx.namespace),
					name: p.configName,
					[If(p.namespace.isSet())]: {
						namespace: p.namespace,
					},
				},
				data: p.data,
			})),
		}),
	},
}));
