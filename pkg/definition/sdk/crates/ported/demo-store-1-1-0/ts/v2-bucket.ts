// bucket, decompiled by structured.DecompileCrate.
import { context, decl, paramRefs, t } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v2Bucket = defineComponent({
	name: "bucket",
	description: "v2 of the bucket capability: renames tier to class and adds a required region.",
	params: decl({
		"bucketName": t.string(),
		"region": t.string().describe("Required in v2 and absent from v1: the breaking change this line\nexists for."),
		"class": t.enum("standard", "premium", "archive").describe("v1's \"tier\" renamed, with a new allowed value.").default("standard"),
	}),
	workload: {
		type: "autodetects.core.oam.dev",
		resource: configMap({
			metadata: {
				name: ctx.name,
			},
			data: {
				bucket: p.bucketName,
				region: p.region,
				class: p.class,
				renderedBy: "demo-store-v2-bucket",
				// Added in 1.1.0. An upgrade rewrites this definition in place.
				crateVersion: "1.1.0",
			},
		}),
	},
});
