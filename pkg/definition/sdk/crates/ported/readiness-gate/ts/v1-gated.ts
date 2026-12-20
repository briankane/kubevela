// gated, decompiled by structured.DecompileCrate.
import { context, decl, oneOf, paramOf, paramRefs, stringType } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1Gated = defineComponent({
	name: "gated",
	description: "A trivial component that renders a single ConfigMap, installed only once its auxiliary tier is ready.",
	params: decl({
		"message": paramOf(oneOf("hello from the readiness gate", stringType)).describe("message is the value stored in the ConfigMap.").default("hello from the readiness gate"),
	}),
	workload: {
		definition: configMap({}),
		resource: configMap({
			metadata: {
				name: ctx.name,
			},
			data: {
				widget: p.message,
			},
		}),
	},
});
