// notification, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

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
	let read = local("read");
	let req = local("req");
	let secret_ = local("secret");
	let slackBlock = local("slackBlock");
	let slackOption = local("slackOption");
	let slackText = local("slackText");
	let stringValue = local("stringValue");
	WorkflowStepDefinition {
		name: "notification",
		imports: vec!["vela/email", "vela/http", "vela/kube", "vela/util"],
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
			// #NotifyURL is a webhook URL given as is or read from a Secret.
			notifyURL => one_of!(closed(obj! {
				Doc("value") => usage("the url address content in string"),
				"value" => string_type(),
			}), closed(obj! {
				"secretRef" => secretRef.clone(),
			})),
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
		category: "External Integration".into(),
		params: decl(obj! {
			"lark" => param_of(obj! {
			Doc("url") => usage("Specify the the lark url, you can either sepcify it in value or use secretRef"),
			"url" => notifyURL.clone(),
			Doc("message") => usage("Specify the message that you want to sent, refer to [Lark messaging](https://open.feishu.cn/document/ukTMukTMukTM/ucTM5YjL3ETO24yNxkjN#8b0f2a1b)."),
			"message" => obj! {
				Doc("msg_type") => usage("msg_type can be text, post, image, interactive, share_chat, share_user, audio, media, file, sticker"),
				"msg_type" => string_type(),
				Doc("content") => usage("content should be json encode string"),
				"content" => string_type(),
			},
		}).describe("Please fulfill its url and message if you want to send Lark messages").optional(),
			"dingding" => param_of(obj! {
			Doc("url") => usage("Specify the the dingding url, you can either sepcify it in value or use secretRef"),
			"url" => notifyURL.clone(),
			Doc("message") => usage("Specify the message that you want to sent, refer to [dingtalk messaging](https://developers.dingtalk.com/document/robots/custom-robot-access/title-72m-8ag-pqw)"),
			"message" => obj! {
				Doc(optional("text")) => usage("Specify the message content of dingtalk notification"),
				optional("text") => closed(obj! {
					"content" => string_type(),
				}),
				Doc("msgtype") => usage("msgType can be text, link, mardown, actionCard, feedCard"),
				"msgtype" => one_of!("link", "markdown", "actionCard", "feedCard").default("text"),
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
			},
		}).describe("Please fulfill its url and message if you want to send DingTalk messages").optional(),
			"slack" => param_of(obj! {
			Doc("url") => usage("Specify the the slack url, you can either sepcify it in value or use secretRef"),
			"url" => notifyURL.clone(),
			Doc("message") => usage("Specify the message that you want to sent, refer to [slack messaging](https://api.slack.com/reference/messaging/payload)"),
			"message" => obj! {
				Doc("text") => usage("Specify the message text for slack notification"),
				"text" => string_type(),
				optional("blocks") => list_type(slackBlock.clone()),
				optional("attachments") => closed(obj! {
					optional("blocks") => list_type(slackBlock.clone()),
					optional("color") => string_type(),
				}),
				optional("thread_ts") => string_type(),
				Doc(optional("mrkdwn")) => usage("Specify the message text format in markdown for slack notification"),
				optional("mrkdwn") => bool_type().default(true),
			},
		}).describe("Please fulfill its url and message if you want to send Slack messages").optional(),
			"email" => param_of(obj! {
			Doc("from") => usage("Specify the email info that you want to send from"),
			"from" => obj! {
				Doc("address") => usage("Specify the email address that you want to send from"),
				"address" => string_type(),
				Doc(optional("alias")) => usage("The alias is the email alias to show after sending the email"),
				optional("alias") => string_type(),
				Doc("password") => usage("Specify the password of the email, you can either sepcify it in value or use secretRef"),
				"password" => one_of!(closed(obj! {
					Doc("value") => usage("the password content in string"),
					"value" => string_type(),
				}), closed(obj! {
					"secretRef" => secretRef.clone(),
				})),
				Doc("host") => usage("Specify the host of your email"),
				"host" => string_type(),
				Doc("port") => usage("Specify the port of the email host, default to 587"),
				"port" => int_type().default(587),
			},
			Doc("to") => usage("Specify the email address that you want to send to"),
			"to" => list_type(string_type()),
			Doc("content") => usage("Specify the content of the email"),
			"content" => obj! {
				Doc("subject") => usage("Specify the subject of the email"),
				"subject" => string_type(),
				Doc("body") => usage("Specify the context body of the email"),
				"body" => string_type(),
			},
		}).describe("Please fulfill its from, to and content if you want to send email").optional(),
			"timeout" => param_of(duration.clone()).describe("The timeout of HTTP notifications (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.").optional(),
		}).into(),
		run: obj! {
			Let("opts") => obj! {
				If(p("timeout").is_set()) => obj! {
					"timeout" => p("timeout"),
				},
			},
			"ding" => obj! {
				If(p("dingding").is_set()) => obj! {
					embed() => all!(postJSONTo.clone(), obj! {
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
					embed() => all!(postJSONTo.clone(), obj! {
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
					embed() => all!(postJSONTo.clone(), obj! {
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
					Let("pw") => e.get("from").get("password"),
					Let("mail") => obj! {
						"from" => obj! {
							"address" => e.get("from").get("address"),
							If(e.get("from").get("alias").is_set()) => obj! {
								"alias" => e.get("from").get("alias"),
							},
							"host" => e.get("from").get("host"),
							"port" => e.get("from").get("port"),
						},
						"to" => e.get("to"),
						"content" => e.get("content"),
					},
					If(pw.get("value").is_set()) => obj! {
						"send" => all!(EMAIL_SEND_EMAIL, obj! {
							"$params" => all!(mail.clone(), obj! {
								"from" => obj! {
									"password" => pw.get("value"),
								},
							}),
						}),
					},
					If(and(pw.get("secretRef").is_set(), not(pw.get("value").is_set()))) => obj! {
						"secret" => all!(secretString.clone(), obj! {
							ref_ => pw.get("secretRef"),
						}),
						"send" => all!(EMAIL_SEND_EMAIL, obj! {
							"$params" => all!(mail.clone(), obj! {
								"from" => obj! {
									"password" => secret_.get("str"),
								},
							}),
						}),
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
