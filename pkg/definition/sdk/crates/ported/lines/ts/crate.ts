// The lines crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1Thing } from "./v1-thing";
import { v10Thing } from "./v10-thing";
import { v1alpha10Thing } from "./v1alpha10-thing";
import { v2beta3Thing } from "./v2beta3-thing";
import { v3Thing } from "./v3-thing";

const c = new Crate("lines", "2.0.0");
c.placement("hub");
c.resource({
	apiVersion: "v1",
	data: {
		note: "takes the crate's placement",
	},
	kind: "ConfigMap",
	metadata: {
		name: "lines-marker",
	},
});
c.line("v1")
	.definition(v1Thing);
c.line("v10")
	.definition(v10Thing);
c.line("v1alpha10")
	.enabled(false)
	.definition(v1alpha10Thing);
c.line("v2beta3")
	.enabled(false)
	.definition(v2beta3Thing);
c.line("v3")
	.placement("runtime")
	.definition(v3Thing);

console.log(c.publish());
