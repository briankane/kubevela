"""notification, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.define import (If, Let, NULL, and_, any_type, at, bool_type, call, closed, context, decl, def_,
                                     int_type, list_type, local, marked, object_type, one_of, open_, optional, param_of,
                                     param_refs, spread, string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import secret
from vela_definitions.stdlib import base64_, json_
from vela_definitions.k8s import SecretRef
from vela_definitions.providers import EmailSendEmail, HttpHTTPDo, HttpHTTPDoParams, KubeRead, KubeReadParamsOf, UtilConvertString, UtilConvertStringParams

p = param_refs()
ctx = context()
duration = def_("Duration")
notifyURL = def_("NotifyURL")
postJSONTo = def_("PostJSONTo")
secretRef = def_("SecretRef")
secretString = def_("SecretString")
link = def_("link")
opts = def_("opts")
ref = def_("ref")
request = def_("request")
url = def_("url")
e = local("e")
mail = local("mail")
opts_ = local("opts")
pw = local("pw")
read = KubeRead.of(SecretRef).result("read")
req = local("req")
secret_ = local("secret")
slackBlock = local("slackBlock")
slackOption = local("slackOption")
slackText = local("slackText")
stringValue = UtilConvertString.result("stringValue")

print(define_workflow_step(
	"notification",
	imports=["vela/email", "vela/http", "vela/kube", "vela/util"],
	helpers={
		# #SecretRef names a key of a Secret in the step's namespace.
		secretRef: {
			"name": marked(string_type).usage("name is the name of the secret"),
			"key": marked(string_type).usage("key is the key in the secret"),
		},
		# #Duration is a Go duration string, which the http provider bounds when the step runs.
		duration: string_type.matches("^(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$"),
		# #NotifyURL is a webhook URL given as is or read from a Secret.
		notifyURL: one_of(closed({
			"value": marked(string_type).usage("the url address content in string"),
		}), closed({
			"secretRef": secretRef,
		})),
		# #SecretString reads one key of a Secret in the step's namespace, decoded.
		secretString: {
			ref: secretRef,
			"read": call(KubeRead.of(SecretRef), KubeReadParamsOf(
				value=secret({
					"metadata": {
						"name": ref.name,
						"namespace": ctx.namespace,
					},
				}),
			)),
			"stringValue": call(UtilConvertString, UtilConvertStringParams(
				bt=base64_.decode(NULL, at(read.returns().value.data, ref.key)),
			)),
			"str": stringValue.returns().str,
		},
		# #PostJSONTo posts #request, a body of JSON, to a URL given as is or read
		# from a Secret; opts adds to the request. The body is passed in a struct so
		# an error in it shows the expression it was built from.
		postJSONTo: {
			url: any_type,
			request: open_({
				"body": any_type,
			}),
			opts: object_type,
			Let("req"): request.with_({
				"header": {
					"Content-Type": "application/json",
				},
			}, opts),
			If(url.value.is_set()): {
				"post": call(HttpHTTPDo, HttpHTTPDoParams(
					method="POST",
					url=url.value,
					request=req,
				)),
			},
			If(and_(url.secretRef.is_set(), url.value.is_unset())): {
				"secret": secretString.with_({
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
			optional("elements"): list_type({
				"type": string_type,
				optional("action_id"): string_type,
				optional("url"): string_type,
				optional("value"): string_type,
				optional("style"): string_type,
				optional("text"): slackText,
				optional("confirm"): {
					"title": slackText,
					"text": slackText,
					"confirm": slackText,
					"deny": slackText,
					optional("style"): string_type,
				},
				optional("options"): list_type(slackOption),
				optional("initial_options"): list_type(slackOption),
				optional("placeholder"): slackText,
				optional("initial_date"): string_type,
				optional("image_url"): string_type,
				optional("alt_text"): string_type,
				optional("option_groups"): list_type(slackOption),
				optional("max_selected_items"): int_type,
				optional("initial_value"): string_type,
				optional("multiline"): bool_type,
				optional("min_length"): int_type,
				optional("max_length"): int_type,
				optional("dispatch_action_config"): {
					optional("trigger_actions_on"): list_type(string_type),
				},
				optional("initial_time"): string_type,
			}),
		},
	},
	description="Send notifications to Email, DingTalk, Slack, Lark or webhook in your workflow.",
	params=decl({
		"lark": param_of({
	"url": marked(notifyURL).usage("Specify the the lark url, you can either sepcify it in value or use secretRef"),
	"message": marked({
		"msg_type": marked(string_type).usage("msg_type can be text, post, image, interactive, share_chat, share_user, audio, media, file, sticker"),
		"content": marked(string_type).usage("content should be json encode string"),
	}).usage("Specify the message that you want to sent, refer to [Lark messaging](https://open.feishu.cn/document/ukTMukTMukTM/ucTM5YjL3ETO24yNxkjN#8b0f2a1b)."),
}).describe("Please fulfill its url and message if you want to send Lark messages").optional(),
		"dingding": param_of({
	"url": marked(notifyURL).usage("Specify the the dingding url, you can either sepcify it in value or use secretRef"),
	"message": marked({
		optional("text"): marked(closed({
			"content": string_type,
		})).usage("Specify the message content of dingtalk notification"),
		"msgtype": marked(one_of("link", "markdown", "actionCard", "feedCard").default("text")).usage("msgType can be text, link, mardown, actionCard, feedCard"),
		link: {
			optional("text"): string_type,
			optional("title"): string_type,
			optional("messageUrl"): string_type,
			optional("picUrl"): string_type,
		},
		optional("link"): link,
		optional("markdown"): closed({
			"text": string_type,
			"title": string_type,
		}),
		optional("at"): closed({
			optional("atMobiles"): list_type(string_type),
			optional("isAtAll"): bool_type,
		}),
		optional("actionCard"): closed({
			"text": string_type,
			"title": string_type,
			"hideAvatar": string_type,
			"btnOrientation": string_type,
			"singleTitle": string_type,
			"singleURL": string_type,
			optional("btns"): list_type(closed({
				"title": string_type,
				"actionURL": string_type,
			})),
		}),
		optional("feedCard"): closed({
			"links": list_type(link),
		}),
	}).usage("Specify the message that you want to sent, refer to [dingtalk messaging](https://developers.dingtalk.com/document/robots/custom-robot-access/title-72m-8ag-pqw)"),
}).describe("Please fulfill its url and message if you want to send DingTalk messages").optional(),
		"slack": param_of({
	"url": marked(notifyURL).usage("Specify the the slack url, you can either sepcify it in value or use secretRef"),
	"message": marked({
		"text": marked(string_type).usage("Specify the message text for slack notification"),
		optional("blocks"): list_type(slackBlock),
		optional("attachments"): closed({
			optional("blocks"): list_type(slackBlock),
			optional("color"): string_type,
		}),
		optional("thread_ts"): string_type,
		optional("mrkdwn"): marked(bool_type.default(True)).usage("Specify the message text format in markdown for slack notification"),
	}).usage("Specify the message that you want to sent, refer to [slack messaging](https://api.slack.com/reference/messaging/payload)"),
}).describe("Please fulfill its url and message if you want to send Slack messages").optional(),
		"email": param_of({
	"from": marked({
		"address": marked(string_type).usage("Specify the email address that you want to send from"),
		optional("alias"): marked(string_type).usage("The alias is the email alias to show after sending the email"),
		"password": marked(one_of(closed({
			"value": marked(string_type).usage("the password content in string"),
		}), closed({
			"secretRef": secretRef,
		}))).usage("Specify the password of the email, you can either sepcify it in value or use secretRef"),
		"host": marked(string_type).usage("Specify the host of your email"),
		"port": marked(int_type.default(587)).usage("Specify the port of the email host, default to 587"),
	}).usage("Specify the email info that you want to send from"),
	"to": marked(list_type(string_type)).usage("Specify the email address that you want to send to"),
	"content": marked({
		"subject": marked(string_type).usage("Specify the subject of the email"),
		"body": marked(string_type).usage("Specify the context body of the email"),
	}).usage("Specify the content of the email"),
}).describe("Please fulfill its from, to and content if you want to send email").optional(),
		"timeout": param_of(duration).describe("The timeout of the DingTalk, Lark and Slack notifications (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs. Email notifications do not use it.").optional(),
	}),
	category="External Integration",
	idempotent=False,
	run={
		Let("opts"): {
			If(p.timeout.is_set()): {
				"timeout": p.timeout,
			},
		},
		"ding": {
			If(p.dingding.is_set()): {
				**spread(postJSONTo.with_({
					url: p.dingding.url,
					request: {
						"body": json_.marshal(p.dingding.message),
					},
					opts: opts_,
				})),
			},
		},
		"lark": {
			If(p.lark.is_set()): {
				**spread(postJSONTo.with_({
					url: p.lark.url,
					request: {
						"body": json_.marshal(p.lark.message),
					},
					opts: opts_,
				})),
			},
		},
		"slack": {
			If(p.slack.is_set()): {
				**spread(postJSONTo.with_({
					url: p.slack.url,
					request: {
						"body": json_.marshal(p.slack.message),
					},
					opts: opts_,
				})),
			},
		},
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
					"send": EmailSendEmail.call_with(mail.with_({
						"from": {
							"password": pw.value,
						},
					})),
				},
				If(and_(pw.secretRef.is_set(), pw.value.is_unset())): {
					"secret": secretString.with_({
						ref: pw.secretRef,
					}),
					"send": EmailSendEmail.call_with(mail.with_({
						"from": {
							"password": secret_.str,
						},
					})),
				},
			},
		},
	},
))
