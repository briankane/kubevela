// vela-env, generated from its CUE by structured.GenerateSDK.
import { at, boolType, call, context, decl, firstOf, hidden, mapType, oneOf, onlyIf, paramRefs, stringType } from "../../ts/typed";
import { defineSource } from "../../ts/roles";
import { namespace } from "../../ts/kinds";
import { kube } from "../../ts/source";

const p = paramRefs();
const ctx = context();
const labels = hidden("labels");
const ns = kube.Get.hidden("ns");

console.log(defineSource({
	name: "vela-env",
	imports: ["vela/kube"],
	description: "The KubeVela environment an Application is deployed into - its name, namespace, whether the namespace is a managed env, and the labels and annotations a platform keeps there. Reads the Application's own namespace only.",
	params: decl({
	}),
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
	run: {
		[ns]: call(kube.Get, {
			resource: namespace({
				// The Application's namespace, not the one a component is placed in: the read
				// runs as the controller.
				metadata: {
					name: ctx.appNamespace,
				},
			}),
		}),
		[labels]: oneOf({}).default(ns.returns().get("metadata", "labels")),
		output: {
			name: oneOf(ctx.appNamespace).default(at(labels, "namespace.oam.dev/env")),
			namespace: ctx.appNamespace,
			managed: firstOf(onlyIf(at(labels, "namespace.oam.dev/env").isSet(), true), false),
			labels: labels,
			annotations: oneOf({}).default(ns.returns().get("metadata", "annotations")),
		},
	},
}));
