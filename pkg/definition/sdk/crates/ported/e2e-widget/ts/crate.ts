// The e2e-widget crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1E2eWidget } from "./v1-e2e-widget";

const c = new Crate("e2e-widget", "1.0.0");
c.line("v1")
	.definition(v1E2eWidget);

console.log(c.publish());
