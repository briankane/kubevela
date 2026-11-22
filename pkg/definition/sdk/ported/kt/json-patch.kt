// json-patch, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** jsonPatch publishes json-patch. */
fun jsonPatch(): String = define(
	kind = "trait",
	name = "json-patch",
	spec = obj(
		"description" to "Patch the output following Json Patch strategy, following RFC 6902.",
		"labels" to obj(
			"ui-hidden" to "true",
		),
		"podDisruptive" to true,
		"appliesTo" to arr(
			"*",
		),
		"params" to decl(obj(
			"operations" to t.cue("[...{...}]"),
		)),
		Doc("patch") to "+patchStrategy=jsonPatch",
		"patch" to obj(
			"operations" to p("operations"),
		),
	),
)
