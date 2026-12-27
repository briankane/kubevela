// export2secret, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;
use vela_definitions::k8s::{Secret, SecretRef};

/// export2secret publishes export2secret.
pub fn export2secret() -> String {
	let exportCluster = def("ExportCluster");
	let place = hidden("place");
	let at_ = local("at");
	let data = local("data");
	let registry = local("registry");
	let registryData = local("registryData");
	WorkflowStepDefinition {
		name: "export2secret",
		imports: vec!["vela/kube"],
		helpers: Some(obj! {
			exportCluster => parameter_schema().with(obj! {
				"type" => string_type(),
				"default" => "",
			}),
		}.into_value()),
		description: "Export data to Kubernetes Secret in your workflow.".into(),
		params: decl(obj! {
			"secretName" => t::string().describe("Specify the name of the secret"),
			"environment" => t::string().describe("The project's environment to use, in place of a namespace").optional(),
			"namespace" => t::string().describe("Specify the namespace of the secret").optional(),
			"type" => t::string().describe("Specify the type of the secret").optional(),
			"data" => param_of(obj! {}).describe("Specify the data of secret"),
			"cluster" => exportCluster.clone().with(obj! {
				"description" => "Specify the cluster of the secret",
			}),
			"kind" => t::one_of(&["generic", "docker-registry"]).describe("Specify the kind of the secret").default("generic"),
			"dockerRegistry" => param_of(obj! {
			"username" => marked(string_type()).usage("Specify the username of the docker registry"),
			"password" => marked(string_type()).usage("Specify the password of the docker registry"),
			"server" => marked(string_type().default("https://index.docker.io/v1/")).usage("Specify the server of the docker registry"),
		}).describe("Specify the docker data").optional(),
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
				"apply" => call(KUBE_APPLY.of(SecretRef), KubeApplyParamsOf::<Secret> {
					cluster: place.get("cluster").into(),
					value: as_val(secret(obj! {
						If(and(p("type").is_unset(), eq(p("kind"), "docker-registry"))) => obj! {
							"type" => "kubernetes.io/dockerconfigjson",
						},
						If(p("type").is_set()) => obj! {
							"type" => p("type"),
						},
						"metadata" => obj! {
							"name" => p("secretName"),
							"namespace" => place.get("namespace"),
						},
						"stringData" => data.clone(),
					})),
					..Default::default()
				}),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
