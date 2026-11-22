// webhook, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// webhook publishes webhook.
pub fn webhook() -> String {
	Def {
		kind: "workflow-step",
		name: "webhook",
		imports: vec!["encoding/base64", "encoding/json", "vela/builtin", "vela/http", "vela/kube", "vela/util"],
		helpers: Some(obj! {
			// #SecretRef names a key of a Secret in the step's namespace.
			"#SecretRef" => obj! {
				Doc("name") => "+usage=name is the name of the secret",
				"name" => cue("string"),
				Doc("key") => "+usage=key is the key in the secret",
				"key" => cue("string"),
			},
			// #Duration is a Go duration string, which the http provider bounds when the step runs.
			"#Duration" => cue("string & =~\"^(([0-9]+(\\\\.[0-9]*)?|\\\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$\""),
			"#RequestTimeout" => all!(cue("definition.#Parameter"), obj! {
				"type" => cue("#Duration"),
				"description" => "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.",
			}),
			// #SecretString reads one key of a Secret in the step's namespace, decoded.
			"#SecretString" => obj! {
				"#ref" => cue("#SecretRef"),
				"read" => call(KUBE_READ, KubeReadParams {
					value: as_val(obj! {
						"apiVersion" => "v1",
						"kind" => "Secret",
						"metadata" => obj! {
							"name" => cue("#ref.name"),
							"namespace" => ctx().get("namespace"),
						},
					}),
					..Default::default()
				}),
				"stringValue" => call(UTIL_CONVERT_STRING, UtilConvertStringParams {
					bt: cue("base64.Decode(null, read.$returns.value.data[#ref.key])").into(),
					..Default::default()
				}),
				"str" => cue("stringValue.$returns.str"),
			},
			// #PostJSONTo posts #request, a body of JSON, to a URL given as is or read
			// from a Secret; opts adds to the request. The body is passed in a struct so
			// an error in it shows the expression it was built from.
			"#PostJSONTo" => obj! {
				"#url" => cue("_"),
				"#request" => cue("{body: _, ...}"),
				"#opts" => cue("{...}"),
				Let("req") => all!(obj! {
					"header" => obj! {
						"Content-Type" => "application/json",
					},
				}, cue("#request"), cue("#opts")),
				If(cue("#url.value").is_set()) => obj! {
					"post" => call(HTTP_HTTP_DO, HttpHTTPDoParams {
						method: "POST".into(),
						url: cue("#url.value").into(),
						request: cue("req").into(),
						..Default::default()
					}),
				},
				If(and(cue("#url.secretRef").is_set(), not(cue("#url.value").is_set()))) => obj! {
					"secret" => all!(cue("#SecretString"), obj! {
						"#ref" => cue("#url.secretRef"),
					}),
					"post" => call(HTTP_HTTP_DO, HttpHTTPDoParams {
						method: "POST".into(),
						url: cue("secret.str").into(),
						request: cue("req").into(),
						..Default::default()
					}),
				},
			},
		}),
		spec: obj! {
			"description" => "Send a POST request to the specified Webhook URL. If no request body is specified, the current Application body will be sent by default.",
			"category" => "External Intergration",
			"params" => decl(obj! {
				"url" => t::cue(r#"close({
	value: string
}) | close({
	secretRef: #SecretRef
})"#).describe("Specify the webhook url"),
				"data" => t::cue("{...}").describe("Specify the data you want to send").optional(),
				"timeout" => raw_param("#RequestTimeout"),
			}),
			"run" => obj! {
				If(and(not(p("url").get("value").is_set()), not(p("url").get("secretRef").is_set()))) => obj! {
					"validateParams" => call(BUILTIN_FAIL, BuiltinFailParams {
						message: "url is required: set url.value or url.secretRef".into(),
						..Default::default()
					}),
				},
				"data" => obj! {
					If(not(p("data").is_set())) => obj! {
						"read" => call(KUBE_READ, KubeReadParams {
							value: as_val(obj! {
								"apiVersion" => "core.oam.dev/v1beta1",
								"kind" => "Application",
								"metadata" => obj! {
									"name" => ctx().get("name"),
									"namespace" => ctx().get("namespace"),
								},
							}),
							..Default::default()
						}),
						"value" => cue("json.Marshal(read.$returns.value)"),
					},
					If(p("data").is_set()) => obj! {
						"value" => cue("json.Marshal(params.data.value)"),
					},
				},
				"webhook" => all!(cue("#PostJSONTo"), obj! {
					"#url" => p("url"),
					"#request" => obj! {
						"body" => cue("data.value"),
					},
					"#opts" => obj! {
						If(p("timeout").is_set()) => obj! {
							"timeout" => p("timeout"),
						},
					},
				}),
			},
		},
		..Default::default()
	}
	.publish()
}
