// request, generated from its CUE by structured.GenerateSDK.
import { all, and, at, call, Clause, clauses, context, cue, decl, def, Doc, each, eq, field, fmt, For, ge, If, intType, key, Let, listType, local, mapType, ne, not, objectType, or, parameterSchema, paramOf, paramRefs, rawParam, stringType, t, usage } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { json } from "../../ts/stdlib";
import { http, op } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const duration = def("Duration");
const requestTimeout = def("RequestTimeout");
const f = local("f");
const params = local("params");
const req = local("req");

console.log(defineWorkflowStep({
	name: "request",
	imports: ["vela/http", "vela/op"],
	helpers: {
		// #Duration is a Go duration string, which the http provider bounds when the step runs.
		[duration]: stringType.matches("^(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$"),
		[requestTimeout]: all(parameterSchema, {
			type: duration,
			description: "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.",
		}),
	},
	description: "Send request to the url",
	alias: "",
	attributes: {},
	category: "External Integration",
	params: decl({
		"url": t.string(),
		"method": t.enum("GET", "POST", "PUT", "DELETE").default("GET"),
		"body": paramOf(objectType).optional(),
		"header": paramOf(mapType(stringType)).optional(),
		"timeout": requestTimeout,
		"headersFromSecret": paramOf(listType({
	[Doc("header")]: usage("The HTTP header name to set"),
	header: stringType,
	[Doc("secret")]: usage("The name of the Kubernetes Secret"),
	secret: stringType,
	[Doc("key")]: usage("The key within Secret.Data whose value becomes the header value"),
	key: stringType,
})).describe("Headers whose values are sourced from Kubernetes Secrets").optional(),
		"ratelimiter": paramOf({
	[Doc("limit")]: usage("The maximum number of requests allowed within the period. Must be greater than 0."),
	limit: intType.above(0),
	[Doc("period")]: usage("The time window for rate limiting (Go duration string, e.g. \"1s\", \"100ms\")."),
	period: stringType.matches("^(0|(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+)$"),
}).describe("The rate limiter of the request").optional(),
	}),
	run: {
		req: all(http.HTTPDo, {
			$params: {
				method: p.method,
				url: p.url,
				request: {
					[If(p.body.isSet())]: {
						body: json.marshal(p.body),
					},
					[clauses(For("f", [
						"header",
						"timeout",
						"headersFromSecret",
						"ratelimiter",
					]), If(field(at(params, f), "value").isSet()))]: {
						[key(f)]: field(at(params, f), "value"),
					},
				},
			},
		}),
		wait: all(op.ConditionalWait, {
			continue: req.$returns.isSet(),
			message: fmt`Waiting for response from ${p.url}`,
		}),
		fail: all(cue("op.#Steps"), {
			[If(ge(req.$returns.statusCode, 400))]: {
				requestFail: all(op.Fail, {
					message: fmt`request of ${p.url} is fail: ${req.$returns.statusCode}`,
				}),
			},
		}),
		[If(req.$returns.isSet())]: {
			responseBody: req.$returns.body,
			[If(json.valid(req.$returns.body))]: {
				response: json.unmarshal(req.$returns.body),
			},
		},
	},
}));
