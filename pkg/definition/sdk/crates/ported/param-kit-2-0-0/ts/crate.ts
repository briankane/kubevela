// The param-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1Meter } from "./v1-meter";

const c = new Crate("param-kit", "2.0.0");
c.line("v1")
	.definition(v1Meter);

console.log(c.publish());
