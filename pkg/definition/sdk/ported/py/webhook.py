"""webhook, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"webhook",
	{
		"description": "Send a POST request to the specified Webhook URL. If no request body is specified, the current Application body will be sent by default.",
		"category": "External Intergration",
		"params": decl({
			"url": cue_type(r'''close({
	value: string
}) | close({
	secretRef: #SecretRef
})''').describe("Specify the webhook url"),
			"data": cue_type("{...}").describe("Specify the data you want to send").optional(),
			"timeout": raw_param("#RequestTimeout"),
		}),
		"run": cue(r'''{
	// url is required, but a missing one is unresolved rather than absent, so test both of its forms
	if params.url.value.value == _|_ && params.url.value.secretRef == _|_ {
		validateParams: builtin.#Fail & {
			$params: message: "url is required: set url.value or url.secretRef"
		}
	}
	data: {
		if params.data.value == _|_ {
			read: kube.#Read & {
				$params: value: {
					apiVersion: "core.oam.dev/v1beta1"
					kind:       "Application"
					metadata: {
						name:      context.name
						namespace: context.namespace
					}
				}
			}
			value: json.Marshal(read.$returns.value)
		}
		if params.data.value != _|_ {
			value: json.Marshal(params.data.value)
		}
	}
	webhook: #PostJSONTo & {
		#url: params.url.value
		#request: body: data.value
		#opts: {
			if params.timeout.value != _|_ {
				timeout: params.timeout.value
			}
		}
	}
}'''),
	},
	imports=["encoding/base64", "encoding/json", "vela/builtin", "vela/http", "vela/kube", "vela/util"],
	prelude=r'''// #SecretRef names a key of a Secret in the step's namespace.
#SecretRef: {
	// +usage=name is the name of the secret
	name: string
	// +usage=key is the key in the secret
	key: string
}

// #Duration is a Go duration string, which the http provider bounds when the step runs.
#Duration: string & =~"^(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$"

#RequestTimeout: definition.#Parameter & {
	type:        #Duration
	description: "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs."
}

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
''',
))
