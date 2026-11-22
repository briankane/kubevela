// git-file, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::source::*;

/// git_file publishes git-file.
pub fn git_file() -> String {
	let decoded = def("Decoded");
	let json = def("json");
	let text = def("text");
	let yaml = def("yaml");
	let file = hidden("file");
	let path = hidden("path");
	SourceDefinition {
		name: "git-file",
		imports: vec!["encoding/json", "encoding/yaml", "strings", "vela/registry"],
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
			"errs" => cue(r#"[if params.required.value && !_file.$returns.found {
	"required file \"\(params.path.value)\" is not in registry \"\(params.registry.value)\"; set required: false to read it as an optional file"
}]"#),
			path => p("path"),
			"output" => obj! {
				"found" => file.get("$returns").get("found"),
				"content" => cue(r#"[
	if !_file.$returns.found {null},
	(#Decoded & {
		#text: _file.$returns.content
		#json: strings.HasSuffix(_path, ".json")
		#yaml: strings.HasSuffix(_path, ".yaml") || strings.HasSuffix(_path, ".yml")
	}).out,
][0]"#),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
