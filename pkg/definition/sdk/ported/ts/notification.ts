// notification, generated from its CUE by structured.GenerateSDK.
import { all, and, anyType, at, boolType, call, Clause, closed, context, cue, decl, def, Doc, each, embed, eq, For, If, intType, Let, listType, local, ne, not, objectType, oneOf, open, optional, or, paramOf, paramRefs, rawParam, stringType, t, usage } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { secret } from "../../ts/kinds";
import { base64, json } from "../../ts/stdlib";
import { email, http, kube, util } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const duration = def("Duration");
const notifyURL = def("NotifyURL");
const postJSONTo = def("PostJSONTo");
const secretRef = def("SecretRef");
const secretString = def("SecretString");
const link = def("link");
const opts = def("opts");
const ref = def("ref");
const request = def("request");
const url = def("url");
const e = local("e");
const mail = local("mail");
const opts_ = local("opts");
const pw = local("pw");
const read = local("read");
const req = local("req");
const secret_ = local("secret");
const slackBlock = local("slackBlock");
const slackOption = local("slackOption");
const slackText = local("slackText");
const stringValue = local("stringValue");

console.log(defineWorkflowStep({
	name: "notification",
	imports: ["vela/email", "vela/http", "vela/kube", "vela/util"],
	helpers: {
		// #SecretRef names a key of a Secret in the step's namespace.
		[secretRef]: {
			[Doc("name")]: usage("name is the name of the secret"),
			name: stringType,
			[Doc("key")]: usage("key is the key in the secret"),
			key: stringType,
		},
		// #Duration is a Go duration string, which the http provider bounds when the step runs.
		[duration]: stringType.matches("^(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$"),
		// #NotifyURL is a webhook URL given as is or read from a Secret.
		[notifyURL]: oneOf(closed({
			[Doc("value")]: usage("the url address content in string"),
			value: stringType,
		}), closed({
			secretRef: secretRef,
		})),
		// #SecretString reads one key of a Secret in the step's namespace, decoded.
		[secretString]: {
			[ref]: secretRef,
			read: call(kube.Read, {
				value: secret({
					metadata: {
						name: ref.name,
						namespace: ctx.namespace,
					},
				}),
			}),
			stringValue: call(util.ConvertString, {
				bt: base64.decode(null, at(read.$returns.value.data, ref.key)),
			}),
			str: stringValue.$returns.str,
		},
		// #PostJSONTo posts #request, a body of JSON, to a URL given as is or read
		// from a Secret; opts adds to the request. The body is passed in a struct so
		// an error in it shows the expression it was built from.
		[postJSONTo]: {
			[url]: anyType,
			[request]: open({
				body: anyType,
			}),
			[opts]: objectType,
			[Let("req")]: all({
				header: {
					"Content-Type": "application/json",
				},
			}, request, opts),
			[If(url.value.isSet())]: {
				post: call(http.HTTPDo, {
					method: "POST",
					url: url.value,
					request: req,
				}),
			},
			[If(and(url.secretRef.isSet(), not(url.value.isSet())))]: {
				secret: all(secretString, {
					[ref]: url.secretRef,
				}),
				post: call(http.HTTPDo, {
					method: "POST",
					url: secret_.str,
					request: req,
				}),
			},
		},
		[Let("slackText")]: {
			type: stringType,
			text: stringType,
			[optional("emoji")]: boolType,
			[optional("verbatim")]: boolType,
		},
		[Let("slackOption")]: {
			text: slackText,
			value: stringType,
			[optional("description")]: slackText,
			[optional("url")]: stringType,
		},
		[Let("slackBlock")]: {
			type: stringType,
			[optional("block_id")]: stringType,
			[optional("elements")]: listType({
				type: stringType,
				[optional("action_id")]: stringType,
				[optional("url")]: stringType,
				[optional("value")]: stringType,
				[optional("style")]: stringType,
				[optional("text")]: slackText,
				[optional("confirm")]: {
					title: slackText,
					text: slackText,
					confirm: slackText,
					deny: slackText,
					[optional("style")]: stringType,
				},
				[optional("options")]: listType(slackOption),
				[optional("initial_options")]: listType(slackOption),
				[optional("placeholder")]: slackText,
				[optional("initial_date")]: stringType,
				[optional("image_url")]: stringType,
				[optional("alt_text")]: stringType,
				[optional("option_groups")]: listType(slackOption),
				[optional("max_selected_items")]: intType,
				[optional("initial_value")]: stringType,
				[optional("multiline")]: boolType,
				[optional("min_length")]: intType,
				[optional("max_length")]: intType,
				[optional("dispatch_action_config")]: {
					[optional("trigger_actions_on")]: listType(stringType),
				},
				[optional("initial_time")]: stringType,
			}),
		},
	},
	description: "Send notifications to Email, DingTalk, Slack, Lark or webhook in your workflow.",
	category: "External Integration",
	params: decl({
		"lark": paramOf({
	[Doc("url")]: usage("Specify the the lark url, you can either sepcify it in value or use secretRef"),
	url: notifyURL,
	[Doc("message")]: usage("Specify the message that you want to sent, refer to [Lark messaging](https://open.feishu.cn/document/ukTMukTMukTM/ucTM5YjL3ETO24yNxkjN#8b0f2a1b)."),
	message: {
		[Doc("msg_type")]: usage("msg_type can be text, post, image, interactive, share_chat, share_user, audio, media, file, sticker"),
		msg_type: stringType,
		[Doc("content")]: usage("content should be json encode string"),
		content: stringType,
	},
}).describe("Please fulfill its url and message if you want to send Lark messages").optional(),
		"dingding": paramOf({
	[Doc("url")]: usage("Specify the the dingding url, you can either sepcify it in value or use secretRef"),
	url: notifyURL,
	[Doc("message")]: usage("Specify the message that you want to sent, refer to [dingtalk messaging](https://developers.dingtalk.com/document/robots/custom-robot-access/title-72m-8ag-pqw)"),
	message: {
		[Doc(optional("text"))]: usage("Specify the message content of dingtalk notification"),
		[optional("text")]: closed({
			content: stringType,
		}),
		[Doc("msgtype")]: usage("msgType can be text, link, mardown, actionCard, feedCard"),
		msgtype: oneOf("link", "markdown", "actionCard", "feedCard").default("text"),
		[link]: {
			[optional("text")]: stringType,
			[optional("title")]: stringType,
			[optional("messageUrl")]: stringType,
			[optional("picUrl")]: stringType,
		},
		[optional("link")]: link,
		[optional("markdown")]: closed({
			text: stringType,
			title: stringType,
		}),
		[optional("at")]: closed({
			[optional("atMobiles")]: listType(stringType),
			[optional("isAtAll")]: boolType,
		}),
		[optional("actionCard")]: closed({
			text: stringType,
			title: stringType,
			hideAvatar: stringType,
			btnOrientation: stringType,
			singleTitle: stringType,
			singleURL: stringType,
			[optional("btns")]: listType(closed({
				title: stringType,
				actionURL: stringType,
			})),
		}),
		[optional("feedCard")]: closed({
			links: listType(link),
		}),
	},
}).describe("Please fulfill its url and message if you want to send DingTalk messages").optional(),
		"slack": paramOf({
	[Doc("url")]: usage("Specify the the slack url, you can either sepcify it in value or use secretRef"),
	url: notifyURL,
	[Doc("message")]: usage("Specify the message that you want to sent, refer to [slack messaging](https://api.slack.com/reference/messaging/payload)"),
	message: {
		[Doc("text")]: usage("Specify the message text for slack notification"),
		text: stringType,
		[optional("blocks")]: listType(slackBlock),
		[optional("attachments")]: closed({
			[optional("blocks")]: listType(slackBlock),
			[optional("color")]: stringType,
		}),
		[optional("thread_ts")]: stringType,
		[Doc(optional("mrkdwn"))]: usage("Specify the message text format in markdown for slack notification"),
		[optional("mrkdwn")]: boolType.default(true),
	},
}).describe("Please fulfill its url and message if you want to send Slack messages").optional(),
		"email": paramOf({
	[Doc("from")]: usage("Specify the email info that you want to send from"),
	from: {
		[Doc("address")]: usage("Specify the email address that you want to send from"),
		address: stringType,
		[Doc(optional("alias"))]: usage("The alias is the email alias to show after sending the email"),
		[optional("alias")]: stringType,
		[Doc("password")]: usage("Specify the password of the email, you can either sepcify it in value or use secretRef"),
		password: oneOf(closed({
			[Doc("value")]: usage("the password content in string"),
			value: stringType,
		}), closed({
			secretRef: secretRef,
		})),
		[Doc("host")]: usage("Specify the host of your email"),
		host: stringType,
		[Doc("port")]: usage("Specify the port of the email host, default to 587"),
		port: intType.default(587),
	},
	[Doc("to")]: usage("Specify the email address that you want to send to"),
	to: listType(stringType),
	[Doc("content")]: usage("Specify the content of the email"),
	content: {
		[Doc("subject")]: usage("Specify the subject of the email"),
		subject: stringType,
		[Doc("body")]: usage("Specify the context body of the email"),
		body: stringType,
	},
}).describe("Please fulfill its from, to and content if you want to send email").optional(),
		"timeout": paramOf(duration).describe("The timeout of HTTP notifications (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.").optional(),
	}),
	run: {
		[Let("opts")]: {
			[If(p.timeout.isSet())]: {
				timeout: p.timeout,
			},
		},
		ding: {
			[If(p.dingding.isSet())]: {
				[embed()]: all(postJSONTo, {
					[url]: p.dingding.url,
					[request]: {
						body: json.marshal(p.dingding.message),
					},
					[opts]: opts_,
				}),
			},
		},
		lark: {
			[If(p.lark.isSet())]: {
				[embed()]: all(postJSONTo, {
					[url]: p.lark.url,
					[request]: {
						body: json.marshal(p.lark.message),
					},
					[opts]: opts_,
				}),
			},
		},
		slack: {
			[If(p.slack.isSet())]: {
				[embed()]: all(postJSONTo, {
					[url]: p.slack.url,
					[request]: {
						body: json.marshal(p.slack.message),
					},
					[opts]: opts_,
				}),
			},
		},
		email0: {
			[If(p.email.isSet())]: {
				[Let("e")]: p.email,
				[Let("pw")]: e.from.password,
				[Let("mail")]: {
					from: {
						address: e.from.address,
						[If(e.from.alias.isSet())]: {
							alias: e.from.alias,
						},
						host: e.from.host,
						port: e.from.port,
					},
					to: e.to,
					content: e.content,
				},
				[If(pw.value.isSet())]: {
					send: all(email.SendEmail, {
						$params: all(mail, {
							from: {
								password: pw.value,
							},
						}),
					}),
				},
				[If(and(pw.secretRef.isSet(), not(pw.value.isSet())))]: {
					secret: all(secretString, {
						[ref]: pw.secretRef,
					}),
					send: all(email.SendEmail, {
						$params: all(mail, {
							from: {
								password: secret_.str,
							},
						}),
					}),
				},
			},
		},
	},
}));
