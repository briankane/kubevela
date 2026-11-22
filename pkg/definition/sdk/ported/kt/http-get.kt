// http-get, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** httpGet publishes http-get. */
fun httpGet(): String = define(
	kind = "source",
	name = "http-get",
	imports = listOf("encoding/json", "encoding/yaml", "strings", "vela/http"),
	helpers = obj(
		// Text decoded as JSON or YAML when it is marked as such, and kept as a string otherwise.
		"#Decoded" to obj(
			"#text" to cue("string"),
			"#json" to cue("bool"),
			"#yaml" to cue("bool"),
			"out" to cue("""[
	if #json {json.Unmarshal(#text)},
	if #yaml {yaml.Unmarshal(#text)},
	#text,
][0]"""),
		),
	),
	spec = obj(
		"description" to "GETs a URL. The response is parsed when Content-Type says JSON or YAML; a non-2xx fails the source rather than becoming its value.",
		"schema" to obj(
			"content" to cue("_"),
			"statusCode" to cue("int"),
		),
		"storage" to obj(
			"storageTTL" to "5m",
			"onStaleFailure" to "use-stale",
		),
		"params" to decl(obj(
			"url" to t.string().describe("The URL to GET"),
		)),
		"run" to obj(
			"_res" to all(cue("http.#Get"), obj(
				"\$params" to obj(
					"url" to p("url"),
				),
			)),
			"_status" to cue("_res.\$returns.statusCode"),
			"errs" to cue("[if _status < 200 || _status > 299 {\"GET \\(params.url.value) returned \\(_status)\"}]"),
			"_contentType" to cue("*strings.ToLower(_res.\$returns.header[\"Content-Type\"][0]) | \"\""),
			"output" to obj(
				"statusCode" to cue("_status"),
				"content" to cue("(#Decoded & {\n\t#text: *_res.\$returns.body | \"\"\n\t#json: strings.Contains(_contentType, \"json\")\n\t#yaml: strings.Contains(_contentType, \"yaml\") || strings.Contains(_contentType, \"yml\")\n}).out"),
			),
		),
	),
)
