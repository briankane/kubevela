"""notification, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, any_type, at, bool_type, call,
                                     closed, context, cue, decl, def_, each, embed, eq, int_type, list_type, local, ne,
                                     not_, object_type, one_of, open_, optional, or_, param_of, param_refs, raw_param,
                                     string_type, usage)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import secret
from vela_definitions.stdlib import base64_, json_
from vela_definitions.providers import EmailSendEmail, HttpHTTPDo, HttpHTTPDoParams, KubeRead, KubeReadParams, UtilConvertString, UtilConvertStringParams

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
read = local("read")
req = local("req")
secret_ = local("secret")
slackBlock = local("slackBlock")
slackOption = local("slackOption")
slackText = local("slackText")
stringValue = local("stringValue")

print(define_workflow_step(
	"notification",
	imports=["vela/email", "vela/http", "vela/kube", "vela/util"],
	helpers={
		# #SecretRef names a key of a Secret in the step's namespace.
		secretRef: {
			Doc("name"): usage("name is the name of the secret"),
			"name": string_type,
			Doc("key"): usage("key is the key in the secret"),
			"key": string_type,
		},
		# #Duration is a Go duration string, which the http provider bounds when the step runs.
		duration: string_type.matches("^(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$"),
		# #NotifyURL is a webhook URL given as is or read from a Secret.
		notifyURL: one_of(closed({
			Doc("value"): usage("the url address content in string"),
			"value": string_type,
		}), closed({
			"secretRef": secretRef,
		})),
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
				bt=base64_.decode(NULL, at(read["$returns"].value.data, ref.key)),
			)),
			"str": stringValue["$returns"].str,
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
	category="External Integration",
	params=decl({
		"lark": param_of({
	Doc("url"): usage("Specify the the lark url, you can either sepcify it in value or use secretRef"),
	"url": notifyURL,
	Doc("message"): usage("Specify the message that you want to sent, refer to [Lark messaging](https://open.feishu.cn/document/ukTMukTMukTM/ucTM5YjL3ETO24yNxkjN#8b0f2a1b)."),
	"message": {
		Doc("msg_type"): usage("msg_type can be text, post, image, interactive, share_chat, share_user, audio, media, file, sticker"),
		"msg_type": string_type,
		Doc("content"): usage("content should be json encode string"),
		"content": string_type,
	},
}).describe("Please fulfill its url and message if you want to send Lark messages").optional(),
		"dingding": param_of({
	Doc("url"): usage("Specify the the dingding url, you can either sepcify it in value or use secretRef"),
	"url": notifyURL,
	Doc("message"): usage("Specify the message that you want to sent, refer to [dingtalk messaging](https://developers.dingtalk.com/document/robots/custom-robot-access/title-72m-8ag-pqw)"),
	"message": {
		Doc(optional("text")): usage("Specify the message content of dingtalk notification"),
		optional("text"): closed({
			"content": string_type,
		}),
		Doc("msgtype"): usage("msgType can be text, link, mardown, actionCard, feedCard"),
		"msgtype": one_of("link", "markdown", "actionCard", "feedCard").default("text"),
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
	},
}).describe("Please fulfill its url and message if you want to send DingTalk messages").optional(),
		"slack": param_of({
	Doc("url"): usage("Specify the the slack url, you can either sepcify it in value or use secretRef"),
	"url": notifyURL,
	Doc("message"): usage("Specify the message that you want to sent, refer to [slack messaging](https://api.slack.com/reference/messaging/payload)"),
	"message": {
		Doc("text"): usage("Specify the message text for slack notification"),
		"text": string_type,
		optional("blocks"): list_type(slackBlock),
		optional("attachments"): closed({
			optional("blocks"): list_type(slackBlock),
			optional("color"): string_type,
		}),
		optional("thread_ts"): string_type,
		Doc(optional("mrkdwn")): usage("Specify the message text format in markdown for slack notification"),
		optional("mrkdwn"): bool_type.default(True),
	},
}).describe("Please fulfill its url and message if you want to send Slack messages").optional(),
		"email": param_of({
	Doc("from"): usage("Specify the email info that you want to send from"),
	"from": {
		Doc("address"): usage("Specify the email address that you want to send from"),
		"address": string_type,
		Doc(optional("alias")): usage("The alias is the email alias to show after sending the email"),
		optional("alias"): string_type,
		Doc("password"): usage("Specify the password of the email, you can either sepcify it in value or use secretRef"),
		"password": one_of(closed({
			Doc("value"): usage("the password content in string"),
			"value": string_type,
		}), closed({
			"secretRef": secretRef,
		})),
		Doc("host"): usage("Specify the host of your email"),
		"host": string_type,
		Doc("port"): usage("Specify the port of the email host, default to 587"),
		"port": int_type.default(587),
	},
	Doc("to"): usage("Specify the email address that you want to send to"),
	"to": list_type(string_type),
	Doc("content"): usage("Specify the content of the email"),
	"content": {
		Doc("subject"): usage("Specify the subject of the email"),
		"subject": string_type,
		Doc("body"): usage("Specify the context body of the email"),
		"body": string_type,
	},
}).describe("Please fulfill its from, to and content if you want to send email").optional(),
		"timeout": param_of(duration).describe("The timeout of HTTP notifications (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.").optional(),
	}),
	run={
		Let("opts"): {
			If(p.timeout.is_set()): {
				"timeout": p.timeout,
			},
		},
		"ding": {
			If(p.dingding.is_set()): {
				embed(): all_of(postJSONTo, {
					url: p.dingding.url,
					request: {
						"body": json_.marshal(p.dingding.message),
					},
					opts: opts_,
				}),
			},
		},
		"lark": {
			If(p.lark.is_set()): {
				embed(): all_of(postJSONTo, {
					url: p.lark.url,
					request: {
						"body": json_.marshal(p.lark.message),
					},
					opts: opts_,
				}),
			},
		},
		"slack": {
			If(p.slack.is_set()): {
				embed(): all_of(postJSONTo, {
					url: p.slack.url,
					request: {
						"body": json_.marshal(p.slack.message),
					},
					opts: opts_,
				}),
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
					"send": all_of(EmailSendEmail, {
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
					"send": all_of(EmailSendEmail, {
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
