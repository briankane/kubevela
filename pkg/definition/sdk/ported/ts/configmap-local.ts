// configmap-local, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";
import { kube } from "../../ts/source";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "source",
	name: "configmap-local",
	imports: ["vela/kube"],
	spec: {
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
			_cm: call(kube.Get, {
				cluster: ctx.cluster,
				resource: {
					apiVersion: "v1",
					kind: "ConfigMap",
					metadata: {
						name: p.name,
						namespace: ctx.namespace,
					},
				},
			}),
			output: {
				data: cue("_cm.$returns.data"),
			},
		},
	},
}));
