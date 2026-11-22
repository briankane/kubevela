// export2secret, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// export2secret publishes export2secret.
pub fn export2secret() -> String {
	let exportCluster = def("ExportCluster");
	let data = local("data");
	let registry = local("registry");
	let registryData = local("registryData");
	WorkflowStepDefinition {
		name: "export2secret",
		imports: vec!["vela/kube"],
		helpers: Some(obj! {
			exportCluster => all!(parameter_schema(), obj! {
				"type" => string_type(),
				"default" => "",
			}),
		}.into_value()),
		description: "Export data to Kubernetes Secret in your workflow.".into(),
		category: "Resource Management".into(),
		params: decl(obj! {
			"secretName" => t::string().describe("Specify the name of the secret"),
			"namespace" => t::string().describe("Specify the namespace of the secret").optional(),
			"type" => t::string().describe("Specify the type of the secret").optional(),
			"data" => param_of(obj! {}).describe("Specify the data of secret"),
			"cluster" => all!(exportCluster.clone(), obj! {
				"description" => "Specify the cluster of the secret",
			}),
			"kind" => t::one_of(&["generic", "docker-registry"]).describe("Specify the kind of the secret").default("generic"),
			"dockerRegistry" => param_of(obj! {
			Doc("username") => usage("Specify the username of the docker registry"),
			"username" => string_type(),
			Doc("password") => usage("Specify the password of the docker registry"),
			"password" => string_type(),
			Doc("server") => usage("Specify the server of the docker registry"),
			"server" => string_type().default("https://index.docker.io/v1/"),
		}).describe("Specify the docker data").optional(),
		}).into(),
		run: obj! {
			"secret" => obj! {
				"data" => one_of!(obj! {}).default(p("data")),
				If(and(eq(p("kind"), "docker-registry"), p("dockerRegistry").is_set())) => obj! {
					Let("registry") => p("dockerRegistry"),
					"registryData" => obj! {
						"auths" => obj! {
							key(fmt!("{}", registry.get("server"))) => obj! {
								"username" => registry.get("username"),
								"password" => registry.get("password"),
								"auth" => base64::encode(Value::Null, fmt!("{}:{}", registry.get("username"), registry.get("password"))),
							},
						},
					},
					"data" => obj! {
						".dockerconfigjson" => json::marshal(registryData.clone()),
					},
				},
				"apply" => call(KUBE_APPLY, KubeApplyParams {
					value: as_val(secret(obj! {
						If(and(not(p("type").is_set()), eq(p("kind"), "docker-registry"))) => obj! {
							"type" => "kubernetes.io/dockerconfigjson",
						},
						If(p("type").is_set()) => obj! {
							"type" => p("type"),
						},
						"metadata" => obj! {
							"namespace" => string_type().default(ctx().get("namespace")),
							"name" => p("secretName"),
							If(p("namespace").is_set()) => obj! {
								"namespace" => p("namespace"),
							},
						},
						"stringData" => data.clone(),
					})),
					cluster: p("cluster").into(),
					..Default::default()
				}),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
