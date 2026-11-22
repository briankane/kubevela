"""notification, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, bool_type, call, context, cue, decl,
                                     def_, each, eq, local, ne, not_, optional, or_, param_refs, raw_param, string_type,
                                     usage)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import secret
from vela_definitions.providers import HttpHTTPDo, HttpHTTPDoParams, KubeRead, KubeReadParams, UtilConvertString, UtilConvertStringParams

p = param_refs()
ctx = context()
duration = def_("Duration")
notifyURL = def_("NotifyURL")
postJSONTo = def_("PostJSONTo")
secretRef = def_("SecretRef")
secretString = def_("SecretString")
opts = def_("opts")
ref = def_("ref")
request = def_("request")
url = def_("url")
e = local("e")
mail = local("mail")
pw = local("pw")
req = local("req")
secret_ = local("secret")
slackText = local("slackText")
stringValue = local("stringValue")

print(define_workflow_step(
	"notification",
	imports=["encoding/base64", "encoding/json", "vela/email", "vela/http", "vela/kube", "vela/util"],
	helpers={
		# #SecretRef names a key of a Secret in the step's namespace.
		secretRef: {
			Doc("name"): usage("name is the name of the secret"),
			"name": string_type,
			Doc("key"): usage("key is the key in the secret"),
			"key": string_type,
		},
		# #Duration is a Go duration string, which the http provider bounds when the step runs.
		duration: all_of(string_type, cue("=~\"^(([0-9]+(\\\\.[0-9]*)?|\\\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$\"")),
		# #NotifyURL is a webhook URL given as is or read from a Secret.
		notifyURL: cue(r'''close({
	// +usage=the url address content in string
	value: string
}) | close({
	secretRef: #SecretRef
})'''),
		# #SecretString reads one key of a Secret in the step's namespace, decoded.
		secretString: {
			ref: secretRef,
			"read": call(KubeRead, KubeReadParams(
				value=secret({
					"metadata": {
						"name": ref.name,
						"namespace": ctx.namespace,
					},
				}),
			)),
			"stringValue": call(UtilConvertString, UtilConvertStringParams(
				bt=cue("base64.Decode(null, read.$returns.value.data[#ref.key])"),
			)),
			"str": stringValue["$returns"].str,
		},
		# #PostJSONTo posts #request, a body of JSON, to a URL given as is or read
		# from a Secret; opts adds to the request. The body is passed in a struct so
		# an error in it shows the expression it was built from.
		postJSONTo: {
			url: cue("_"),
			request: cue("{body: _, ...}"),
			opts: cue("{...}"),
			Let("req"): all_of({
				"header": {
					"Content-Type": "application/json",
				},
			}, request, opts),
			If(url.value.is_set()): {
				"post": call(HttpHTTPDo, HttpHTTPDoParams(
					method="POST",
					url=url.value,
					request=req,
				)),
			},
			If(and_(url.secretRef.is_set(), not_(url.value.is_set()))): {
				"secret": all_of(secretString, {
					ref: url.secretRef,
				}),
				"post": call(HttpHTTPDo, HttpHTTPDoParams(
					method="POST",
					url=secret_.str,
					request=req,
				)),
			},
		},
		Let("slackText"): {
			"type": string_type,
			"text": string_type,
			optional("emoji"): bool_type,
			optional("verbatim"): bool_type,
		},
		Let("slackOption"): {
			"text": slackText,
			"value": string_type,
			optional("description"): slackText,
			optional("url"): string_type,
		},
		Let("slackBlock"): {
			"type": string_type,
			optional("block_id"): string_type,
			optional("elements"): cue(r'''[...{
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
}]'''),
		},
	},
	description="Send notifications to Email, DingTalk, Slack, Lark or webhook in your workflow.",
	category="External Integration",
	params=decl({
		"lark": cue_type(r'''{
	// +usage=Specify the the lark url, you can either sepcify it in value or use secretRef
	url: #NotifyURL
	// +usage=Specify the message that you want to sent, refer to [Lark messaging](https://open.feishu.cn/document/ukTMukTMukTM/ucTM5YjL3ETO24yNxkjN#8b0f2a1b).
	message: {
		// +usage=msg_type can be text, post, image, interactive, share_chat, share_user, audio, media, file, sticker
		msg_type: string
		// +usage=content should be json encode string
		content: string
	}
}''').describe("Please fulfill its url and message if you want to send Lark messages").optional(),
		"dingding": cue_type(r'''{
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
}''').describe("Please fulfill its url and message if you want to send DingTalk messages").optional(),
		"slack": cue_type(r'''{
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
}''').describe("Please fulfill its url and message if you want to send Slack messages").optional(),
		"email": cue_type(r'''{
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
}''').describe("Please fulfill its from, to and content if you want to send email").optional(),
		"timeout": cue_type("#Duration").describe("The timeout of HTTP notifications (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.").optional(),
	}),
	run={
		Let("opts"): {
			If(p.timeout.is_set()): {
				"timeout": p.timeout,
			},
		},
		"ding": cue(r'''{
	if params.dingding.value != _|_ {
		#PostJSONTo & {#url: params.dingding.value.url, #request: body: json.Marshal(params.dingding.value.message), #opts: opts}
	}
}'''),
		"lark": cue(r'''{
	if params.lark.value != _|_ {
		#PostJSONTo & {#url: params.lark.value.url, #request: body: json.Marshal(params.lark.value.message), #opts: opts}
	}
}'''),
		"slack": cue(r'''{
	if params.slack.value != _|_ {
		#PostJSONTo & {#url: params.slack.value.url, #request: body: json.Marshal(params.slack.value.message), #opts: opts}
	}
}'''),
		"email0": {
			If(p.email.is_set()): {
				Let("e"): p.email,
				Let("pw"): e["from"].password,
				Let("mail"): {
					"from": {
						"address": e["from"].address,
						If(e["from"].alias.is_set()): {
							"alias": e["from"].alias,
						},
						"host": e["from"].host,
						"port": e["from"].port,
					},
					"to": e.to,
					"content": e.content,
				},
				If(pw.value.is_set()): {
					"send": all_of(cue("email.#SendEmail"), {
						"$params": all_of(mail, {
							"from": {
								"password": pw.value,
							},
						}),
					}),
				},
				If(and_(pw.secretRef.is_set(), not_(pw.value.is_set()))): {
					"secret": all_of(secretString, {
						ref: pw.secretRef,
					}),
					"send": all_of(cue("email.#SendEmail"), {
						"$params": all_of(mail, {
							"from": {
								"password": secret_.str,
							},
						}),
					}),
				},
			},
		},
	},
))
