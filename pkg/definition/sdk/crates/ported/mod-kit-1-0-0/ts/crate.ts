// The mod-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";

const c = new Crate("mod-kit", "1.0.0");
c.line("v1")
	.source({
		name: "mod-defs",
		version: "1.0.0",
	});
c.line("v2")
	.source({
		name: "mod-defs",
		version: "2.0.0",
	});

console.log(c.publish());
