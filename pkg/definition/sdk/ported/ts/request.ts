// request, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, Let, local, ne, not, or, parameterSchema, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { http } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const duration = def("Duration");
const requestTimeout = def("RequestTimeout");
const req = local("req");

console.log(defineWorkflowStep({
	name: "request",
	imports: ["encoding/json", "vela/http", "vela/op"],
	helpers: {
		// #Duration is a Go duration string, which the http provider bounds when the step runs.
		[duration]: all(stringType, cue("=~\"^(([0-9]+(\\\\.[0-9]*)?|\\\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$\"")),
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
		"body": t.cue("{...}").optional(),
		"header": t.cue(String.raw`{
	[string]: string
}`).optional(),
		"timeout": rawParam("#RequestTimeout"),
		"headersFromSecret": t.cue(String.raw`[...{
	// +usage=The HTTP header name to set
	header: string
	// +usage=The name of the Kubernetes Secret
	secret: string
	// +usage=The key within Secret.Data whose value becomes the header value
	key: string
}]`).describe("Headers whose values are sourced from Kubernetes Secrets").optional(),
		"ratelimiter": t.cue(String.raw`{
	// +usage=The maximum number of requests allowed within the period. Must be greater than 0.
	limit: int & >0
	// +usage=The time window for rate limiting (Go duration string, e.g. "1s", "100ms").
	period: string & =~"^(0|(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+)$"
}`).describe("The rate limiter of the request").optional(),
	}),
	run: {
		req: call(http.HTTPDo, {
			method: p.method,
			url: p.url,
			request: cue(String.raw`{
	if params.body.value != _|_ {
		body: json.Marshal(params.body.value)
	}
	for f in ["header", "timeout", "headersFromSecret", "ratelimiter"] if params[f].value != _|_ {
		(f): params[f].value
	}
}`),
		}),
		wait: all(cue("op.#ConditionalWait"), {
			continue: req.$returns.isSet(),
			message: cue("\"Waiting for response from \\(params.url.value)\""),
		}),
		fail: all(cue("op.#Steps"), {
			[If(cue("req.$returns.statusCode \u003e= 400"))]: {
				requestFail: all(cue("op.#Fail"), {
					message: cue("\"request of \\(params.url.value) is fail: \\(req.$returns.statusCode)\""),
				}),
			},
		}),
		[If(req.$returns.isSet())]: {
			responseBody: req.$returns.body,
			[If(cue("json.Valid(req.$returns.body)"))]: {
				response: cue("json.Unmarshal(req.$returns.body)"),
			},
		},
	},
}));
