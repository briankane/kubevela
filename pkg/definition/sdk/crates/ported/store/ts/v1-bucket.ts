// bucket, decompiled by structured.DecompileCrate.
import { context, decl, paramRefs, t } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1Bucket = defineComponent({
	name: "bucket",
	description: "v1 bucket. Renders a ConfigMap.",
	params: decl({
		"bucketName": t.string(),
	}),
	workload: {
		type: "autodetects.core.oam.dev",
		resource: configMap({
			metadata: {
				name: ctx.name,
			},
			data: {
				bucket: p.bucketName,
			},
		}),
	},
});
