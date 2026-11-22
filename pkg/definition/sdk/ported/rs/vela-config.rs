// vela-config, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// vela_config publishes vela-config.
pub fn vela_config() -> String {
	SourceDefinition {
		name: "vela-config",
		imports: vec!["vela/velaconfig"],
		description: "Reads a KubeVela Config: its properties, the ConfigTemplate it satisfies, and references to the Secret and named objects that template produced. Output values are never returned, only their references. A Config marked sensitive is refused.".into(),
		schema: obj! {
			Doc("properties") => sensitive(),
			"properties" => cue("_"),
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
			"outputs" => cue(r#"{
	[string]: {
		apiVersion: string
		kind:       string
		name:       string
		namespace?: string
	}
}"#),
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
			"_consumerNamespace" => ctx().get("appNamespace"),
			"_cfg" => all!(cue("velaconfig.#Read"), obj! {
				"$params" => obj! {
					"name" => p("name"),
					If(p("namespace").is_set()) => obj! {
						"namespace" => p("namespace"),
					},
				},
			}),
			"output" => obj! {
				"properties" => cue("_cfg.$returns.properties"),
				"template" => cue("_cfg.$returns.template"),
				"output" => cue("_cfg.$returns.output"),
				"outputs" => cue("_cfg.$returns.outputs"),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
