// The widget-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1Widget } from "./v1-widget";

const c = new Crate("widget-kit", "1.0.0");
c.line("v1")
	.definition(v1Widget);

console.log(c.publish());
