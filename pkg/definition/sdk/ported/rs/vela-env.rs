// vela-env, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::source::*;

/// vela_env publishes vela-env.
pub fn vela_env() -> String {
	let labels = hidden("labels");
	let ns = KUBE_GET.hidden("ns");
	SourceDefinition {
		name: "vela-env",
		imports: vec!["vela/kube"],
		description: "The KubeVela environment an Application is deployed into - its name, namespace, whether the namespace is a managed env, and the labels and annotations a platform keeps there. Reads the Application's own namespace only.".into(),
		params: decl(obj! {
		}).into(),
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
		run: obj! {
			ns => call(KUBE_GET, KubeGetParams {
				resource: as_val(namespace(obj! {
					// The Application's namespace, not the one a component is placed in: the read
					// runs as the controller.
					"metadata" => obj! {
						"name" => ctx().get("appNamespace"),
					},
				})),
				..Default::default()
			}),
			labels => one_of!(obj! {}).default(ns.returns().0.get(["metadata", "labels"])),
			"output" => obj! {
				"name" => one_of!(ctx().get("appNamespace")).default(at(labels.clone(), "namespace.oam.dev/env")),
				"namespace" => ctx().get("appNamespace"),
				"managed" => first_of!(only_if(at(labels.clone(), "namespace.oam.dev/env").is_set(), true), false),
				"labels" => labels.clone(),
				"annotations" => one_of!(obj! {}).default(ns.returns().0.get(["metadata", "annotations"])),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
