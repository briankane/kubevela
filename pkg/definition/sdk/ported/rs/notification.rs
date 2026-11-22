// notification, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// notification publishes notification.
pub fn notification() -> String {
	Def {
		kind: "workflow-step",
		name: "notification",
		imports: vec!["encoding/base64", "encoding/json", "vela/email", "vela/http", "vela/kube", "vela/util"],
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
			// #NotifyURL is a webhook URL given as is or read from a Secret.
			"#NotifyURL" => cue(r#"close({
	// +usage=the url address content in string
	value: string
}) | close({
	secretRef: #SecretRef
})"#),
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
			Let("slackText") => obj! {
				"type" => cue("string"),
				"text" => cue("string"),
				"emoji?" => cue("bool"),
				"verbatim?" => cue("bool"),
			},
			Let("slackOption") => obj! {
				"text" => cue("slackText"),
				"value" => cue("string"),
				"description?" => cue("slackText"),
				"url?" => cue("string"),
			},
			Let("slackBlock") => obj! {
				"type" => cue("string"),
				"block_id?" => cue("string"),
				"elements?" => cue(r#"[...{
	type:       string
	action_id?: string
	url?:       string
	value?:     string
	style?:     string
	text?:      slackText
	confirm?: {
		title:   slackText
		text:    slackText
		confirm: slackText
		deny:    slackText
		style?:  string
	}
	options?: [...slackOption]
	initial_options?: [...slackOption]
	placeholder?:  slackText
	initial_date?: string
	image_url?:    string
	alt_text?:     string
	option_groups?: [...slackOption]
	max_selected_items?: int
	initial_value?:      string
	multiline?:          bool
	min_length?:         int
	max_length?:         int
	dispatch_action_config?: trigger_actions_on?: [...string]
	initial_time?: string
}]"#),
			},
		}),
		spec: obj! {
			"description" => "Send notifications to Email, DingTalk, Slack, Lark or webhook in your workflow.",
			"category" => "External Integration",
			"params" => decl(obj! {
				"lark" => t::cue(r#"{
	// +usage=Specify the the lark url, you can either sepcify it in value or use secretRef
	url: #NotifyURL
	// +usage=Specify the message that you want to sent, refer to [Lark messaging](https://open.feishu.cn/document/ukTMukTMukTM/ucTM5YjL3ETO24yNxkjN#8b0f2a1b).
	message: {
		// +usage=msg_type can be text, post, image, interactive, share_chat, share_user, audio, media, file, sticker
		msg_type: string
		// +usage=content should be json encode string
		content: string
	}
}"#).describe("Please fulfill its url and message if you want to send Lark messages").optional(),
				"dingding" => t::cue(r#"{
	// +usage=Specify the the dingding url, you can either sepcify it in value or use secretRef
	url: #NotifyURL
	// +usage=Specify the message that you want to sent, refer to [dingtalk messaging](https://developers.dingtalk.com/document/robots/custom-robot-access/title-72m-8ag-pqw)
	message: {
		// +usage=Specify the message content of dingtalk notification
		text?: close({
			content: string
		})
		// +usage=msgType can be text, link, mardown, actionCard, feedCard
		msgtype: *"text" | "link" | "markdown" | "actionCard" | "feedCard"
		#link: {
			text?:       string
			title?:      string
			messageUrl?: string
			picUrl?:     string
		}

		link?: #link
		markdown?: close({
			text:  string
			title: string
		})
		at?: close({
			atMobiles?: [...string]
			isAtAll?: bool
		})
		actionCard?: close({
			text:           string
			title:          string
			hideAvatar:     string
			btnOrientation: string
			singleTitle:    string
			singleURL:      string
			btns?: [...close({
				title:     string
				actionURL: string
			})]
		})
		feedCard?: close({
			links: [...#link]
		})
	}
}"#).describe("Please fulfill its url and message if you want to send DingTalk messages").optional(),
				"slack" => t::cue(r#"{
	// +usage=Specify the the slack url, you can either sepcify it in value or use secretRef
	url: #NotifyURL
	// +usage=Specify the message that you want to sent, refer to [slack messaging](https://api.slack.com/reference/messaging/payload)
	message: {
		// +usage=Specify the message text for slack notification
		text: string
		blocks?: [...slackBlock]
		attachments?: close({
			blocks?: [...slackBlock]
			color?: string
		})
		thread_ts?: string
		// +usage=Specify the message text format in markdown for slack notification
		mrkdwn?: *true | bool
	}
}"#).describe("Please fulfill its url and message if you want to send Slack messages").optional(),
				"email" => t::cue(r#"{
	// +usage=Specify the email info that you want to send from
	from: {
		// +usage=Specify the email address that you want to send from
		address: string
		// +usage=The alias is the email alias to show after sending the email
		alias?: string
		// +usage=Specify the password of the email, you can either sepcify it in value or use secretRef
		password: close({
			// +usage=the password content in string
			value: string
		}) | close({
			secretRef: #SecretRef
		})
		// +usage=Specify the host of your email
		host: string
		// +usage=Specify the port of the email host, default to 587
		port: *587 | int
	}
	// +usage=Specify the email address that you want to send to
	to: [...string]
	// +usage=Specify the content of the email
	content: {
		// +usage=Specify the subject of the email
		subject: string
		// +usage=Specify the context body of the email
		body: string
	}
}"#).describe("Please fulfill its from, to and content if you want to send email").optional(),
				"timeout" => t::cue("#Duration").describe("The timeout of HTTP notifications (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.").optional(),
			}),
			"run" => obj! {
				Let("opts") => obj! {
					If(p("timeout").is_set()) => obj! {
						"timeout" => p("timeout"),
					},
				},
				"ding" => cue(r#"{
	if params.dingding.value != _|_ {
		#PostJSONTo & {#url: params.dingding.value.url, #request: body: json.Marshal(params.dingding.value.message), #opts: opts}
	}
}"#),
				"lark" => cue(r#"{
	if params.lark.value != _|_ {
		#PostJSONTo & {#url: params.lark.value.url, #request: body: json.Marshal(params.lark.value.message), #opts: opts}
	}
}"#),
				"slack" => cue(r#"{
	if params.slack.value != _|_ {
		#PostJSONTo & {#url: params.slack.value.url, #request: body: json.Marshal(params.slack.value.message), #opts: opts}
	}
}"#),
				"email0" => obj! {
					If(p("email").is_set()) => obj! {
						Let("e") => p("email"),
						Let("pw") => cue("e.from.password"),
						Let("mail") => obj! {
							"from" => obj! {
								"address" => cue("e.from.address"),
								If(cue("e.from.alias").is_set()) => obj! {
									"alias" => cue("e.from.alias"),
								},
								"host" => cue("e.from.host"),
								"port" => cue("e.from.port"),
							},
							"to" => cue("e.to"),
							"content" => cue("e.content"),
						},
						If(cue("pw.value").is_set()) => obj! {
							"send" => all!(cue("email.#SendEmail"), obj! {
								"$params" => all!(cue("mail"), obj! {
									"from" => obj! {
										"password" => cue("pw.value"),
									},
								}),
							}),
						},
						If(and(cue("pw.secretRef").is_set(), not(cue("pw.value").is_set()))) => obj! {
							"secret" => all!(cue("#SecretString"), obj! {
								"#ref" => cue("pw.secretRef"),
							}),
							"send" => all!(cue("email.#SendEmail"), obj! {
								"$params" => all!(cue("mail"), obj! {
									"from" => obj! {
										"password" => cue("secret.str"),
									},
								}),
							}),
						},
					},
				},
			},
		},
		..Default::default()
	}
	.publish()
}
