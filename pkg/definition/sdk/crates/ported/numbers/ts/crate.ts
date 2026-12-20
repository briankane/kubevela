// The numbers crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1Sized } from "./v1-sized";

const c = new Crate("numbers", "1.0.0");
c.resource({
	apiVersion: "v1",
	kind: "ResourceQuota",
	metadata: {
		name: "numbers-limits",
		namespace: "vela-system",
	},
	spec: {
		hard: {
			pods: "10",
		},
	},
});
c.resource({
	apiVersion: "kit.example.com/v1",
	kind: "Numbers",
	metadata: {
		name: "numbers-values",
	},
	spec: {
		big: 9007199254740993n,
		float: 3.14159,
		half: 0.5,
		list: [
			1,
			-1,
			1.5,
			9007199254740993n,
		],
		max: 9223372036854775807n,
		negative: -42,
		tiny: 1e-7,
		wholeFloat: 2,
		zero: 0,
	},
});
c.line("v1")
	.definition(v1Sized);

console.log(c.publish());
