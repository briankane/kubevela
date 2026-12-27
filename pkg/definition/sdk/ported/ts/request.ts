// request, generated from its CUE by structured.GenerateSDK.
import { at, context, decl, def, field, fmt, ge, If, intType, key, listType, local, mapType, marked, objectType, objFor, onlyIf, parameterSchema, paramOf, paramRefs, spread, stringType, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { json } from "../../ts/stdlib";
import { http, op } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const duration = def("Duration");
const requestTimeout = def("RequestTimeout");
const params = local("params");
const req = http.HTTPDo.result("req");

console.log(defineWorkflowStep({
	name: "request",
	imports: ["vela/http", "vela/op"],
	helpers: {
		// #Duration is a Go duration string, which the http provider bounds when the step runs.
		[duration]: stringType.matches("^(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$"),
		[requestTimeout]: parameterSchema.with({
			type: duration,
			description: "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.",
		}),
	},
	description: "Send request to the url",
	alias: "",
	params: decl({
		"url": t.string(),
		"method": t.enum("GET", "POST", "PUT", "DELETE").default("GET"),
		"body": paramOf(objectType).optional(),
		"header": paramOf(mapType(stringType)).optional(),
		"timeout": requestTimeout,
		"headersFromSecret": paramOf(listType({
	header: marked(stringType).usage("The HTTP header name to set"),
	secret: marked(stringType).usage("The name of the Kubernetes Secret"),
	key: marked(stringType).usage("The key within Secret.Data whose value becomes the header value"),
})).describe("Headers whose values are sourced from Kubernetes Secrets in the Application's namespace").optional(),
		"ratelimiter": paramOf({
	limit: marked(intType.above(0)).usage("The maximum number of requests allowed within the period. Must be greater than 0."),
	period: marked(stringType.matches("^(0|(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+)$")).usage("The time window for rate limiting (Go duration string, e.g. \"1s\", \"100ms\")."),
}).describe("The rate limiter of the request").optional(),
	}),
	attributes: {},
	category: "External Integration",
	idempotent: false,
	run: {
		req: http.HTTPDo.callWith({
			method: p.method,
			url: p.url,
			request: {
				[If(p.body.isSet())]: {
					body: json.marshal(p.body),
				},
				...spread(objFor([
					"header",
					"timeout",
					"headersFromSecret",
					"ratelimiter",
				], (item) => onlyIf(field(at(params, item), "value").isSet(), {
						[key(item)]: field(at(params, item), "value"),
					}))),
			},
		}),
		wait: op.ConditionalWait.with({
			continue: req.returns().isSet(),
			message: fmt`Waiting for response from ${p.url}`,
		}),
		fail: op.Steps.with({
			[If(ge(req.returns().statusCode, 400))]: {
				requestFail: op.Fail.with({
					message: fmt`request of ${p.url} is fail: ${req.returns().statusCode}`,
				}),
			},
		}),
		[If(req.returns().isSet())]: {
			responseBody: req.returns().body,
			[If(json.valid(req.returns().body))]: {
				response: json.unmarshal(req.returns().body),
			},
		},
	},
}));
