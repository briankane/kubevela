// webhook, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// webhook publishes webhook.
pub fn webhook() -> String {
	let duration = def("Duration");
	let postJSONTo = def("PostJSONTo");
	let requestTimeout = def("RequestTimeout");
	let secretRef = def("SecretRef");
	let secretString = def("SecretString");
	let opts = def("opts");
	let ref_ = def("ref");
	let request = def("request");
	let url = def("url");
	let data = local("data");
	let read = local("read");
	let req = local("req");
	let secret_ = local("secret");
	let stringValue = local("stringValue");
	WorkflowStepDefinition {
		name: "webhook",
		imports: vec!["vela/builtin", "vela/http", "vela/kube", "vela/util"],
		helpers: Some(obj! {
			// #SecretRef names a key of a Secret in the step's namespace.
			secretRef => obj! {
				Doc("name") => usage("name is the name of the secret"),
				"name" => string_type(),
				Doc("key") => usage("key is the key in the secret"),
				"key" => string_type(),
			},
			// #Duration is a Go duration string, which the http provider bounds when the step runs.
			duration => string_type().matches("^(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$"),
			requestTimeout => all!(parameter_schema(), obj! {
				"type" => duration.clone(),
				"description" => "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.",
			}),
			// #SecretString reads one key of a Secret in the step's namespace, decoded.
			secretString => obj! {
				ref_ => secretRef.clone(),
				"read" => call(KUBE_READ, KubeReadParams {
					value: as_val(secret(obj! {
						"metadata" => obj! {
							"name" => ref_.get("name"),
							"namespace" => ctx().get("namespace"),
						},
					})),
					..Default::default()
				}),
				"stringValue" => call(UTIL_CONVERT_STRING, UtilConvertStringParams {
					bt: as_val(base64::decode(Value::Null, at(read.get("$returns").get("value").get("data"), ref_.get("key")))),
					..Default::default()
				}),
				"str" => stringValue.get("$returns").get("str"),
			},
			// #PostJSONTo posts #request, a body of JSON, to a URL given as is or read
			// from a Secret; opts adds to the request. The body is passed in a struct so
			// an error in it shows the expression it was built from.
			postJSONTo => obj! {
				url => any_type(),
				request => open(obj! {
					"body" => any_type(),
				}),
				opts => object_type(),
				Let("req") => all!(obj! {
					"header" => obj! {
						"Content-Type" => "application/json",
					},
				}, request.clone(), opts.clone()),
				If(url.get("value").is_set()) => obj! {
					"post" => call(HTTP_HTTP_DO, HttpHTTPDoParams {
						method: "POST".into(),
						url: url.get("value").into(),
						request: req.clone().into(),
						..Default::default()
					}),
				},
				If(and(url.get("secretRef").is_set(), not(url.get("value").is_set()))) => obj! {
					"secret" => all!(secretString.clone(), obj! {
						ref_ => url.get("secretRef"),
					}),
					"post" => call(HTTP_HTTP_DO, HttpHTTPDoParams {
						method: "POST".into(),
						url: secret_.get("str").into(),
						request: req.clone().into(),
						..Default::default()
					}),
				},
			},
		}.into_value()),
		description: "Send a POST request to the specified Webhook URL. If no request body is specified, the current Application body will be sent by default.".into(),
		category: "External Intergration".into(),
		params: decl(obj! {
			"url" => param_of(one_of!(closed(obj! {
			"value" => string_type(),
		}), closed(obj! {
			"secretRef" => secretRef.clone(),
		}))).describe("Specify the webhook url"),
			"data" => param_of(object_type()).describe("Specify the data you want to send").optional(),
			"timeout" => requestTimeout.clone(),
		}).into(),
		run: obj! {
			If(and(not(p("url").get("value").is_set()), not(p("url").get("secretRef").is_set()))) => obj! {
				"validateParams" => call(BUILTIN_FAIL, BuiltinFailParams {
					message: "url is required: set url.value or url.secretRef".into(),
					..Default::default()
				}),
			},
			"data" => obj! {
				If(not(p("data").is_set())) => obj! {
					"read" => call(KUBE_READ, KubeReadParams {
						value: as_val(application(obj! {
							"metadata" => obj! {
								"name" => ctx().get("name"),
								"namespace" => ctx().get("namespace"),
							},
						})),
						..Default::default()
					}),
					"value" => json::marshal(read.get("$returns").get("value")),
				},
				If(p("data").is_set()) => obj! {
					"value" => json::marshal(p("data")),
				},
			},
			"webhook" => all!(postJSONTo.clone(), obj! {
				url => p("url"),
				request => obj! {
					"body" => data.get("value"),
				},
				opts => obj! {
					If(p("timeout").is_set()) => obj! {
						"timeout" => p("timeout"),
					},
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
