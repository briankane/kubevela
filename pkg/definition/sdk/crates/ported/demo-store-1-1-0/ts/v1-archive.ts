// archive, decompiled by structured.DecompileCrate.
import { context, decl, paramRefs, t } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1Archive = defineComponent({
	name: "archive",
	description: "Cold storage capability, added in crate version 1.1.0.",
	params: decl({
		"name": t.string(),
	}),
	workload: {
		type: "autodetects.core.oam.dev",
		resource: configMap({
			metadata: {
				name: ctx.name,
			},
			data: {
				archive: p.name,
				renderedBy: "demo-store-v1-archive",
			},
		}),
	},
});
