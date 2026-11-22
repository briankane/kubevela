// configmap-local, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::source::*;

/// configmap_local publishes configmap-local.
pub fn configmap_local() -> String {
	SourceDefinition {
		name: "configmap-local",
		imports: vec!["vela/kube"],
		description: "Reads a ConfigMap's data from the Application's own namespace on the cluster being rendered for. Values are strings, as Kubernetes stores them.".into(),
		schema: obj! {
			"data" => cue(r#"{
	[string]: string
}"#),
		}.into(),
		storage: obj! {
			"storageTTL" => "5m",
			"onStaleFailure" => "use-stale",
		}.into(),
		params: decl(obj! {
			"name" => t::string().describe("Name of the ConfigMap, read from the Application's own namespace"),
		}).into(),
		run: obj! {
			"_cm" => call(KUBE_GET, KubeGetParams {
				cluster: ctx().get("cluster").into(),
				resource: KubeGetParamsResource {
					api_version: "v1".into(),
					kind: "ConfigMap".into(),
					metadata: KubeGetParamsResourceMetadata {
						name: p("name").into(),
						namespace: ctx().get("namespace").into(),
						..Default::default()
					}.into(),
					..Default::default()
				}.into(),
				..Default::default()
			}),
			"output" => obj! {
				"data" => cue("_cm.$returns.data"),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
