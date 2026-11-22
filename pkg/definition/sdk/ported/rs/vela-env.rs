// vela-env, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::source::*;

/// vela_env publishes vela-env.
pub fn vela_env() -> String {
	SourceDefinition {
		name: "vela-env",
		imports: vec!["vela/kube"],
		description: "The KubeVela environment an Application is deployed into - its name, namespace, whether the namespace is a managed env, and the labels and annotations a platform keeps there. Reads the Application's own namespace only.".into(),
		schema: obj! {
			"name" => string_type(),
			"namespace" => string_type(),
			"managed" => bool_type(),
			"labels" => cue(r#"{
	[string]: string
}"#),
			"annotations" => cue(r#"{
	[string]: string
}"#),
		}.into(),
		storage: obj! {
			"storageTTL" => "5m",
			"onStaleFailure" => "use-stale",
		}.into(),
		params: decl(obj! {
		}).into(),
		run: obj! {
			"_ns" => call(KUBE_GET, KubeGetParams {
				resource: KubeGetParamsResource {
					api_version: "v1".into(),
					kind: "Namespace".into(),
					metadata: KubeGetParamsResourceMetadata {
						name: ctx().get("namespace").into(),
						..Default::default()
					}.into(),
					..Default::default()
				}.into(),
				..Default::default()
			}),
			"_labels" => cue("*_ns.$returns.metadata.labels | {}"),
			"output" => obj! {
				"name" => cue("*_labels[\"namespace.oam.dev/env\"] | context.namespace"),
				"namespace" => ctx().get("namespace"),
				"managed" => cue("[if _labels[\"namespace.oam.dev/env\"] != _|_ {true}, false][0]"),
				"labels" => cue("_labels"),
				"annotations" => cue("*_ns.$returns.metadata.annotations | {}"),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
