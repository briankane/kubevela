// The null-defaults crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1Nullable } from "./v1-nullable";

const c = new Crate("null-defaults", "1.0.0");
c.line("v1")
	.definition(v1Nullable);

console.log(c.publish());
