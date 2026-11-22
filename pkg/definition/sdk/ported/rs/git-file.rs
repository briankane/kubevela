// git-file, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::source::*;

/// git_file publishes git-file.
pub fn git_file() -> String {
	let decoded = def("Decoded");
	let json_ = def("json");
	let text = def("text");
	let yaml_ = def("yaml");
	let file = hidden("file");
	let path = hidden("path");
	SourceDefinition {
		name: "git-file",
		imports: vec!["vela/registry"],
		helpers: Some(obj! {
			// Text decoded as JSON or YAML when it is marked as such, and kept as a string otherwise.
			decoded => obj! {
				text => string_type(),
				json_ => bool_type(),
				yaml_ => bool_type(),
				"out" => first_of!(each(If(json_.clone()), json::unmarshal(text.clone())), each(If(yaml_.clone()), yaml::unmarshal(text.clone())), text.clone()),
			},
		}.into_value()),
		description: "Reads a file from a registry configured in this cluster, optionally at a given branch or tag. YAML and JSON are parsed; anything else comes back as a string.".into(),
		schema: obj! {
			"content" => any_type(),
			"found" => bool_type(),
		}.into(),
		storage: obj! {
			"storageTTL" => "30m",
			"onStaleFailure" => "use-stale",
		}.into(),
		params: decl(obj! {
			"registry" => t::string().describe("Name of a registry configured in this cluster"),
			"path" => t::string().describe("Path of the file within that registry"),
			"ref" => t::string().describe("Branch, tag or commit to read at. Defaults to whatever the registry pinned.").optional(),
			"required" => t::bool().describe("Fail resolution when the file is absent. Set false to read an optional file, which then resolves with found: false and content: null.").default(true),
		}).into(),
		run: obj! {
			file => all!(REGISTRY_READ_FILE, obj! {
				"$params" => obj! {
					"registry" => p("registry"),
					"path" => p("path"),
					If(p("ref").is_set()) => obj! {
						"ref" => p("ref"),
					},
				},
			}),
			"errs" => arr![
				each(If(and(p("required"), not(file.get("$returns").get("found")))), fmt!("required file \"{}\" is not in registry \"{}\"; set required: false to read it as an optional file", p("path"), p("registry"))),
			],
			path => p("path"),
			"output" => obj! {
				"found" => file.get("$returns").get("found"),
				"content" => first_of!(each(If(not(file.get("$returns").get("found"))), Value::Null), field!(all!(decoded.clone(), obj! {
					text => file.get("$returns").get("content"),
					json_ => strings::has_suffix(path.clone(), ".json"),
					yaml_ => or(strings::has_suffix(path.clone(), ".yaml"), strings::has_suffix(path.clone(), ".yml")),
				}), "out")),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
