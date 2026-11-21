"""notification, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"notification",
	{
		"description": "Send notifications to Email, DingTalk, Slack, Lark or webhook in your workflow.",
		"category": "External Integration",
		"params": decl({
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
		"run": {
			Let("opts"): cue(r'''{
	if params.timeout.value != _|_ {
		timeout: params.timeout.value
	}
}'''),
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
			"email0": cue(r'''{
	if params.email.value != _|_ {
		let e = params.email.value
		let pw = e.from.password
		let mail = {
			from: {
				address: e.from.address
				if e.from.alias != _|_ {
					alias: e.from.alias
				}
				host: e.from.host
				port: e.from.port
			}
			to:      e.to
			content: e.content
		}
		if pw.value != _|_ {
			send: email.#SendEmail & {$params: mail & {from: password: pw.value}}
		}
		if pw.secretRef != _|_ && pw.value == _|_ {
			secret: #SecretString & {#ref: pw.secretRef}
			send: email.#SendEmail & {$params: mail & {from: password: secret.str}}
		}
	}
}'''),
		},
	},
	imports=["encoding/base64", "encoding/json", "vela/email", "vela/http", "vela/kube", "vela/util"],
	prelude=r'''// #SecretRef names a key of a Secret in the step's namespace.
#SecretRef: {
	// +usage=name is the name of the secret
	name: string
	// +usage=key is the key in the secret
	key: string
}

// #Duration is a Go duration string, which the http provider bounds when the step runs.
#Duration: string & =~"^(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$"

// #NotifyURL is a webhook URL given as is or read from a Secret.
#NotifyURL: close({
	// +usage=the url address content in string
	value: string
}) | close({
	secretRef: #SecretRef
})

// #SecretString reads one key of a Secret in the step's namespace, decoded.
#SecretString: {
	#ref: #SecretRef
	read: kube.#Read & {
		$params: value: {
			apiVersion: "v1"
			kind:       "Secret"
			metadata: {
				name:      #ref.name
				namespace: context.namespace
			}
		}
	}
	stringValue: util.#ConvertString & {$params: bt: base64.Decode(null, read.$returns.value.data[#ref.key])}
	str: stringValue.$returns.str
}

// #PostJSONTo posts #request, a body of JSON, to a URL given as is or read
// from a Secret; opts adds to the request. The body is passed in a struct so
// an error in it shows the expression it was built from.
#PostJSONTo: {
	#url: _
	#request: {body: _, ...}
	#opts: {...}
	let req = {
		header: "Content-Type": "application/json"
	} & #request & #opts
	if #url.value != _|_ {
		post: http.#HTTPDo & {$params: {method: "POST", url: #url.value, request: req}}
	}
	if #url.secretRef != _|_ && #url.value == _|_ {
		secret: #SecretString & {#ref: #url.secretRef}
		post: http.#HTTPDo & {$params: {method: "POST", url: secret.str, request: req}}
	}
}

let slackText = {
	type:      string
	text:      string
	emoji?:    bool
	verbatim?: bool
}

let slackOption = {
	text:         slackText
	value:        string
	description?: slackText
	url?:         string
}

let slackBlock = {
	type:      string
	block_id?: string
	elements?: [...{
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
	}]
}
''',
))
