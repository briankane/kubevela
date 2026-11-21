// configmap-local, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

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
			_cm: cue(String.raw`kube.#Get & {
	$params: {
		cluster: context.cluster
		resource: {
			apiVersion: "v1"
			kind:       "ConfigMap"
			metadata: {
				name:      params.name.value
				namespace: context.namespace
			}
		}
	}
}`),
			output: {
				data: cue("_cm.$returns.data"),
			},
		},
	},
}));
