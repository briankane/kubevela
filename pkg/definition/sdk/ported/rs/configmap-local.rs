// configmap-local, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::source::*;

/// configmap_local publishes configmap-local.
pub fn configmap_local() -> String {
	let cluster = hidden("cluster");
	let cm = KUBE_GET.hidden("cm");
	let namespace = hidden("namespace");
	let onSpoke = hidden("onSpoke");
	SourceDefinition {
		name: "configmap-local",
		imports: vec!["vela/kube"],
		description: "Reads a ConfigMap's data from the Application's own namespace on the hub, or, with from: placement, from the cluster being rendered for. Values are strings, as Kubernetes stores them.".into(),
		params: decl(obj! {
			"name" => t::string().describe("Name of the ConfigMap"),
			"from" => t::one_of(&["hub", "placement"]).describe("Where to read it. hub (the default) reads the Application's own namespace on the hub, wherever the component is placed. placement reads the cluster the component is rendered for: on the hub, the Application's own namespace; on another cluster, the namespace the Application's topology placed the component in.").default("hub"),
		}).into(),
		schema: obj! {
			"data" => map_type(string_type()),
		}.into(),
		storage: obj! {
			"storageTTL" => "5m",
			"onStaleFailure" => "use-stale",
		}.into(),
		run: obj! {
			// On a managed cluster, the placement namespace is one the Application's topology deploys
			// to, which the project is permitted to use. On the hub, a placement namespace could be
			// another project's: the read runs as the controller, so it stays in the Application's own.
			onSpoke => and(and(eq(p("from"), "placement"), ne(ctx().get("cluster"), "local")), ne(ctx().get("cluster"), "")),
			cluster => first_of!(only_if(onSpoke.clone(), ctx().get("cluster")), "local"),
			namespace => first_of!(only_if(onSpoke.clone(), ctx().get("namespace")), ctx().get("appNamespace")),
			cm => call(KUBE_GET, KubeGetParams {
				cluster: cluster.clone().into(),
				resource: as_val(config_map(obj! {
					"metadata" => obj! {
						"name" => p("name"),
						"namespace" => namespace.clone(),
					},
				})),
				..Default::default()
			}),
			"output" => obj! {
				"data" => cm.returns().0.get("data"),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
