// http-get, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::source::*;

/// http_get publishes http-get.
pub fn http_get() -> String {
	let decoded = def("Decoded");
	let json_ = def("json");
	let text = def("text");
	let yaml_ = def("yaml");
	let contentType = hidden("contentType");
	let res = hidden("res");
	let status = hidden("status");
	SourceDefinition {
		name: "http-get",
		imports: vec!["vela/http"],
		helpers: Some(obj! {
			// Text decoded as JSON or YAML when it is marked as such, and kept as a string otherwise.
			decoded => obj! {
				text => string_type(),
				json_ => bool_type(),
				yaml_ => bool_type(),
				"out" => first_of!(each(If(json_.clone()), json::unmarshal(text.clone())), each(If(yaml_.clone()), yaml::unmarshal(text.clone())), text.clone()),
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
			res => all!(HTTP_GET, obj! {
				"$params" => obj! {
					"url" => p("url"),
				},
			}),
			status => res.get("$returns").get("statusCode"),
			"errs" => arr![
				each(If(or(lt(status.clone(), 200), gt(status.clone(), 299))), fmt!("GET {} returned {}", p("url"), status.clone())),
			],
			contentType => one_of!("").default(strings::to_lower(at(at(res.get("$returns").get("header"), "Content-Type"), 0))),
			"output" => obj! {
				"statusCode" => status.clone(),
				"content" => field!(all!(decoded.clone(), obj! {
					text => one_of!("").default(res.get("$returns").get("body")),
					json_ => strings::contains(contentType.clone(), "json"),
					yaml_ => or(strings::contains(contentType.clone(), "yaml"), strings::contains(contentType.clone(), "yml")),
				}), "out"),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
