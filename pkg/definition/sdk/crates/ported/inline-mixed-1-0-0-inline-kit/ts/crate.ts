// The inline-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1Bucket } from "./v1-bucket";

const c = new Crate("inline-kit", "0.1.0");
c.resource({
	apiVersion: "v1",
	data: {
		crateVersion: "0.1.0",
	},
	kind: "ConfigMap",
	metadata: {
		name: "inline-kit-crate-info",
	},
});
c.line("v1")
	.definition(v1Bucket);

console.log(c.publish());
