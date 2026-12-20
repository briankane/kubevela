// configmap-local, generated from its CUE by structured.GenerateSDK.
import { and, call, context, decl, eq, firstOf, hidden, mapType, ne, onlyIf, paramRefs, stringType, t } from "../../ts/typed";
import { defineSource } from "../../ts/roles";
import { configMap } from "../../ts/kinds";
import { kube } from "../../ts/source";

const p = paramRefs();
const ctx = context();
const cluster = hidden("cluster");
const cm = kube.Get.hidden("cm");
const namespace = hidden("namespace");
const onSpoke = hidden("onSpoke");

console.log(defineSource({
	name: "configmap-local",
	imports: ["vela/kube"],
	description: "Reads a ConfigMap's data from the Application's own namespace on the hub, or, with from: placement, from the cluster being rendered for. Values are strings, as Kubernetes stores them.",
	params: decl({
		"name": t.string().describe("Name of the ConfigMap"),
		"from": t.enum("hub", "placement").describe("Where to read it. hub (the default) reads the Application's own namespace on the hub, wherever the component is placed. placement reads the cluster the component is rendered for: on the hub, the Application's own namespace; on another cluster, the namespace the Application's topology placed the component in.").default("hub"),
	}),
	schema: {
		data: mapType(stringType),
	},
	storage: {
		storageTTL: "5m",
		onStaleFailure: "use-stale",
	},
	run: {
		// On a managed cluster, the placement namespace is one the Application's topology deploys
		// to, which the project is permitted to use. On the hub, a placement namespace could be
		// another project's: the read runs as the controller, so it stays in the Application's own.
		[onSpoke]: and(and(eq(p.from, "placement"), ne(ctx.cluster, "local")), ne(ctx.cluster, "")),
		[cluster]: firstOf(onlyIf(onSpoke, ctx.cluster), "local"),
		[namespace]: firstOf(onlyIf(onSpoke, ctx.namespace), ctx.appNamespace),
		[cm]: call(kube.Get, {
			cluster: cluster,
			resource: configMap({
				metadata: {
					name: p.name,
					namespace: namespace,
				},
			}),
		}),
		output: {
			data: cm.returns().get("data"),
		},
	},
}));
