// The flow-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1FlowConfig } from "./v1-flow-config";
import { v1FlowNote } from "./v1-flow-note";
import { v1FlowTag } from "./v1-flow-tag";

const c = new Crate("flow-kit", "1.0.0");
c.line("v1")
	.definition(v1FlowConfig)
	.definition(v1FlowNote)
	.definition(v1FlowTag);

console.log(c.publish());
