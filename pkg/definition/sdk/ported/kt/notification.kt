// notification, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** notification publishes notification. */
fun notification(): String = define(
	kind = "workflow-step",
	name = "notification",
	imports = listOf("encoding/base64", "encoding/json", "vela/email", "vela/http", "vela/kube", "vela/util"),
	helpers = obj(
		// #SecretRef names a key of a Secret in the step's namespace.
		"#SecretRef" to obj(
			Doc("name") to "+usage=name is the name of the secret",
			"name" to cue("string"),
			Doc("key") to "+usage=key is the key in the secret",
			"key" to cue("string"),
		),
		// #Duration is a Go duration string, which the http provider bounds when the step runs.
		"#Duration" to cue("string & =~\"^(([0-9]+(\\\\.[0-9]*)?|\\\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+\$\""),
		// #NotifyURL is a webhook URL given as is or read from a Secret.
		"#NotifyURL" to cue("""close({
	// +usage=the url address content in string
	value: string
}) | close({
	secretRef: #SecretRef
})"""),
		// #SecretString reads one key of a Secret in the step's namespace, decoded.
		"#SecretString" to obj(
			"#ref" to cue("#SecretRef"),
			"read" to call(KubeRead, KubeReadParams(
				value = As<Map<String, Val<Any?>>>(obj(
					"apiVersion" to "v1",
					"kind" to "Secret",
					"metadata" to obj(
						"name" to cue("#ref.name"),
						"namespace" to ctx["namespace"],
					),
				)),
			)),
			"stringValue" to call(UtilConvertString, UtilConvertStringParams(
				bt = cue("base64.Decode(null, read.\$returns.value.data[#ref.key])"),
			)),
			"str" to cue("stringValue.\$returns.str"),
		),
		// #PostJSONTo posts #request, a body of JSON, to a URL given as is or read
		// from a Secret; opts adds to the request. The body is passed in a struct so
		// an error in it shows the expression it was built from.
		"#PostJSONTo" to obj(
			"#url" to cue("_"),
			"#request" to cue("{body: _, ...}"),
			"#opts" to cue("{...}"),
			Let("req") to all(obj(
				"header" to obj(
					"Content-Type" to "application/json",
				),
			), cue("#request"), cue("#opts")),
			If(cue("#url.value").isSet()) to obj(
				"post" to call(HttpHTTPDo, HttpHTTPDoParams(
					method = v<String>("POST"),
					url = cue("#url.value"),
					request = cue("req"),
				)),
			),
			If(and(cue("#url.secretRef").isSet(), not(cue("#url.value").isSet()))) to obj(
				"secret" to all(cue("#SecretString"), obj(
					"#ref" to cue("#url.secretRef"),
				)),
				"post" to call(HttpHTTPDo, HttpHTTPDoParams(
					method = v<String>("POST"),
					url = cue("secret.str"),
					request = cue("req"),
				)),
			),
		),
		Let("slackText") to obj(
			"type" to cue("string"),
			"text" to cue("string"),
			"emoji?" to cue("bool"),
			"verbatim?" to cue("bool"),
		),
		Let("slackOption") to obj(
			"text" to cue("slackText"),
			"value" to cue("string"),
			"description?" to cue("slackText"),
			"url?" to cue("string"),
		),
		Let("slackBlock") to obj(
			"type" to cue("string"),
			"block_id?" to cue("string"),
			"elements?" to cue("""[...{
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
}]"""),
		),
	),
	spec = obj(
		"description" to "Send notifications to Email, DingTalk, Slack, Lark or webhook in your workflow.",
		"category" to "External Integration",
		"params" to decl(obj(
			"lark" to t.cue("""{
	// +usage=Specify the the lark url, you can either sepcify it in value or use secretRef
	url: #NotifyURL
	// +usage=Specify the message that you want to sent, refer to [Lark messaging](https://open.feishu.cn/document/ukTMukTMukTM/ucTM5YjL3ETO24yNxkjN#8b0f2a1b).
	message: {
		// +usage=msg_type can be text, post, image, interactive, share_chat, share_user, audio, media, file, sticker
		msg_type: string
		// +usage=content should be json encode string
		content: string
	}
}""").describe("Please fulfill its url and message if you want to send Lark messages").optional(),
			"dingding" to t.cue("""{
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
}""").describe("Please fulfill its url and message if you want to send DingTalk messages").optional(),
			"slack" to t.cue("""{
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
}""").describe("Please fulfill its url and message if you want to send Slack messages").optional(),
			"email" to t.cue("""{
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
}""").describe("Please fulfill its from, to and content if you want to send email").optional(),
			"timeout" to t.cue("#Duration").describe("The timeout of HTTP notifications (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.").optional(),
		)),
		"run" to obj(
			Let("opts") to obj(
				If(p("timeout").isSet()) to obj(
					"timeout" to p("timeout"),
				),
			),
			"ding" to cue("""{
	if params.dingding.value != _|_ {
		#PostJSONTo & {#url: params.dingding.value.url, #request: body: json.Marshal(params.dingding.value.message), #opts: opts}
	}
}"""),
			"lark" to cue("""{
	if params.lark.value != _|_ {
		#PostJSONTo & {#url: params.lark.value.url, #request: body: json.Marshal(params.lark.value.message), #opts: opts}
	}
}"""),
			"slack" to cue("""{
	if params.slack.value != _|_ {
		#PostJSONTo & {#url: params.slack.value.url, #request: body: json.Marshal(params.slack.value.message), #opts: opts}
	}
}"""),
			"email0" to obj(
				If(p("email").isSet()) to obj(
					Let("e") to p("email"),
					Let("pw") to cue("e.from.password"),
					Let("mail") to obj(
						"from" to obj(
							"address" to cue("e.from.address"),
							If(cue("e.from.alias").isSet()) to obj(
								"alias" to cue("e.from.alias"),
							),
							"host" to cue("e.from.host"),
							"port" to cue("e.from.port"),
						),
						"to" to cue("e.to"),
						"content" to cue("e.content"),
					),
					If(cue("pw.value").isSet()) to obj(
						"send" to all(cue("email.#SendEmail"), obj(
							"\$params" to all(cue("mail"), obj(
								"from" to obj(
									"password" to cue("pw.value"),
								),
							)),
						)),
					),
					If(and(cue("pw.secretRef").isSet(), not(cue("pw.value").isSet()))) to obj(
						"secret" to all(cue("#SecretString"), obj(
							"#ref" to cue("pw.secretRef"),
						)),
						"send" to all(cue("email.#SendEmail"), obj(
							"\$params" to all(cue("mail"), obj(
								"from" to obj(
									"password" to cue("secret.str"),
								),
							)),
						)),
					),
				),
			),
		),
	),
)
