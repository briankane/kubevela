// raw-config, decompiled by structured.DecompileCrate.
import { context, decl, oneOf, paramOf, paramRefs, stringType } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1RawConfig = defineComponent({
	name: "raw-config",
	description: "Definition shipped as raw YAML rather than CUE.",
	alias: "",
	params: decl({
		"value": paramOf(oneOf("raw", stringType)).describe("Value written into the rendered ConfigMap.").default("raw"),
	}),
	workload: {
		type: "autodetects.core.oam.dev",
		resource: configMap({
			metadata: {
				name: ctx.name,
			},
			data: {
				value: p.value,
				renderedBy: "demo-store-v1-raw-config",
			},
		}),
	},
});
