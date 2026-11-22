// http-get, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// http_get publishes http-get.
pub fn http_get() -> String {
	let decoded = def("Decoded");
	let json = def("json");
	let text = def("text");
	let yaml = def("yaml");
	let contentType = hidden("contentType");
	let res = hidden("res");
	let status = hidden("status");
	SourceDefinition {
		name: "http-get",
		imports: vec!["encoding/json", "encoding/yaml", "strings", "vela/http"],
		helpers: Some(obj! {
			// Text decoded as JSON or YAML when it is marked as such, and kept as a string otherwise.
			decoded => obj! {
				text => string_type(),
				json => bool_type(),
				yaml => bool_type(),
				"out" => cue(r#"[
	if #json {json.Unmarshal(#text)},
	if #yaml {yaml.Unmarshal(#text)},
	#text,
][0]"#),
			},
		}.into_value()),
		description: "GETs a URL. The response is parsed when Content-Type says JSON or YAML; a non-2xx fails the source rather than becoming its value.".into(),
		schema: obj! {
			"content" => any_type(),
			"statusCode" => int_type(),
		}.into(),
		storage: obj! {
			"storageTTL" => "5m",
			"onStaleFailure" => "use-stale",
		}.into(),
		params: decl(obj! {
			"url" => t::string().describe("The URL to GET"),
		}).into(),
		run: obj! {
			res => all!(cue("http.#Get"), obj! {
				"$params" => obj! {
					"url" => p("url"),
				},
			}),
			status => res.get("$returns").get("statusCode"),
			"errs" => cue("[if _status < 200 || _status > 299 {\"GET \\(params.url.value) returned \\(_status)\"}]"),
			contentType => cue("*strings.ToLower(_res.$returns.header[\"Content-Type\"][0]) | \"\""),
			"output" => obj! {
				"statusCode" => status.clone(),
				"content" => cue(r#"(#Decoded & {
	#text: *_res.$returns.body | ""
	#json: strings.Contains(_contentType, "json")
	#yaml: strings.Contains(_contentType, "yaml") || strings.Contains(_contentType, "yml")
}).out"#),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
