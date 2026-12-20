// gadget, decompiled by structured.DecompileCrate.
import { context, decl, paramRefs, t } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";

const p = paramRefs();
const ctx = context();

export const v1Gadget = defineComponent({
	name: "gadget",
	description: "gadget-kit-inline v1 Gadget custom resource.",
	params: decl({
		"mode": t.enum("eco", "turbo").describe("Gadget mode").default("eco"),
	}),
	workload: {
		type: "autodetects.core.oam.dev",
		resource: {
			apiVersion: "kitinline.example.com/v1alpha1",
			kind: "Gadget",
			metadata: {
				name: ctx.name,
			},
			spec: {
				apiLine: "v1",
				mode: p.mode,
			},
		},
	},
});
