// say, decompiled by structured.DecompileCrate.
import { context, decl, fmt, oneOf, paramOf, paramRefs, stringType } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1Say = defineComponent({
	name: "say",
	description: "Says \"hello\" in üñíçødé, with a\nsecond line and a \\backslash.",
	labels: {
		"custom.definition.oam.dev/emoji": "rocket",
	},
	params: decl({
		"greeting": paramOf(oneOf("héllo \"world\"\n\tand a tab", stringType)).describe("A greeting, in \"quotes\" and üñíçødé, or none at all. Then call(it) or not(it).").default("héllo \"world\"\n\tand a tab"),
	}),
	workload: {
		type: "autodetects.core.oam.dev",
		resource: configMap({
			metadata: {
				name: ctx.name,
			},
			data: {
				greeting: p.greeting,
				"with-dash": fmt`${p.greeting}-x`,
				raw: "no \\(interpolation) here",
			},
		}),
	},
});
