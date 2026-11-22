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
	let opts = def("opts");
	let ref_ = def("ref");
	let request = def("request");
	let url = def("url");
	let e = local("e");
	let mail = local("mail");
	let pw = local("pw");
	let req = local("req");
	let secret_ = local("secret");
	let slackText = local("slackText");
	let stringValue = local("stringValue");
	WorkflowStepDefinition {
		name: "notification",
		imports: vec!["encoding/base64", "encoding/json", "vela/email", "vela/http", "vela/kube", "vela/util"],
		helpers: Some(obj! {
			// #SecretRef names a key of a Secret in the step's namespace.
			secretRef => obj! {
				Doc("name") => usage("name is the name of the secret"),
				"name" => string_type(),
				Doc("key") => usage("key is the key in the secret"),
				"key" => string_type(),
			},
			// #Duration is a Go duration string, which the http provider bounds when the step runs.
			duration => all!(string_type(), cue("=~\"^(([0-9]+(\\\\.[0-9]*)?|\\\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$\"")),
			// #NotifyURL is a webhook URL given as is or read from a Secret.
			notifyURL => cue(r#"close({
	// +usage=the url address content in string
	value: string
}) | close({
	secretRef: #SecretRef
})"#),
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
					bt: cue("base64.Decode(null, read.$returns.value.data[#ref.key])").into(),
					..Default::default()
				}),
				"str" => stringValue.get("$returns").get("str"),
			},
			// #PostJSONTo posts #request, a body of JSON, to a URL given as is or read
			// from a Secret; opts adds to the request. The body is passed in a struct so
			// an error in it shows the expression it was built from.
			postJSONTo => obj! {
				url => cue("_"),
				request => cue("{body: _, ...}"),
				opts => cue("{...}"),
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
				optional("elements") => cue(r#"[...{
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
		}.into_value()),
		description: "Send notifications to Email, DingTalk, Slack, Lark or webhook in your workflow.".into(),
		category: "External Integration".into(),
		params: decl(obj! {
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
		}).into(),
		run: obj! {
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
						"send" => all!(cue("email.#SendEmail"), obj! {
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
						"send" => all!(cue("email.#SendEmail"), obj! {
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
