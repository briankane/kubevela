// retention, decompiled by structured.DecompileCrate.
package cratedemostore110

import io.kubevela.definitions.*

/** v2Retention publishes retention. */
fun v2Retention(): String = definePolicy(
	name = "retention",
	description = "Declares how long this application's buckets retain data.",
	params = decl(obj(
		"days" to paramOf(oneOf(30, intType)).describe("Retention window in days.").default(30),
	)),
)
