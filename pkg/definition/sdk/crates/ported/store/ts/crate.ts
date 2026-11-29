// The store crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1Bucket } from "./v1-bucket";
import { v1Note } from "./v1-note";

const c = new Crate("store", "1.0.0");
c.placement("runtime");
c.resource({
	apiVersion: "v1",
	data: {
		role: "defaults",
	},
	kind: "ConfigMap",
	metadata: {
		name: "store-defaults",
	},
});
c.resource({
	apiVersion: "v1",
	data: {
		role: "admission",
	},
	kind: "ConfigMap",
	metadata: {
		annotations: {
			"resource.oam.dev/placement": "hub",
		},
		name: "store-admission",
	},
});
c.resource({
	apiVersion: "v1",
	data: {
		role: "keep-runtime",
	},
	kind: "ConfigMap",
	metadata: {
		annotations: {
			"resource.oam.dev/placement": "runtime",
		},
		name: "store-keep-runtime",
	},
});
c.line("v1")
	.placement("runtime")
	.definition(v1Bucket)
	.definition(v1Note)
	.resource({
		apiVersion: "v1",
		data: {
			role: "line",
		},
		kind: "ConfigMap",
		metadata: {
			name: "store-v1-line",
		},
	});

console.log(c.publish());
