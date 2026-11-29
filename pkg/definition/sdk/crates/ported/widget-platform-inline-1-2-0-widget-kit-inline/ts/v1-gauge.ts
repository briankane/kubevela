// gauge, decompiled by structured.DecompileCrate.
import { context, decl, fmt, intType, oneOf, paramOf, paramRefs } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1Gauge = defineComponent({
	name: "gauge",
	description: "widget-kit-inline v1 Gauge (added in crate 1.1.0).",
	alias: "",
	params: decl({
		"reading": paramOf(oneOf(50, intType.min(0).max(100))).describe("Gauge reading").default(50),
	}),
	workload: {
		type: "autodetects.core.oam.dev",
		resource: configMap({
			metadata: {
				name: ctx.name,
			},
			data: {
				crate: "widget-kit-inline",
				line: "v1",
				reading: fmt`${p.reading}`,
				since: "1.1.0",
			},
		}),
	},
});
