// notification, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;
use vela_definitions::k8s::{Secret, SecretRef};

/// notification publishes notification.
pub fn notification() -> String {
	let duration = def("Duration");
	let notifyURL = def("NotifyURL");
	let postJSONTo = def("PostJSONTo");
	let secretRef = def("SecretRef");
	let secretString = def("SecretString");
	let link = def("link");
	let opts = def("opts");
	let ref_ = def("ref");
	let request = def("request");
	let url = def("url");
	let e = local("e");
	let mail = local("mail");
	let opts_ = local("opts");
	let pw = local("pw");
	let read = KUBE_READ.of(SecretRef).result("read");
	let req = local("req");
	let secret_ = local("secret");
	let slackBlock = local("slackBlock");
	let slackOption = local("slackOption");
	let slackText = local("slackText");
	let stringValue = UTIL_CONVERT_STRING.result("stringValue");
	WorkflowStepDefinition {
		name: "notification",
		imports: vec!["vela/email", "vela/http", "vela/kube", "vela/util"],
		helpers: Some(obj! {
			// #SecretRef names a key of a Secret in the step's namespace.
			secretRef => obj! {
				"name" => marked(string_type()).usage("name is the name of the secret"),
				"key" => marked(string_type()).usage("key is the key in the secret"),
			},
			// #Duration is a Go duration string, which the http provider bounds when the step runs.
			duration => string_type().matches("^(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$"),
			// #NotifyURL is a webhook URL given as is or read from a Secret.
			notifyURL => one_of!(closed(obj! {
				"value" => marked(string_type()).usage("the url address content in string"),
			}), closed(obj! {
				"secretRef" => secretRef.clone(),
			})),
			// #SecretString reads one key of a Secret in the step's namespace, decoded.
			secretString => obj! {
				ref_ => secretRef.clone(),
				"read" => call(KUBE_READ.of(SecretRef), KubeReadParamsOf::<Secret> {
					value: as_val(secret(obj! {
						"metadata" => obj! {
							"name" => ref_.get("name"),
							"namespace" => ctx().get("namespace"),
						},
					})),
					..Default::default()
				}),
				"stringValue" => call(UTIL_CONVERT_STRING, UtilConvertStringParams {
					bt: as_val(base64::decode(Value::Null, at(read.returns().value().data(), ref_.get("key")))),
					..Default::default()
				}),
				"str" => stringValue.returns().str(),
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
				Let("req") => request.clone().with(obj! {
					"header" => obj! {
						"Content-Type" => "application/json",
					},
				}).with(opts.clone()),
				If(url.get("value").is_set()) => obj! {
					"post" => call(HTTP_HTTP_DO, HttpHTTPDoParams {
						method: "POST".into(),
						url: url.get("value").into(),
						request: req.clone().into(),
						..Default::default()
					}),
				},
				If(and(url.get("secretRef").is_set(), url.get("value").is_unset())) => obj! {
					"secret" => secretString.clone().with(obj! {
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
			Let("slackText") => obj! {
				"type" => string_type(),
				"text" => string_type(),
				optional("emoji") => bool_type(),
				optional("verbatim") => bool_type(),
			},
			Let("slackOption") => obj! {
				"text" => slackText.clone(),
				"value" => string_type(),
				optional("description") => slackText.clone(),
				optional("url") => string_type(),
			},
			Let("slackBlock") => obj! {
				"type" => string_type(),
				optional("block_id") => string_type(),
				optional("elements") => list_type(obj! {
					"type" => string_type(),
					optional("action_id") => string_type(),
					optional("url") => string_type(),
					optional("value") => string_type(),
					optional("style") => string_type(),
					optional("text") => slackText.clone(),
					optional("confirm") => obj! {
						"title" => slackText.clone(),
						"text" => slackText.clone(),
						"confirm" => slackText.clone(),
						"deny" => slackText.clone(),
						optional("style") => string_type(),
					},
					optional("options") => list_type(slackOption.clone()),
					optional("initial_options") => list_type(slackOption.clone()),
					optional("placeholder") => slackText.clone(),
					optional("initial_date") => string_type(),
					optional("image_url") => string_type(),
					optional("alt_text") => string_type(),
					optional("option_groups") => list_type(slackOption.clone()),
					optional("max_selected_items") => int_type(),
					optional("initial_value") => string_type(),
					optional("multiline") => bool_type(),
					optional("min_length") => int_type(),
					optional("max_length") => int_type(),
					optional("dispatch_action_config") => obj! {
						optional("trigger_actions_on") => list_type(string_type()),
					},
					optional("initial_time") => string_type(),
				}),
			},
		}.into_value()),
		description: "Send notifications to Email, DingTalk, Slack, Lark or webhook in your workflow.".into(),
		params: decl(obj! {
			"lark" => param_of(obj! {
			"url" => marked(notifyURL.clone()).usage("Specify the the lark url, you can either sepcify it in value or use secretRef"),
			"message" => marked(obj! {
				"msg_type" => marked(string_type()).usage("msg_type can be text, post, image, interactive, share_chat, share_user, audio, media, file, sticker"),
				"content" => marked(string_type()).usage("content should be json encode string"),
			}).usage("Specify the message that you want to sent, refer to [Lark messaging](https://open.feishu.cn/document/ukTMukTMukTM/ucTM5YjL3ETO24yNxkjN#8b0f2a1b)."),
		}).describe("Please fulfill its url and message if you want to send Lark messages").optional(),
			"dingding" => param_of(obj! {
			"url" => marked(notifyURL.clone()).usage("Specify the the dingding url, you can either sepcify it in value or use secretRef"),
			"message" => marked(obj! {
				optional("text") => marked(closed(obj! {
					"content" => string_type(),
				})).usage("Specify the message content of dingtalk notification"),
				"msgtype" => marked(one_of!("link", "markdown", "actionCard", "feedCard").default("text")).usage("msgType can be text, link, mardown, actionCard, feedCard"),
				link => obj! {
					optional("text") => string_type(),
					optional("title") => string_type(),
					optional("messageUrl") => string_type(),
					optional("picUrl") => string_type(),
				},
				optional("link") => link.clone(),
				optional("markdown") => closed(obj! {
					"text" => string_type(),
					"title" => string_type(),
				}),
				optional("at") => closed(obj! {
					optional("atMobiles") => list_type(string_type()),
					optional("isAtAll") => bool_type(),
				}),
				optional("actionCard") => closed(obj! {
					"text" => string_type(),
					"title" => string_type(),
					"hideAvatar" => string_type(),
					"btnOrientation" => string_type(),
					"singleTitle" => string_type(),
					"singleURL" => string_type(),
					optional("btns") => list_type(closed(obj! {
						"title" => string_type(),
						"actionURL" => string_type(),
					})),
				}),
				optional("feedCard") => closed(obj! {
					"links" => list_type(link.clone()),
				}),
			}).usage("Specify the message that you want to sent, refer to [dingtalk messaging](https://developers.dingtalk.com/document/robots/custom-robot-access/title-72m-8ag-pqw)"),
		}).describe("Please fulfill its url and message if you want to send DingTalk messages").optional(),
			"slack" => param_of(obj! {
			"url" => marked(notifyURL.clone()).usage("Specify the the slack url, you can either sepcify it in value or use secretRef"),
			"message" => marked(obj! {
				"text" => marked(string_type()).usage("Specify the message text for slack notification"),
				optional("blocks") => list_type(slackBlock.clone()),
				optional("attachments") => closed(obj! {
					optional("blocks") => list_type(slackBlock.clone()),
					optional("color") => string_type(),
				}),
				optional("thread_ts") => string_type(),
				optional("mrkdwn") => marked(bool_type().default(true)).usage("Specify the message text format in markdown for slack notification"),
			}).usage("Specify the message that you want to sent, refer to [slack messaging](https://api.slack.com/reference/messaging/payload)"),
		}).describe("Please fulfill its url and message if you want to send Slack messages").optional(),
			"email" => param_of(obj! {
			"from" => marked(obj! {
				"address" => marked(string_type()).usage("Specify the email address that you want to send from"),
				optional("alias") => marked(string_type()).usage("The alias is the email alias to show after sending the email"),
				"password" => marked(one_of!(closed(obj! {
					"value" => marked(string_type()).usage("the password content in string"),
				}), closed(obj! {
					"secretRef" => secretRef.clone(),
				}))).usage("Specify the password of the email, you can either sepcify it in value or use secretRef"),
				"host" => marked(string_type()).usage("Specify the host of your email"),
				"port" => marked(int_type().default(587)).usage("Specify the port of the email host, default to 587"),
			}).usage("Specify the email info that you want to send from"),
			"to" => marked(list_type(string_type())).usage("Specify the email address that you want to send to"),
			"content" => marked(obj! {
				"subject" => marked(string_type()).usage("Specify the subject of the email"),
				"body" => marked(string_type()).usage("Specify the context body of the email"),
			}).usage("Specify the content of the email"),
		}).describe("Please fulfill its from, to and content if you want to send email").optional(),
			"timeout" => param_of(duration.clone()).describe("The timeout of the DingTalk, Lark and Slack notifications (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs. Email notifications do not use it.").optional(),
		}).into(),
		category: "External Integration".into(),
		idempotent: false.into(),
		run: obj! {
			Let("opts") => obj! {
				If(p("timeout").is_set()) => obj! {
					"timeout" => p("timeout"),
				},
			},
			"ding" => obj! {
				If(p("dingding").is_set()) => obj! {
					..postJSONTo.clone().with(obj! {
						url => p("dingding").get("url"),
						request => obj! {
							"body" => json::marshal(p("dingding").get("message")),
						},
						opts => opts_.clone(),
					}),
				},
			},
			"lark" => obj! {
				If(p("lark").is_set()) => obj! {
					..postJSONTo.clone().with(obj! {
						url => p("lark").get("url"),
						request => obj! {
							"body" => json::marshal(p("lark").get("message")),
						},
						opts => opts_.clone(),
					}),
				},
			},
			"slack" => obj! {
				If(p("slack").is_set()) => obj! {
					..postJSONTo.clone().with(obj! {
						url => p("slack").get("url"),
						request => obj! {
							"body" => json::marshal(p("slack").get("message")),
						},
						opts => opts_.clone(),
					}),
				},
			},
			"email0" => obj! {
				If(p("email").is_set()) => obj! {
					Let("e") => p("email"),
					Let("pw") => e.get(["from", "password"]),
					Let("mail") => obj! {
						"from" => obj! {
							"address" => e.get(["from", "address"]),
							If(e.get(["from", "alias"]).is_set()) => obj! {
								"alias" => e.get(["from", "alias"]),
							},
							"host" => e.get(["from", "host"]),
							"port" => e.get(["from", "port"]),
						},
						"to" => e.get("to"),
						"content" => e.get("content"),
					},
					If(pw.get("value").is_set()) => obj! {
						"send" => EMAIL_SEND_EMAIL.call_with(mail.clone().with(obj! {
							"from" => obj! {
								"password" => pw.get("value"),
							},
						})),
					},
					If(and(pw.get("secretRef").is_set(), pw.get("value").is_unset())) => obj! {
						"secret" => secretString.clone().with(obj! {
							ref_ => pw.get("secretRef"),
						}),
						"send" => EMAIL_SEND_EMAIL.call_with(mail.clone().with(obj! {
							"from" => obj! {
								"password" => secret_.get("str"),
							},
						})),
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
