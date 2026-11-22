// export2secret, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// export2secret publishes export2secret.
pub fn export2secret() -> String {
	Def {
		kind: "workflow-step",
		name: "export2secret",
		imports: vec!["encoding/base64", "encoding/json", "vela/kube"],
		helpers: Some(obj! {
			"#ExportCluster" => all!(cue("definition.#Parameter"), obj! {
				"type" => cue("string"),
				"default" => "",
			}),
		}),
		spec: obj! {
			"description" => "Export data to Kubernetes Secret in your workflow.",
			"category" => "Resource Management",
			"params" => decl(obj! {
				"secretName" => t::string().describe("Specify the name of the secret"),
				"namespace" => t::string().describe("Specify the namespace of the secret").optional(),
				"type" => t::string().describe("Specify the type of the secret").optional(),
				"data" => t::cue("{}").describe("Specify the data of secret"),
				"cluster" => raw_param("#ExportCluster & {description: \"Specify the cluster of the secret\"}"),
				"kind" => t::one_of(&["generic", "docker-registry"]).describe("Specify the kind of the secret").default("generic"),
				"dockerRegistry" => t::cue(r#"{
	// +usage=Specify the username of the docker registry
	username: string
	// +usage=Specify the password of the docker registry
	password: string
	// +usage=Specify the server of the docker registry
	server: *"https://index.docker.io/v1/" | string
}"#).describe("Specify the docker data").optional(),
			}),
			"run" => obj! {
				"secret" => obj! {
					"data" => cue("*params.data.value | {}"),
					If(and(eq(p("kind"), "docker-registry"), p("dockerRegistry").is_set())) => obj! {
						Let("registry") => p("dockerRegistry"),
						"registryData" => obj! {
							"auths" => cue(r#"{
	"\(registry.server)": {
		username: registry.username
		password: registry.password
		auth:     base64.Encode(null, "\(registry.username):\(registry.password)")
	}
}"#),
						},
						"data" => obj! {
							".dockerconfigjson" => cue("json.Marshal(registryData)"),
						},
					},
					"apply" => call(KUBE_APPLY, KubeApplyParams {
						value: as_val(obj! {
							"apiVersion" => "v1",
							"kind" => "Secret",
							If(and(not(p("type").is_set()), eq(p("kind"), "docker-registry"))) => obj! {
								"type" => "kubernetes.io/dockerconfigjson",
							},
							If(p("type").is_set()) => obj! {
								"type" => p("type"),
							},
							"metadata" => obj! {
								"namespace" => cue("*context.namespace | string"),
								"name" => p("secretName"),
								If(p("namespace").is_set()) => obj! {
									"namespace" => p("namespace"),
								},
							},
							"stringData" => cue("data"),
						}),
						cluster: p("cluster").into(),
						..Default::default()
					}),
				},
			},
		},
		..Default::default()
	}
	.publish()
}
