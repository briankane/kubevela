// configmap-local, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, hidden, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";
import { defineSource } from "../../ts/roles";
import { configMap } from "../../ts/kinds";
import { kube } from "../../ts/source";

const p = paramRefs();
const ctx = context();
const cm = hidden("cm");

console.log(defineSource({
	name: "configmap-local",
	imports: ["vela/kube"],
	description: "Reads a ConfigMap's data from the Application's own namespace on the cluster being rendered for. Values are strings, as Kubernetes stores them.",
	schema: {
		data: cue(String.raw`{
	[string]: string
}`),
	},
	storage: {
		storageTTL: "5m",
		onStaleFailure: "use-stale",
	},
	params: decl({
		"name": t.string().describe("Name of the ConfigMap, read from the Application's own namespace"),
	}),
	run: {
		[cm]: call(kube.Get, {
			cluster: ctx.cluster,
			resource: configMap({
				metadata: {
					name: p.name,
					namespace: ctx.namespace,
				},
			}),
		}),
		output: {
			data: cm.$returns.data,
		},
	},
}));
