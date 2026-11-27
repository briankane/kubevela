// json-patch, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** jsonPatch publishes json-patch. */
fun jsonPatch(): String = defineTrait(
	name = "json-patch",
	description = "Patch the output following Json Patch strategy, following RFC 6902.",
	labels = obj(
		"ui-hidden" to "true",
	),
	podDisruptive = true,
	appliesTo = arr(
		"*",
	),
	params = decl(obj(
		"operations" to paramOf(listType(objectType)),
	)),
	patch = marked(obj(
		"operations" to p("operations"),
	)).patchStrategy("jsonPatch"),
)
