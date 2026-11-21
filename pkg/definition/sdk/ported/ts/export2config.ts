// export2config, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "export2config",
	imports: ["vela/kube"],
	prelude: String.raw`#ExportCluster: definition.#Parameter & {type: string, default: ""}
`,
	spec: {
		description: "Export data to specified Kubernetes ConfigMap in your workflow.",
		category: "Resource Management",
		params: decl({
			"configName": t.string().describe("Specify the name of the config map"),
			"namespace": t.string().describe("Specify the namespace of the config map").optional(),
			"data": t.cue("{}").describe("Specify the data of config map"),
			"cluster": rawParam("#ExportCluster \u0026 {description: \"Specify the cluster of the config map\"}"),
		}),
		run: {
			apply: cue(String.raw`kube.#Apply & {
	$params: {
		value: {
			apiVersion: "v1"
			kind:       "ConfigMap"
			metadata: {
				namespace: *context.namespace | string
				name:      params.configName.value
				if params.namespace.value != _|_ {
					namespace: params.namespace.value
				}
			}
			data: params.data.value
		}
		cluster: params.cluster.value
	}
}`),
		},
	},
}));
