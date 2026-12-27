// export2config, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;
use vela_definitions::k8s::{ConfigMap, ConfigMapRef};

/// export2config publishes export2config.
pub fn export2config() -> String {
	let exportCluster = def("ExportCluster");
	let place = hidden("place");
	let at_ = local("at");
	WorkflowStepDefinition {
		name: "export2config",
		imports: vec!["vela/kube"],
		helpers: Some(obj! {
			exportCluster => parameter_schema().with(obj! {
				"type" => string_type(),
				"default" => "",
			}),
		}.into_value()),
		description: "Export data to specified Kubernetes ConfigMap in your workflow.".into(),
		params: decl(obj! {
			"configName" => t::string().describe("Specify the name of the config map"),
			"environment" => t::string().describe("The project's environment to use, in place of a namespace").optional(),
			"namespace" => t::string().describe("Specify the namespace of the config map").optional(),
			"data" => param_of(obj! {}).describe("Specify the data of config map"),
			"cluster" => exportCluster.clone().with(obj! {
				"description" => "Specify the cluster of the config map",
			}),
		}).into(),
		category: "Resource Management".into(),
		idempotent: true.into(),
		run: obj! {
			// The environment's namespace and cluster, or those given.
			place => obj! {
				If(p("environment").is_unset()) => obj! {
					"namespace" => or_else(p("namespace"), ctx().get("namespace")),
					"cluster" => p("cluster"),
				},
				If(p("environment").is_set()) => obj! {
					Let("at") => or_else(at(ctx().get(["project", "environments"]), p("environment")), fail(fmt!("the project has no environment {}", p("environment")))),
					"namespace" => at_.get("namespace"),
					"cluster" => first_of!(only_if(and(eq(p("cluster"), ""), eq(len(at_.get("clusters")), 1)), at(at_.get("clusters"), 0)), only_if(eq(p("cluster"), ""), fail(fmt!("environment {} is on several clusters: set cluster", p("environment")))), only_if(list::contains(at_.get("clusters"), p("cluster")), p("cluster")), fail(fmt!("environment {} is not on cluster {}", p("environment"), p("cluster")))),
				},
			},
			"apply" => call(KUBE_APPLY.of(ConfigMapRef), KubeApplyParamsOf::<ConfigMap> {
				cluster: place.get("cluster").into(),
				value: as_val(config_map(obj! {
					"metadata" => obj! {
						"name" => p("configName"),
						"namespace" => place.get("namespace"),
					},
					"data" => p("data"),
				})),
				..Default::default()
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
