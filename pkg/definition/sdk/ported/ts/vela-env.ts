// vela-env, generated from its CUE by structured.GenerateSDK.
import { all, and, at, boolType, call, Clause, context, cue, decl, Doc, each, eq, firstOf, For, hidden, If, Let, mapType, ne, not, oneOf, or, paramRefs, rawParam, stringType, t } from "../../ts/typed";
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
		labels: mapType(stringType),
		annotations: mapType(stringType),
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
		[labels]: oneOf({}).default(ns.$returns.metadata.labels),
		output: {
			name: oneOf(ctx.namespace).default(at(labels, "namespace.oam.dev/env")),
			namespace: ctx.namespace,
			managed: firstOf(each(If(at(labels, "namespace.oam.dev/env").isSet()), true), false),
			labels: labels,
			annotations: oneOf({}).default(ns.$returns.metadata.annotations),
		},
	},
}));
