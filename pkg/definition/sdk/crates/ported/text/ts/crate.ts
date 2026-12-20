// The text crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1Say } from "./v1-say";

const c = new Crate("text", "1.0.0-rc.1+build.7");
c.resource({
	apiVersion: "v1",
	data: {
		backslash: "C:\\temp\\new",
		"cue-ish": "x: 1, y: [2, 3]",
		"dollar-brace": "${HOME}",
		empty: "",
		interp: "\\(not.cue) and ${not.shell} and {{not.go}}",
		"key with spaces": "spaced",
		"key.with.dots": "dotted",
		"key/with/slashes": "slashed",
		multi: "line one\n  indented two\nline three with trailing spaces   \n",
		quote: "she said \"hi\" and \\n is not a newline",
		tab: "a\tb",
	},
	kind: "ConfigMap",
	metadata: {
		annotations: {
			note: "üñíçødé ✓ — 日本語 🚀",
		},
		labels: {
			"app.kubernetes.io/name": "text",
		},
		name: "text-strings",
		namespace: "vela-system",
	},
});
c.line("v1")
	.definition(v1Say);

console.log(c.publish());
