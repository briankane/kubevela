// The param-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1Meter } from "./v1-meter";
import { v2Dial } from "./v2-dial";

const c = new Crate("param-kit", "1.0.0");
c.parameter("{\n\ttier: *\"standard\" | \"premium\"\n\ttags?: [string]: string\n}");
c.line("v1")
	.definition(v1Meter);
c.line("v2")
	.definition(v2Dial)
	.resource({
		apiVersion: "v1",
		data: {
			line: "v2",
		},
		kind: "ConfigMap",
		metadata: {
			name: "param-kit-v2-config",
		},
	});

console.log(c.publish());
