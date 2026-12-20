// retention, decompiled by structured.DecompileCrate.
import { context, decl, intType, oneOf, paramOf, paramRefs } from "../../../../ts/typed";
import { definePolicy } from "../../../../ts/roles";

const p = paramRefs();
const ctx = context();

export const v2Retention = definePolicy({
	name: "retention",
	description: "Declares how long this application's buckets retain data.",
	params: decl({
		"days": paramOf(oneOf(30, intType)).describe("Retention window in days.").default(30),
	}),
});
