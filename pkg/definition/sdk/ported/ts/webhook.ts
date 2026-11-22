// webhook, generated from its CUE by structured.GenerateSDK.
import { all, and, anyType, at, call, Clause, closed, context, cue, decl, def, Doc, each, eq, For, If, Let, local, ne, not, objectType, oneOf, open, or, parameterSchema, paramOf, paramRefs, rawParam, stringType, t, usage } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { application, secret } from "../../ts/kinds";
import { base64, json } from "../../ts/stdlib";
import { builtin, http, kube, util } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const duration = def("Duration");
const postJSONTo = def("PostJSONTo");
const requestTimeout = def("RequestTimeout");
const secretRef = def("SecretRef");
const secretString = def("SecretString");
const opts = def("opts");
const ref = def("ref");
const request = def("request");
const url = def("url");
const data = local("data");
const read = local("read");
const req = local("req");
const secret_ = local("secret");
const stringValue = local("stringValue");

console.log(defineWorkflowStep({
	name: "webhook",
	imports: ["vela/builtin", "vela/http", "vela/kube", "vela/util"],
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
		[requestTimeout]: all(parameterSchema, {
			type: duration,
			description: "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.",
		}),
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
	},
	description: "Send a POST request to the specified Webhook URL. If no request body is specified, the current Application body will be sent by default.",
	category: "External Intergration",
	params: decl({
		"url": paramOf(oneOf(closed({
	value: stringType,
}), closed({
	secretRef: secretRef,
}))).describe("Specify the webhook url"),
		"data": paramOf(objectType).describe("Specify the data you want to send").optional(),
		"timeout": requestTimeout,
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
					value: application({
						metadata: {
							name: ctx.name,
							namespace: ctx.namespace,
						},
					}),
				}),
				value: json.marshal(read.$returns.value),
			},
			[If(p.data.isSet())]: {
				value: json.marshal(p.data),
			},
		},
		webhook: all(postJSONTo, {
			[url]: p.url,
			[request]: {
				body: data.value,
			},
			[opts]: {
				[If(p.timeout.isSet())]: {
					timeout: p.timeout,
				},
			},
		}),
	},
}));
