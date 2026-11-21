// request, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "request",
	imports: ["encoding/json", "vela/http", "vela/op"],
	prelude: String.raw`// #Duration is a Go duration string, which the http provider bounds when the step runs.
#Duration: string & =~"^(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$"

#RequestTimeout: definition.#Parameter & {
	type:        #Duration
	description: "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs."
}
`,
	spec: {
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
		run: cue(String.raw`{
	req: http.#HTTPDo & {
		$params: {
			method: params.method.value
			url:    params.url.value
			request: {
				if params.body.value != _|_ {
					body: json.Marshal(params.body.value)
				}
				for f in ["header", "timeout", "headersFromSecret", "ratelimiter"] if params[f].value != _|_ {
					(f): params[f].value
				}
			}
		}
	}

	wait: op.#ConditionalWait & {
		continue: req.$returns != _|_
		message:  "Waiting for response from \(params.url.value)"
	}

	fail: op.#Steps & {
		if req.$returns.statusCode >= 400 {
			requestFail: op.#Fail & {
				message: "request of \(params.url.value) is fail: \(req.$returns.statusCode)"
			}
		}
	}

	// The body is kept as sent; response holds it parsed, only when it is JSON, so an empty
	// or text reply succeeds rather than failing the step after the request has been made.
	if req.$returns != _|_ {
		responseBody: req.$returns.body
		if json.Valid(req.$returns.body) {
			response: json.Unmarshal(req.$returns.body)
		}
	}
}`),
	},
}));
