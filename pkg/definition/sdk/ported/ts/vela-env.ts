// vela-env, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";
import { kube } from "../../ts/source";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "source",
	name: "vela-env",
	imports: ["vela/kube"],
	spec: {
		description: "The KubeVela environment an Application is deployed into - its name, namespace, whether the namespace is a managed env, and the labels and annotations a platform keeps there. Reads the Application's own namespace only.",
		schema: {
			name: cue("string"),
			namespace: cue("string"),
			managed: cue("bool"),
			labels: cue(String.raw`{
	[string]: string
}`),
			annotations: cue(String.raw`{
	[string]: string
}`),
		},
		storage: {
			storageTTL: "5m",
			onStaleFailure: "use-stale",
		},
		params: decl({
		}),
		run: {
			_ns: call(kube.Get, {
				resource: {
					apiVersion: "v1",
					kind: "Namespace",
					metadata: {
						name: ctx.namespace,
					},
				},
			}),
			_labels: cue("*_ns.$returns.metadata.labels | {}"),
			output: {
				name: cue("*_labels[\"namespace.oam.dev/env\"] | context.namespace"),
				namespace: ctx.namespace,
				managed: cue("[if _labels[\"namespace.oam.dev/env\"] != _|_ {true}, false][0]"),
				labels: cue("_labels"),
				annotations: cue("*_ns.$returns.metadata.annotations | {}"),
			},
		},
	},
}));
