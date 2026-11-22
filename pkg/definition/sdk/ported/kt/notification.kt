// notification, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val duration = def("Duration")
private val notifyURL = def("NotifyURL")
private val postJSONTo = def("PostJSONTo")
private val secretRef = def("SecretRef")
private val secretString = def("SecretString")
private val link = def("link")
private val opts = def("opts")
private val ref = def("ref")
private val request = def("request")
private val url = def("url")
private val e = local("e")
private val mail = local("mail")
private val opts_ = local("opts")
private val pw = local("pw")
private val read = local("read")
private val req = local("req")
private val secret_ = local("secret")
private val slackBlock = local("slackBlock")
private val slackOption = local("slackOption")
private val slackText = local("slackText")
private val stringValue = local("stringValue")

/** notification publishes notification. */
fun notification(): String = defineWorkflowStep(
	name = "notification",
	imports = listOf("vela/email", "vela/http", "vela/kube", "vela/util"),
	helpers = obj(
		// #SecretRef names a key of a Secret in the step's namespace.
		secretRef to obj(
			Doc("name") to usage("name is the name of the secret"),
			"name" to stringType,
			Doc("key") to usage("key is the key in the secret"),
			"key" to stringType,
		),
		// #Duration is a Go duration string, which the http provider bounds when the step runs.
		duration to stringType.matches("^(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+\$"),
		// #NotifyURL is a webhook URL given as is or read from a Secret.
		notifyURL to oneOf(closed(obj(
			Doc("value") to usage("the url address content in string"),
			"value" to stringType,
		)), closed(obj(
			"secretRef" to secretRef,
		))),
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
				bt = As<Any?>(base64.decode(null, at(read["\$returns"]["value"]["data"], ref["key"]))),
			)),
			"str" to stringValue["\$returns"]["str"],
		),
		// #PostJSONTo posts #request, a body of JSON, to a URL given as is or read
		// from a Secret; opts adds to the request. The body is passed in a struct so
		// an error in it shows the expression it was built from.
		postJSONTo to obj(
			url to anyType,
			request to open(obj(
				"body" to anyType,
			)),
			opts to objectType,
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
			optional("elements") to listType(obj(
				"type" to stringType,
				optional("action_id") to stringType,
				optional("url") to stringType,
				optional("value") to stringType,
				optional("style") to stringType,
				optional("text") to slackText,
				optional("confirm") to obj(
					"title" to slackText,
					"text" to slackText,
					"confirm" to slackText,
					"deny" to slackText,
					optional("style") to stringType,
				),
				optional("options") to listType(slackOption),
				optional("initial_options") to listType(slackOption),
				optional("placeholder") to slackText,
				optional("initial_date") to stringType,
				optional("image_url") to stringType,
				optional("alt_text") to stringType,
				optional("option_groups") to listType(slackOption),
				optional("max_selected_items") to intType,
				optional("initial_value") to stringType,
				optional("multiline") to boolType,
				optional("min_length") to intType,
				optional("max_length") to intType,
				optional("dispatch_action_config") to obj(
					optional("trigger_actions_on") to listType(stringType),
				),
				optional("initial_time") to stringType,
			)),
		),
	),
	description = "Send notifications to Email, DingTalk, Slack, Lark or webhook in your workflow.",
	category = "External Integration",
	params = decl(obj(
		"lark" to paramOf(obj(
			Doc("url") to usage("Specify the the lark url, you can either sepcify it in value or use secretRef"),
			"url" to notifyURL,
			Doc("message") to usage("Specify the message that you want to sent, refer to [Lark messaging](https://open.feishu.cn/document/ukTMukTMukTM/ucTM5YjL3ETO24yNxkjN#8b0f2a1b)."),
			"message" to obj(
				Doc("msg_type") to usage("msg_type can be text, post, image, interactive, share_chat, share_user, audio, media, file, sticker"),
				"msg_type" to stringType,
				Doc("content") to usage("content should be json encode string"),
				"content" to stringType,
			),
		)).describe("Please fulfill its url and message if you want to send Lark messages").optional(),
		"dingding" to paramOf(obj(
			Doc("url") to usage("Specify the the dingding url, you can either sepcify it in value or use secretRef"),
			"url" to notifyURL,
			Doc("message") to usage("Specify the message that you want to sent, refer to [dingtalk messaging](https://developers.dingtalk.com/document/robots/custom-robot-access/title-72m-8ag-pqw)"),
			"message" to obj(
				Doc(optional("text")) to usage("Specify the message content of dingtalk notification"),
				optional("text") to closed(obj(
					"content" to stringType,
				)),
				Doc("msgtype") to usage("msgType can be text, link, mardown, actionCard, feedCard"),
				"msgtype" to oneOf("link", "markdown", "actionCard", "feedCard").default("text"),
				link to obj(
					optional("text") to stringType,
					optional("title") to stringType,
					optional("messageUrl") to stringType,
					optional("picUrl") to stringType,
				),
				optional("link") to link,
				optional("markdown") to closed(obj(
					"text" to stringType,
					"title" to stringType,
				)),
				optional("at") to closed(obj(
					optional("atMobiles") to listType(stringType),
					optional("isAtAll") to boolType,
				)),
				optional("actionCard") to closed(obj(
					"text" to stringType,
					"title" to stringType,
					"hideAvatar" to stringType,
					"btnOrientation" to stringType,
					"singleTitle" to stringType,
					"singleURL" to stringType,
					optional("btns") to listType(closed(obj(
						"title" to stringType,
						"actionURL" to stringType,
					))),
				)),
				optional("feedCard") to closed(obj(
					"links" to listType(link),
				)),
			),
		)).describe("Please fulfill its url and message if you want to send DingTalk messages").optional(),
		"slack" to paramOf(obj(
			Doc("url") to usage("Specify the the slack url, you can either sepcify it in value or use secretRef"),
			"url" to notifyURL,
			Doc("message") to usage("Specify the message that you want to sent, refer to [slack messaging](https://api.slack.com/reference/messaging/payload)"),
			"message" to obj(
				Doc("text") to usage("Specify the message text for slack notification"),
				"text" to stringType,
				optional("blocks") to listType(slackBlock),
				optional("attachments") to closed(obj(
					optional("blocks") to listType(slackBlock),
					optional("color") to stringType,
				)),
				optional("thread_ts") to stringType,
				Doc(optional("mrkdwn")) to usage("Specify the message text format in markdown for slack notification"),
				optional("mrkdwn") to boolType.default(true),
			),
		)).describe("Please fulfill its url and message if you want to send Slack messages").optional(),
		"email" to paramOf(obj(
			Doc("from") to usage("Specify the email info that you want to send from"),
			"from" to obj(
				Doc("address") to usage("Specify the email address that you want to send from"),
				"address" to stringType,
				Doc(optional("alias")) to usage("The alias is the email alias to show after sending the email"),
				optional("alias") to stringType,
				Doc("password") to usage("Specify the password of the email, you can either sepcify it in value or use secretRef"),
				"password" to oneOf(closed(obj(
					Doc("value") to usage("the password content in string"),
					"value" to stringType,
				)), closed(obj(
					"secretRef" to secretRef,
				))),
				Doc("host") to usage("Specify the host of your email"),
				"host" to stringType,
				Doc("port") to usage("Specify the port of the email host, default to 587"),
				"port" to intType.default(587),
			),
			Doc("to") to usage("Specify the email address that you want to send to"),
			"to" to listType(stringType),
			Doc("content") to usage("Specify the content of the email"),
			"content" to obj(
				Doc("subject") to usage("Specify the subject of the email"),
				"subject" to stringType,
				Doc("body") to usage("Specify the context body of the email"),
				"body" to stringType,
			),
		)).describe("Please fulfill its from, to and content if you want to send email").optional(),
		"timeout" to paramOf(duration).describe("The timeout of HTTP notifications (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.").optional(),
	)),
	run = obj(
		Let("opts") to obj(
			If(p("timeout").isSet()) to obj(
				"timeout" to p("timeout"),
			),
		),
		"ding" to obj(
			If(p("dingding").isSet()) to obj(
				embed() to all(postJSONTo, obj(
					url to p("dingding")["url"],
					request to obj(
						"body" to json.marshal(p("dingding")["message"]),
					),
					opts to opts_,
				)),
			),
		),
		"lark" to obj(
			If(p("lark").isSet()) to obj(
				embed() to all(postJSONTo, obj(
					url to p("lark")["url"],
					request to obj(
						"body" to json.marshal(p("lark")["message"]),
					),
					opts to opts_,
				)),
			),
		),
		"slack" to obj(
			If(p("slack").isSet()) to obj(
				embed() to all(postJSONTo, obj(
					url to p("slack")["url"],
					request to obj(
						"body" to json.marshal(p("slack")["message"]),
					),
					opts to opts_,
				)),
			),
		),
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
					"send" to all(EmailSendEmail, obj(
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
					"send" to all(EmailSendEmail, obj(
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
