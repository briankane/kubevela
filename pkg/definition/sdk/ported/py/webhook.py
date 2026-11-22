"""webhook, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     local, ne, not_, or_, param_refs, parameter_schema, raw_param, string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import BuiltinFail, BuiltinFailParams, HttpHTTPDo, HttpHTTPDoParams, KubeRead, KubeReadParams, UtilConvertString, UtilConvertStringParams

p = param_refs()
ctx = context()
req = local("req")

print(define_workflow_step(
	"webhook",
	imports=["encoding/base64", "encoding/json", "vela/builtin", "vela/http", "vela/kube", "vela/util"],
	helpers={
		# #SecretRef names a key of a Secret in the step's namespace.
		"#SecretRef": {
			Doc("name"): "+usage=name is the name of the secret",
			"name": string_type,
			Doc("key"): "+usage=key is the key in the secret",
			"key": string_type,
		},
		# #Duration is a Go duration string, which the http provider bounds when the step runs.
		"#Duration": all_of(string_type, cue("=~\"^(([0-9]+(\\\\.[0-9]*)?|\\\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$\"")),
		"#RequestTimeout": all_of(parameter_schema, {
			"type": cue("#Duration"),
			"description": "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.",
		}),
		# #SecretString reads one key of a Secret in the step's namespace, decoded.
		"#SecretString": {
			"#ref": cue("#SecretRef"),
			"read": call(KubeRead, KubeReadParams(
				value={
					"apiVersion": "v1",
					"kind": "Secret",
					"metadata": {
						"name": cue("#ref.name"),
						"namespace": ctx.namespace,
					},
				},
			)),
			"stringValue": call(UtilConvertString, UtilConvertStringParams(
				bt=cue("base64.Decode(null, read.$returns.value.data[#ref.key])"),
			)),
			"str": cue("stringValue.$returns.str"),
		},
		# #PostJSONTo posts #request, a body of JSON, to a URL given as is or read
		# from a Secret; opts adds to the request. The body is passed in a struct so
		# an error in it shows the expression it was built from.
		"#PostJSONTo": {
			"#url": cue("_"),
			"#request": cue("{body: _, ...}"),
			"#opts": cue("{...}"),
			Let("req"): all_of({
				"header": {
					"Content-Type": "application/json",
				},
			}, cue("#request"), cue("#opts")),
			If(cue("#url.value").is_set()): {
				"post": call(HttpHTTPDo, HttpHTTPDoParams(
					method="POST",
					url=cue("#url.value"),
					request=req,
				)),
			},
			If(and_(cue("#url.secretRef").is_set(), not_(cue("#url.value").is_set()))): {
				"secret": all_of(cue("#SecretString"), {
					"#ref": cue("#url.secretRef"),
				}),
				"post": call(HttpHTTPDo, HttpHTTPDoParams(
					method="POST",
					url=cue("secret.str"),
					request=req,
				)),
			},
		},
	},
	description="Send a POST request to the specified Webhook URL. If no request body is specified, the current Application body will be sent by default.",
	category="External Intergration",
	params=decl({
		"url": cue_type(r'''close({
	value: string
}) | close({
	secretRef: #SecretRef
})''').describe("Specify the webhook url"),
		"data": cue_type("{...}").describe("Specify the data you want to send").optional(),
		"timeout": raw_param("#RequestTimeout"),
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
					value={
						"apiVersion": "core.oam.dev/v1beta1",
						"kind": "Application",
						"metadata": {
							"name": ctx.name,
							"namespace": ctx.namespace,
						},
					},
				)),
				"value": cue("json.Marshal(read.$returns.value)"),
			},
			If(p.data.is_set()): {
				"value": cue("json.Marshal(params.data.value)"),
			},
		},
		"webhook": all_of(cue("#PostJSONTo"), {
			"#url": p.url,
			"#request": {
				"body": cue("data.value"),
			},
			"#opts": {
				If(p.timeout.is_set()): {
					"timeout": p.timeout,
				},
			},
		}),
	},
))
