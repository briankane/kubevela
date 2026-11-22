// vela-config, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::source::*;

/// vela_config publishes vela-config.
pub fn vela_config() -> String {
	let cfg = hidden("cfg");
	let consumerNamespace = hidden("consumerNamespace");
	SourceDefinition {
		name: "vela-config",
		imports: vec!["vela/velaconfig"],
		description: "Reads a KubeVela Config: its properties, the ConfigTemplate it satisfies, and references to the Secret and named objects that template produced. Output values are never returned, only their references. A Config marked sensitive is refused.".into(),
		schema: obj! {
			Doc("properties") => sensitive(),
			"properties" => any_type(),
			"template" => obj! {
				"name" => string_type(),
				optional("namespace") => string_type(),
			},
			"output" => obj! {
				"apiVersion" => string_type(),
				"kind" => string_type(),
				"name" => string_type(),
				optional("namespace") => string_type(),
			},
			"outputs" => map_type(obj! {
				"apiVersion" => string_type(),
				"kind" => string_type(),
				"name" => string_type(),
				optional("namespace") => string_type(),
			}),
		}.into(),
		storage: obj! {
			"storageTTL" => "5m",
			"onStaleFailure" => "use-stale",
		}.into(),
		params: decl(obj! {
			"name" => t::string().describe("Name of the Config"),
			"namespace" => t::string().describe("Namespace it lives in. Defaults to vela-system.").optional(),
		}).into(),
		run: obj! {
			// Which configs a source may read depends on the namespace of the Application it resolves
			// for, so the resolved value is cached per namespace rather than shared across them.
			consumerNamespace => ctx().get("appNamespace"),
			cfg => all!(VELACONFIG_READ, obj! {
				"$params" => obj! {
					"name" => p("name"),
					If(p("namespace").is_set()) => obj! {
						"namespace" => p("namespace"),
					},
				},
			}),
			"output" => obj! {
				"properties" => cfg.get("$returns").get("properties"),
				"template" => cfg.get("$returns").get("template"),
				"output" => cfg.get("$returns").get("output"),
				"outputs" => cfg.get("$returns").get("outputs"),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
