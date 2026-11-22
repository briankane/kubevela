"""webhook, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, any_type, at, call, closed, context,
                                     cue, decl, def_, each, eq, local, ne, not_, object_type, one_of, open_, or_,
                                     param_of, param_refs, parameter_schema, raw_param, string_type, usage)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import application, secret
from vela_definitions.stdlib import base64_, json_
from vela_definitions.providers import BuiltinFail, BuiltinFailParams, HttpHTTPDo, HttpHTTPDoParams, KubeRead, KubeReadParams, UtilConvertString, UtilConvertStringParams

p = param_refs()
ctx = context()
duration = def_("Duration")
postJSONTo = def_("PostJSONTo")
requestTimeout = def_("RequestTimeout")
secretRef = def_("SecretRef")
secretString = def_("SecretString")
opts = def_("opts")
ref = def_("ref")
request = def_("request")
url = def_("url")
data = local("data")
read = local("read")
req = local("req")
secret_ = local("secret")
stringValue = local("stringValue")

print(define_workflow_step(
	"webhook",
	imports=["vela/builtin", "vela/http", "vela/kube", "vela/util"],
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
		requestTimeout: all_of(parameter_schema, {
			"type": duration,
			"description": "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.",
		}),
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
	},
	description="Send a POST request to the specified Webhook URL. If no request body is specified, the current Application body will be sent by default.",
	category="External Intergration",
	params=decl({
		"url": param_of(one_of(closed({
	"value": string_type,
}), closed({
	"secretRef": secretRef,
}))).describe("Specify the webhook url"),
		"data": param_of(object_type).describe("Specify the data you want to send").optional(),
		"timeout": requestTimeout,
	}),
	run={
		If(and_(not_(p.url.value.is_set()), not_(p.url.secretRef.is_set()))): {
			"validateParams": call(BuiltinFail, BuiltinFailParams(
				message="url is required: set url.value or url.secretRef",
			)),
		},
		"data": {
			If(not_(p.data.is_set())): {
				"read": call(KubeRead, KubeReadParams(
					value=application({
						"metadata": {
							"name": ctx.name,
							"namespace": ctx.namespace,
						},
					}),
				)),
				"value": json_.marshal(read["$returns"].value),
			},
			If(p.data.is_set()): {
				"value": json_.marshal(p.data),
			},
		},
		"webhook": all_of(postJSONTo, {
			url: p.url,
			request: {
				"body": data.value,
			},
			opts: {
				If(p.timeout.is_set()): {
					"timeout": p.timeout,
				},
			},
		}),
	},
))
