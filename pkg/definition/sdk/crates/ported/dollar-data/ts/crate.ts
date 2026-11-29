// The dollar-data crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1Note } from "./v1-note";

const c = new Crate("dollar-data", "1.0.0");
c.resource({
	apiVersion: "v1",
	data: {
		json: "{\"$cue\": \"x\"}",
		lower: "$home",
		only: "$",
		ref: "$(context.name)",
		shell: "$HOME",
	},
	kind: "ConfigMap",
	metadata: {
		name: "dollar-data-vars",
		namespace: "vela-system",
	},
});
c.line("v1")
	.definition(v1Note)
	.resource({
		apiVersion: "v1",
		data: {
			args: "$(ARGS) $1",
		},
		kind: "ConfigMap",
		metadata: {
			name: "dollar-data-args",
			namespace: "vela-system",
		},
	});

console.log(c.publish());
