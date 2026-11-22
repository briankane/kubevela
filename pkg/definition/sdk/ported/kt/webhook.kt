// webhook, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** webhook publishes webhook. */
fun webhook(): String = define(
	kind = "workflow-step",
	name = "webhook",
	imports = listOf("encoding/base64", "encoding/json", "vela/builtin", "vela/http", "vela/kube", "vela/util"),
	helpers = obj(
		// #SecretRef names a key of a Secret in the step's namespace.
		"#SecretRef" to obj(
			Doc("name") to "+usage=name is the name of the secret",
			"name" to cue("string"),
			Doc("key") to "+usage=key is the key in the secret",
			"key" to cue("string"),
		),
		// #Duration is a Go duration string, which the http provider bounds when the step runs.
		"#Duration" to cue("string & =~\"^(([0-9]+(\\\\.[0-9]*)?|\\\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+\$\""),
		"#RequestTimeout" to all(cue("definition.#Parameter"), obj(
			"type" to cue("#Duration"),
			"description" to "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.",
		)),
		// #SecretString reads one key of a Secret in the step's namespace, decoded.
		"#SecretString" to obj(
			"#ref" to cue("#SecretRef"),
			"read" to call(KubeRead, KubeReadParams(
				value = As<Map<String, Val<Any?>>>(obj(
					"apiVersion" to "v1",
					"kind" to "Secret",
					"metadata" to obj(
						"name" to cue("#ref.name"),
						"namespace" to ctx["namespace"],
					),
				)),
			)),
			"stringValue" to call(UtilConvertString, UtilConvertStringParams(
				bt = cue("base64.Decode(null, read.\$returns.value.data[#ref.key])"),
			)),
			"str" to cue("stringValue.\$returns.str"),
		),
		// #PostJSONTo posts #request, a body of JSON, to a URL given as is or read
		// from a Secret; opts adds to the request. The body is passed in a struct so
		// an error in it shows the expression it was built from.
		"#PostJSONTo" to obj(
			"#url" to cue("_"),
			"#request" to cue("{body: _, ...}"),
			"#opts" to cue("{...}"),
			Let("req") to all(obj(
				"header" to obj(
					"Content-Type" to "application/json",
				),
			), cue("#request"), cue("#opts")),
			If(cue("#url.value").isSet()) to obj(
				"post" to call(HttpHTTPDo, HttpHTTPDoParams(
					method = v<String>("POST"),
					url = cue("#url.value"),
					request = cue("req"),
				)),
			),
			If(and(cue("#url.secretRef").isSet(), not(cue("#url.value").isSet()))) to obj(
				"secret" to all(cue("#SecretString"), obj(
					"#ref" to cue("#url.secretRef"),
				)),
				"post" to call(HttpHTTPDo, HttpHTTPDoParams(
					method = v<String>("POST"),
					url = cue("secret.str"),
					request = cue("req"),
				)),
			),
		),
	),
	spec = obj(
		"description" to "Send a POST request to the specified Webhook URL. If no request body is specified, the current Application body will be sent by default.",
		"category" to "External Intergration",
		"params" to decl(obj(
			"url" to t.cue("""close({
	value: string
}) | close({
	secretRef: #SecretRef
})""").describe("Specify the webhook url"),
			"data" to t.cue("{...}").describe("Specify the data you want to send").optional(),
			"timeout" to rawParam("#RequestTimeout"),
		)),
		"run" to obj(
			If(and(not(p("url")["value"].isSet()), not(p("url")["secretRef"].isSet()))) to obj(
				"validateParams" to call(BuiltinFail, BuiltinFailParams(
					message = v<String>("url is required: set url.value or url.secretRef"),
				)),
			),
			"data" to obj(
				If(not(p("data").isSet())) to obj(
					"read" to call(KubeRead, KubeReadParams(
						value = As<Map<String, Val<Any?>>>(obj(
							"apiVersion" to "core.oam.dev/v1beta1",
							"kind" to "Application",
							"metadata" to obj(
								"name" to ctx["name"],
								"namespace" to ctx["namespace"],
							),
						)),
					)),
					"value" to cue("json.Marshal(read.\$returns.value)"),
				),
				If(p("data").isSet()) to obj(
					"value" to cue("json.Marshal(params.data.value)"),
				),
			),
			"webhook" to all(cue("#PostJSONTo"), obj(
				"#url" to p("url"),
				"#request" to obj(
					"body" to cue("data.value"),
				),
				"#opts" to obj(
					If(p("timeout").isSet()) to obj(
						"timeout" to p("timeout"),
					),
				),
			)),
		),
	),
)
