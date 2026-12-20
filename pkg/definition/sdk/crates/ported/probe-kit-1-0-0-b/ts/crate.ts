// The probe-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1Probe } from "./v1-probe";

const c = new Crate("probe-kit", "1.0.0");
c.resource({
	apiVersion: "v1",
	data: {
		build: "b",
	},
	kind: "ConfigMap",
	metadata: {
		name: "probe-kit-build",
	},
});
c.line("v1")
	.definition(v1Probe)
	.resource({
		apiVersion: "v1",
		data: {
			build: "b",
		},
		kind: "ConfigMap",
		metadata: {
			name: "probe-kit-v1-line",
		},
	});

console.log(c.publish());
