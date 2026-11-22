// notification, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val duration = def("Duration")
private val notifyURL = def("NotifyURL")
private val postJSONTo = def("PostJSONTo")
private val secretRef = def("SecretRef")
private val secretString = def("SecretString")
private val opts = def("opts")
private val ref = def("ref")
private val request = def("request")
private val url = def("url")
private val e = local("e")
private val mail = local("mail")
private val pw = local("pw")
private val req = local("req")
private val secret_ = local("secret")
private val slackText = local("slackText")
private val stringValue = local("stringValue")

/** notification publishes notification. */
fun notification(): String = defineWorkflowStep(
	name = "notification",
	imports = listOf("encoding/base64", "encoding/json", "vela/email", "vela/http", "vela/kube", "vela/util"),
	helpers = obj(
		// #SecretRef names a key of a Secret in the step's namespace.
		secretRef to obj(
			Doc("name") to usage("name is the name of the secret"),
			"name" to stringType,
			Doc("key") to usage("key is the key in the secret"),
			"key" to stringType,
		),
		// #Duration is a Go duration string, which the http provider bounds when the step runs.
		duration to all(stringType, cue("=~\"^(([0-9]+(\\\\.[0-9]*)?|\\\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+\$\"")),
		// #NotifyURL is a webhook URL given as is or read from a Secret.
		notifyURL to cue("""close({
	// +usage=the url address content in string
	value: string
}) | close({
	secretRef: #SecretRef
})"""),
		// #SecretString reads one key of a Secret in the step's namespace, decoded.
		secretString to obj(
			ref to secretRef,
			"read" to call(KubeRead, KubeReadParams(
				value = As<Map<String, Val<Any?>>>(secret(obj(
					"metadata" to obj(
						"name" to ref["name"],
						"namespace" to ctx["namespace"],
					),
				))),
			)),
			"stringValue" to call(UtilConvertString, UtilConvertStringParams(
				bt = cue("base64.Decode(null, read.\$returns.value.data[#ref.key])"),
			)),
			"str" to stringValue["\$returns"]["str"],
		),
		// #PostJSONTo posts #request, a body of JSON, to a URL given as is or read
		// from a Secret; opts adds to the request. The body is passed in a struct so
		// an error in it shows the expression it was built from.
		postJSONTo to obj(
			url to cue("_"),
			request to cue("{body: _, ...}"),
			opts to cue("{...}"),
			Let("req") to all(obj(
				"header" to obj(
					"Content-Type" to "application/json",
				),
			), request, opts),
			If(url["value"].isSet()) to obj(
				"post" to call(HttpHTTPDo, HttpHTTPDoParams(
					method = v<String>("POST"),
					url = url["value"],
					request = req,
				)),
			),
			If(and(url["secretRef"].isSet(), not(url["value"].isSet()))) to obj(
				"secret" to all(secretString, obj(
					ref to url["secretRef"],
				)),
				"post" to call(HttpHTTPDo, HttpHTTPDoParams(
					method = v<String>("POST"),
					url = secret_["str"],
					request = req,
				)),
			),
		),
		Let("slackText") to obj(
			"type" to stringType,
			"text" to stringType,
			optional("emoji") to boolType,
			optional("verbatim") to boolType,
		),
		Let("slackOption") to obj(
			"text" to slackText,
			"value" to stringType,
			optional("description") to slackText,
			optional("url") to stringType,
		),
		Let("slackBlock") to obj(
			"type" to stringType,
			optional("block_id") to stringType,
			optional("elements") to cue("""[...{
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
	description = "Send notifications to Email, DingTalk, Slack, Lark or webhook in your workflow.",
	category = "External Integration",
	params = decl(obj(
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
	run = obj(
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
				Let("pw") to e["from"]["password"],
				Let("mail") to obj(
					"from" to obj(
						"address" to e["from"]["address"],
						If(e["from"]["alias"].isSet()) to obj(
							"alias" to e["from"]["alias"],
						),
						"host" to e["from"]["host"],
						"port" to e["from"]["port"],
					),
					"to" to e["to"],
					"content" to e["content"],
				),
				If(pw["value"].isSet()) to obj(
					"send" to all(cue("email.#SendEmail"), obj(
						"\$params" to all(mail, obj(
							"from" to obj(
								"password" to pw["value"],
							),
						)),
					)),
				),
				If(and(pw["secretRef"].isSet(), not(pw["value"].isSet()))) to obj(
					"secret" to all(secretString, obj(
						ref to pw["secretRef"],
					)),
					"send" to all(cue("email.#SendEmail"), obj(
						"\$params" to all(mail, obj(
							"from" to obj(
								"password" to secret_["str"],
							),
						)),
					)),
				),
			),
		),
	),
)
