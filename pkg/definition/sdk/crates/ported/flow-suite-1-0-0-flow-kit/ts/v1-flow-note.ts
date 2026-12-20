// flow-note, decompiled by structured.DecompileCrate.
import { call, cast, context, decl, mapType, paramOf, paramRefs, stringType, t } from "../../../../ts/typed";
import { defineWorkflowStep } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";
import type { ConfigMap } from "../../../../ts/k8s";
import { kube } from "../../../../ts/providers";

const p = paramRefs();
const ctx = context();

export const v1FlowNote = defineWorkflowStep({
	name: "flow-note",
	imports: ["vela/kube"],
	description: "Applies a ConfigMap in the Application's namespace holding the given data.",
	params: decl({
		"name": t.string().describe("Name of the ConfigMap to apply"),
		"data": paramOf(mapType(stringType)).describe("Data the ConfigMap holds"),
	}),
	run: {
		apply: call(kube.Apply.of<ConfigMap>(), {
			value: cast<ConfigMap>(configMap({
				metadata: {
					name: p.name,
					namespace: ctx.namespace,
				},
				data: p.data,
			})),
		}),
	},
});
