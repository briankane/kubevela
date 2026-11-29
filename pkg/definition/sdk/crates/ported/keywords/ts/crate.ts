// The keywords crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1Class } from "./v1-class";
import { v1Default } from "./v1-default";
import { v1Fn } from "./v1-fn";
import { v1Match } from "./v1-match";
import { v1Object } from "./v1-object";
import { v1Type } from "./v1-type";
import { v1When } from "./v1-when";

const c = new Crate("keywords", "1.0.0");
c.line("v1")
	.definition(v1Class)
	.definition(v1Default)
	.definition(v1Fn)
	.definition(v1Match)
	.definition(v1Object)
	.definition(v1Type)
	.definition(v1When);

console.log(c.publish());
