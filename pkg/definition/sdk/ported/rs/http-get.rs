// http-get, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// http_get publishes http-get.
pub fn http_get() -> String {
	Def {
		kind: "source",
		name: "http-get",
		imports: vec!["encoding/json", "encoding/yaml", "strings", "vela/http"],
		helpers: Some(obj! {
			// Text decoded as JSON or YAML when it is marked as such, and kept as a string otherwise.
			"#Decoded" => obj! {
				"#text" => cue("string"),
				"#json" => cue("bool"),
				"#yaml" => cue("bool"),
				"out" => cue(r#"[
	if #json {json.Unmarshal(#text)},
	if #yaml {yaml.Unmarshal(#text)},
	#text,
][0]"#),
			},
		}),
		spec: obj! {
			"description" => "GETs a URL. The response is parsed when Content-Type says JSON or YAML; a non-2xx fails the source rather than becoming its value.",
			"schema" => obj! {
				"content" => cue("_"),
				"statusCode" => cue("int"),
			},
			"storage" => obj! {
				"storageTTL" => "5m",
				"onStaleFailure" => "use-stale",
			},
			"params" => decl(obj! {
				"url" => t::string().describe("The URL to GET"),
			}),
			"run" => obj! {
				"_res" => all!(cue("http.#Get"), obj! {
					"$params" => obj! {
						"url" => p("url"),
					},
				}),
				"_status" => cue("_res.$returns.statusCode"),
				"errs" => cue("[if _status < 200 || _status > 299 {\"GET \\(params.url.value) returned \\(_status)\"}]"),
				"_contentType" => cue("*strings.ToLower(_res.$returns.header[\"Content-Type\"][0]) | \"\""),
				"output" => obj! {
					"statusCode" => cue("_status"),
					"content" => cue(r#"(#Decoded & {
	#text: *_res.$returns.body | ""
	#json: strings.Contains(_contentType, "json")
	#yaml: strings.Contains(_contentType, "yaml") || strings.Contains(_contentType, "yml")
}).out"#),
				},
			},
		},
		..Default::default()
	}
	.publish()
}
