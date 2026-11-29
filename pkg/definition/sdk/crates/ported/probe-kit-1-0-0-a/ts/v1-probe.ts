// probe, decompiled by structured.DecompileCrate.
import { context, decl, paramRefs } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1Probe = defineComponent({
	name: "probe",
	description: "probe-kit v1 probe (build a).",
	params: decl({
	}),
	workload: {
		type: "autodetects.core.oam.dev",
		resource: configMap({
			metadata: {
				name: ctx.name,
			},
			data: {
				build: "a",
			},
		}),
	},
});
