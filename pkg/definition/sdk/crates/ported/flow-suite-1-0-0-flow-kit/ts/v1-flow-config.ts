// flow-config, decompiled by structured.DecompileCrate.
import { call, context, decl, hidden, mapType, paramRefs, stringType, t } from "../../../../ts/typed";
import { defineSource } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";
import { kube } from "../../../../ts/source";

const p = paramRefs();
const ctx = context();
const cm = kube.Get.hidden("cm");

export const v1FlowConfig = defineSource({
	name: "flow-config",
	imports: ["vela/kube"],
	description: "Reads a ConfigMap's data from the Application's own namespace.",
	params: decl({
		"name": t.string().describe("Name of the ConfigMap, read from the Application's own namespace"),
	}),
	schema: {
		data: mapType(stringType),
	},
	storage: {
		storageTTL: "30s",
	},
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
			data: cm.returns().get("data"),
		},
	},
});
