// The placed-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1Note } from "./v1-note";

const c = new Crate("placed-kit", "0.1.0");
c.placement("runtime");
c.resource({
	apiVersion: "v1",
	data: {
		placement: "runtime",
	},
	kind: "ConfigMap",
	metadata: {
		name: "placed-kit-defaults",
		namespace: "default",
	},
});
c.resource({
	apiVersion: "v1",
	data: {
		placement: "hub",
	},
	kind: "ConfigMap",
	metadata: {
		annotations: {
			"resource.oam.dev/placement": "hub",
		},
		name: "placed-kit-admission",
		namespace: "default",
	},
});
c.line("v1")
	.definition(v1Note);

console.log(c.publish());
