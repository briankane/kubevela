// http-get, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.source.*

private val decoded = def("Decoded")
private val json_ = def("json")
private val text = def("text")
private val yaml_ = def("yaml")
private val contentType = hidden("contentType")
private val res = hidden("res")
private val status = hidden("status")

/** httpGet publishes http-get. */
fun httpGet(): String = defineSource(
	name = "http-get",
	imports = listOf("vela/http"),
	helpers = obj(
		// Text decoded as JSON or YAML when it is marked as such, and kept as a string otherwise.
		decoded to obj(
			text to stringType,
			json_ to boolType,
			yaml_ to boolType,
			"out" to firstOf(each(If(json_), json.unmarshal(text)), each(If(yaml_), yaml.unmarshal(text)), text),
		),
	),
	description = "GETs a URL. The response is parsed when Content-Type says JSON or YAML; a non-2xx fails the source rather than becoming its value.",
	schema = obj(
		"content" to anyType,
		"statusCode" to intType,
	),
	storage = obj(
		"storageTTL" to "5m",
		"onStaleFailure" to "use-stale",
	),
	params = decl(obj(
		"url" to t.string().describe("The URL to GET"),
	)),
	run = obj(
		res to all(HttpGet, obj(
			"\$params" to obj(
				"url" to p("url"),
			),
		)),
		status to res["\$returns"]["statusCode"],
		"errs" to arr(
			each(If(or(lt(status, 200), gt(status, 299))), fmt("GET {} returned {}", p("url"), status)),
		),
		contentType to oneOf("").default(strings.toLower(at(at(res["\$returns"]["header"], "Content-Type"), 0))),
		"output" to obj(
			"statusCode" to status,
			"content" to field(all(decoded, obj(
				text to oneOf("").default(res["\$returns"]["body"]),
				json_ to strings.contains(contentType, "json"),
				yaml_ to or(strings.contains(contentType, "yaml"), strings.contains(contentType, "yml")),
			)), "out"),
		),
	),
)
