// vela-env, generated from its CUE by structured.GenerateSDK.
import { all, and, boolType, call, Clause, context, cue, decl, Doc, each, eq, For, hidden, If, Let, ne, not, or, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { defineSource } from "../../ts/roles";
import { namespace } from "../../ts/kinds";
import { kube } from "../../ts/source";

const p = paramRefs();
const ctx = context();
const labels = hidden("labels");
const ns = hidden("ns");

console.log(defineSource({
	name: "vela-env",
	imports: ["vela/kube"],
	description: "The KubeVela environment an Application is deployed into - its name, namespace, whether the namespace is a managed env, and the labels and annotations a platform keeps there. Reads the Application's own namespace only.",
	schema: {
		name: stringType,
		namespace: stringType,
		managed: boolType,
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
		[ns]: call(kube.Get, {
			resource: namespace({
				metadata: {
					name: ctx.namespace,
				},
			}),
		}),
		[labels]: cue("*_ns.$returns.metadata.labels | {}"),
		output: {
			name: cue("*_labels[\"namespace.oam.dev/env\"] | context.namespace"),
			namespace: ctx.namespace,
			managed: cue("[if _labels[\"namespace.oam.dev/env\"] != _|_ {true}, false][0]"),
			labels: labels,
			annotations: cue("*_ns.$returns.metadata.annotations | {}"),
		},
	},
}));
