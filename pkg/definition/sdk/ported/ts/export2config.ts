// export2config, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();

console.log(defineWorkflowStep({
	name: "export2config",
	imports: ["vela/kube"],
	helpers: {
		"#ExportCluster": all(cue("definition.#Parameter"), {
			type: cue("string"),
			default: "",
		}),
	},
	description: "Export data to specified Kubernetes ConfigMap in your workflow.",
	category: "Resource Management",
	params: decl({
		"configName": t.string().describe("Specify the name of the config map"),
		"namespace": t.string().describe("Specify the namespace of the config map").optional(),
		"data": t.cue("{}").describe("Specify the data of config map"),
		"cluster": rawParam("#ExportCluster \u0026 {description: \"Specify the cluster of the config map\"}"),
	}),
	run: {
		apply: call(kube.Apply, {
			value: {
				apiVersion: "v1",
				kind: "ConfigMap",
				metadata: {
					namespace: cue("*context.namespace | string"),
					name: p.configName,
					[If(p.namespace.isSet())]: {
						namespace: p.namespace,
					},
				},
				data: p.data,
			},
			cluster: p.cluster,
		}),
	},
}));
