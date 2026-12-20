// a-rather-long-definition-name, decompiled by structured.DecompileCrate.
import { context, decl, paramRefs } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1alpha1ARatherLongDefinitionName = defineComponent({
	name: "a-rather-long-definition-name",
	description: "Installed as a name of 76 characters.",
	params: decl({
	}),
	workload: {
		type: "autodetects.core.oam.dev",
		resource: configMap({
			metadata: {
				name: ctx.name,
			},
			data: {
				ok: "yes",
			},
		}),
	},
});
