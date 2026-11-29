// bucket, decompiled by structured.DecompileCrate.
import { add, context, decl, paramRefs, t } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1Bucket = defineComponent({
	name: "bucket",
	description: "v1 of the bucket capability: renders a ConfigMap standing in for a storage bucket.",
	params: decl({
		"bucketName": t.string().describe("Name recorded for the bucket. Required, no default."),
		"tier": t.enum("standard", "premium").describe("Optional tier label. The \"*\" marks the default.").default("standard"),
	}),
	outputs: {
		marker: {
			resource: configMap({
				metadata: {
					name: add(ctx.name, "-marker"),
				},
				data: {
					line: "v1",
				},
			}),
		},
	},
	// output is the single main resource the component renders.
	workload: {
		type: "autodetects.core.oam.dev",
		resource: configMap({
			metadata: {
				name: ctx.name,
			},
			data: {
				bucket: p.bucketName,
				// Pinning the line into the rendered object is what makes a v1
				// vs v2 install visible in the cluster without reading labels.
				renderedBy: "demo-store-v1-bucket",
			},
		}),
	},
});
