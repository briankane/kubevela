// http-get, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val decoded = def("Decoded")
private val json = def("json")
private val text = def("text")
private val yaml = def("yaml")
private val contentType = hidden("contentType")
private val res = hidden("res")
private val status = hidden("status")

/** httpGet publishes http-get. */
fun httpGet(): String = defineSource(
	name = "http-get",
	imports = listOf("encoding/json", "encoding/yaml", "strings", "vela/http"),
	helpers = obj(
		// Text decoded as JSON or YAML when it is marked as such, and kept as a string otherwise.
		decoded to obj(
			text to stringType,
			json to boolType,
			yaml to boolType,
			"out" to cue("""[
	if #json {json.Unmarshal(#text)},
	if #yaml {yaml.Unmarshal(#text)},
	#text,
][0]"""),
		),
	),
	description = "GETs a URL. The response is parsed when Content-Type says JSON or YAML; a non-2xx fails the source rather than becoming its value.",
	schema = obj(
		"content" to cue("_"),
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
		res to all(cue("http.#Get"), obj(
			"\$params" to obj(
				"url" to p("url"),
			),
		)),
		status to res["\$returns"]["statusCode"],
		"errs" to cue("[if _status < 200 || _status > 299 {\"GET \\(params.url.value) returned \\(_status)\"}]"),
		contentType to cue("*strings.ToLower(_res.\$returns.header[\"Content-Type\"][0]) | \"\""),
		"output" to obj(
			"statusCode" to status,
			"content" to cue("(#Decoded & {\n\t#text: *_res.\$returns.body | \"\"\n\t#json: strings.Contains(_contentType, \"json\")\n\t#yaml: strings.Contains(_contentType, \"yaml\") || strings.Contains(_contentType, \"yml\")\n}).out"),
		),
	),
)
