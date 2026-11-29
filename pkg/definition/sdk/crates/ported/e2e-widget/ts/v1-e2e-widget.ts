// e2e-widget, decompiled by structured.DecompileCrate.
import { context, decl, oneOf, paramOf, paramRefs, stringType } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1E2eWidget = defineComponent({
	name: "e2e-widget",
	description: "A trivial component that renders a single ConfigMap, used as an e2e crate fixture.",
	params: decl({
		"message": paramOf(oneOf("hello from e2e-widget", stringType)).describe("message is the value stored in the ConfigMap.").default("hello from e2e-widget"),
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
