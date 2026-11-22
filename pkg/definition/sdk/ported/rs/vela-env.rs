// vela-env, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::source::*;

/// vela_env publishes vela-env.
pub fn vela_env() -> String {
	let labels = hidden("labels");
	let ns = hidden("ns");
	SourceDefinition {
		name: "vela-env",
		imports: vec!["vela/kube"],
		description: "The KubeVela environment an Application is deployed into - its name, namespace, whether the namespace is a managed env, and the labels and annotations a platform keeps there. Reads the Application's own namespace only.".into(),
		schema: obj! {
			"name" => string_type(),
			"namespace" => string_type(),
			"managed" => bool_type(),
			"labels" => map_type(string_type()),
			"annotations" => map_type(string_type()),
		}.into(),
		storage: obj! {
			"storageTTL" => "5m",
			"onStaleFailure" => "use-stale",
		}.into(),
		params: decl(obj! {
		}).into(),
		run: obj! {
			ns => call(KUBE_GET, KubeGetParams {
				resource: as_val(namespace(obj! {
					"metadata" => obj! {
						"name" => ctx().get("namespace"),
					},
				})),
				..Default::default()
			}),
			labels => one_of!(obj! {}).default(ns.get("$returns").get("metadata").get("labels")),
			"output" => obj! {
				"name" => one_of!(ctx().get("namespace")).default(at(labels.clone(), "namespace.oam.dev/env")),
				"namespace" => ctx().get("namespace"),
				"managed" => first_of!(each(If(at(labels.clone(), "namespace.oam.dev/env").is_set()), true), false),
				"labels" => labels.clone(),
				"annotations" => one_of!(obj! {}).default(ns.get("$returns").get("metadata").get("annotations")),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
