// webhook, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*
import io.kubevela.definitions.k8s.*

private val duration = def("Duration")
private val postJSONTo = def("PostJSONTo")
private val requestTimeout = def("RequestTimeout")
private val secretRef = def("SecretRef")
private val secretString = def("SecretString")
private val opts = def("opts")
private val ref = def("ref")
private val request = def("request")
private val url = def("url")
private val data = local("data")
private val read = local("read")
private val req = local("req")
private val secret_ = local("secret")
private val stringValue = UtilConvertString.result("stringValue")

/** webhook publishes webhook. */
fun webhook(): String = defineWorkflowStep(
	name = "webhook",
	imports = listOf("vela/builtin", "vela/http", "vela/kube", "vela/util"),
	helpers = obj(
		// #SecretRef names a key of a Secret in the step's namespace.
		secretRef to obj(
			"name" to marked(stringType).usage("name is the name of the secret"),
			"key" to marked(stringType).usage("key is the key in the secret"),
		),
		// #Duration is a Go duration string, which the http provider bounds when the step runs.
		duration to stringType.matches("^(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+\$"),
		requestTimeout to parameterSchema.with(obj(
			"type" to duration,
			"description" to "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.",
		)),
		// #SecretString reads one key of a Secret in the step's namespace, decoded.
		secretString to obj(
			ref to secretRef,
			"read" to call(KubeRead.of(::SecretRef), KubeReadParamsOf<Secret>(
				value = As<Secret>(secret(obj(
					"metadata" to obj(
						"name" to ref["name"],
						"namespace" to ctx["namespace"],
					),
				))),
			)),
			"stringValue" to call(UtilConvertString, UtilConvertStringParams(
				bt = As<Any?>(base64.decode(null, at(read["\$returns", "value", "data"], ref["key"]))),
			)),
			"str" to stringValue.returns().str,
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
			Let("req") to request.with(obj(
				"header" to obj(
					"Content-Type" to "application/json",
				),
			), opts),
			If(url["value"].isSet()) to obj(
				"post" to call(HttpHTTPDo, HttpHTTPDoParams(
					method = v<String>("POST"),
					url = url["value"],
					request = req,
				)),
			),
			If(and(url["secretRef"].isSet(), url["value"].isUnset())) to obj(
				"secret" to secretString.with(obj(
					ref to url["secretRef"],
				)),
				"post" to call(HttpHTTPDo, HttpHTTPDoParams(
					method = v<String>("POST"),
					url = secret_["str"],
					request = req,
				)),
			),
		),
	),
	description = "Send a POST request to the specified Webhook URL. If no request body is specified, the current Application body will be sent by default.",
	params = decl(obj(
		"url" to paramOf(oneOf(closed(obj(
			"value" to stringType,
		)), closed(obj(
			"secretRef" to secretRef,
		)))).describe("Specify the webhook url"),
		"data" to paramOf(objectType).describe("Specify the data you want to send").optional(),
		"timeout" to requestTimeout,
	)),
	category = "External Integration",
	idempotent = false,
	run = obj(
		If(and(p("url")["value"].isUnset(), p("url")["secretRef"].isUnset())) to obj(
			"validateParams" to call(BuiltinFail, BuiltinFailParams(
				message = v<String>("url is required: set url.value or url.secretRef"),
			)),
		),
		"data" to obj(
			If(p("data").isUnset()) to obj(
				"read" to call(KubeRead, KubeReadParams(
					value = As<Map<String, Val<Any?>>>(application(obj(
						"metadata" to obj(
							"name" to ctx["name"],
							"namespace" to ctx["namespace"],
						),
					))),
				)),
				"value" to json.marshal(read["\$returns", "value"]),
			),
			If(p("data").isSet()) to obj(
				"value" to json.marshal(p("data")),
			),
		),
		"webhook" to postJSONTo.with(obj(
			url to p("url"),
			request to obj(
				"body" to data["value"],
			),
			opts to obj(
				If(p("timeout").isSet()) to obj(
					"timeout" to p("timeout"),
				),
			),
		)),
	),
)
