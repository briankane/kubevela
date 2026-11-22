// webhook, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, local, ne, not, or, parameterSchema, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { builtin, http, kube, util } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const req = local("req");

console.log(defineWorkflowStep({
	name: "webhook",
	imports: ["encoding/base64", "encoding/json", "vela/builtin", "vela/http", "vela/kube", "vela/util"],
	helpers: {
		// #SecretRef names a key of a Secret in the step's namespace.
		"#SecretRef": {
			[Doc("name")]: "+usage=name is the name of the secret",
			name: stringType,
			[Doc("key")]: "+usage=key is the key in the secret",
			key: stringType,
		},
		// #Duration is a Go duration string, which the http provider bounds when the step runs.
		"#Duration": all(stringType, cue("=~\"^(([0-9]+(\\\\.[0-9]*)?|\\\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$\"")),
		"#RequestTimeout": all(parameterSchema, {
			type: cue("#Duration"),
			description: "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.",
		}),
		// #SecretString reads one key of a Secret in the step's namespace, decoded.
		"#SecretString": {
			"#ref": cue("#SecretRef"),
			read: call(kube.Read, {
				value: {
					apiVersion: "v1",
					kind: "Secret",
					metadata: {
						name: cue("#ref.name"),
						namespace: ctx.namespace,
					},
				},
			}),
			stringValue: call(util.ConvertString, {
				bt: cue("base64.Decode(null, read.$returns.value.data[#ref.key])"),
			}),
			str: cue("stringValue.$returns.str"),
		},
		// #PostJSONTo posts #request, a body of JSON, to a URL given as is or read
		// from a Secret; opts adds to the request. The body is passed in a struct so
		// an error in it shows the expression it was built from.
		"#PostJSONTo": {
			"#url": cue("_"),
			"#request": cue("{body: _, ...}"),
			"#opts": cue("{...}"),
			[Let("req")]: all({
				header: {
					"Content-Type": "application/json",
				},
			}, cue("#request"), cue("#opts")),
			[If(cue("#url.value").isSet())]: {
				post: call(http.HTTPDo, {
					method: "POST",
					url: cue("#url.value"),
					request: req,
				}),
			},
			[If(and(cue("#url.secretRef").isSet(), not(cue("#url.value").isSet())))]: {
				secret: all(cue("#SecretString"), {
					"#ref": cue("#url.secretRef"),
				}),
				post: call(http.HTTPDo, {
					method: "POST",
					url: cue("secret.str"),
					request: req,
				}),
			},
		},
	},
	description: "Send a POST request to the specified Webhook URL. If no request body is specified, the current Application body will be sent by default.",
	category: "External Intergration",
	params: decl({
		"url": t.cue(String.raw`close({
	value: string
}) | close({
	secretRef: #SecretRef
})`).describe("Specify the webhook url"),
		"data": t.cue("{...}").describe("Specify the data you want to send").optional(),
		"timeout": rawParam("#RequestTimeout"),
	}),
	run: {
		[If(and(not(p.url.value.isSet()), not(p.url.secretRef.isSet())))]: {
			validateParams: call(builtin.Fail, {
				message: "url is required: set url.value or url.secretRef",
			}),
		},
		data: {
			[If(not(p.data.isSet()))]: {
				read: call(kube.Read, {
					value: {
						apiVersion: "core.oam.dev/v1beta1",
						kind: "Application",
						metadata: {
							name: ctx.name,
							namespace: ctx.namespace,
						},
					},
				}),
				value: cue("json.Marshal(read.$returns.value)"),
			},
			[If(p.data.isSet())]: {
				value: cue("json.Marshal(params.data.value)"),
			},
		},
		webhook: all(cue("#PostJSONTo"), {
			"#url": p.url,
			"#request": {
				body: cue("data.value"),
			},
			"#opts": {
				[If(p.timeout.isSet())]: {
					timeout: p.timeout,
				},
			},
		}),
	},
}));
