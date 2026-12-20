// The placement-unmarked crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1Note } from "./v1-note";

const c = new Crate("placement-unmarked", "1.0.0");
c.resource({
	apiVersion: "v1",
	data: {
		role: "config",
	},
	kind: "ConfigMap",
	metadata: {
		name: "placement-unmarked-config",
	},
});
c.line("v1")
	.definition(v1Note);

console.log(c.publish());
