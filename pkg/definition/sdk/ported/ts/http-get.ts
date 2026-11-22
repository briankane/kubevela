// http-get, generated from its CUE by structured.GenerateSDK.
import { all, and, anyType, at, boolType, call, Clause, context, cue, decl, def, Doc, each, eq, fmt, For, gt, hidden, If, intType, Let, lt, ne, not, oneOf, or, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { defineSource } from "../../ts/roles";
import { strings } from "../../ts/stdlib";

const p = paramRefs();
const ctx = context();
const decoded = def("Decoded");
const json = def("json");
const text = def("text");
const yaml = def("yaml");
const contentType = hidden("contentType");
const res = hidden("res");
const status = hidden("status");

console.log(defineSource({
	name: "http-get",
	imports: ["vela/http"],
	helpers: {
		// Text decoded as JSON or YAML when it is marked as such, and kept as a string otherwise.
		[decoded]: {
			[text]: stringType,
			[json]: boolType,
			[yaml]: boolType,
			out: cue(String.raw`[
	if #json {json.Unmarshal(#text)},
	if #yaml {yaml.Unmarshal(#text)},
	#text,
][0]`),
		},
	},
	description: "GETs a URL. The response is parsed when Content-Type says JSON or YAML; a non-2xx fails the source rather than becoming its value.",
	schema: {
		content: anyType,
		statusCode: intType,
	},
	storage: {
		storageTTL: "5m",
		onStaleFailure: "use-stale",
	},
	params: decl({
		"url": t.string().describe("The URL to GET"),
	}),
	run: {
		[res]: all(cue("http.#Get"), {
			$params: {
				url: p.url,
			},
		}),
		[status]: res.$returns.statusCode,
		errs: [
			each(If(or(lt(status, 200), gt(status, 299))), fmt`GET ${p.url} returned ${status}`),
		],
		[contentType]: oneOf("").default(strings.toLower(at(at(res.$returns.header, "Content-Type"), 0))),
		output: {
			statusCode: status,
			content: cue(String.raw`(#Decoded & {
	#text: *_res.$returns.body | ""
	#json: strings.Contains(_contentType, "json")
	#yaml: strings.Contains(_contentType, "yaml") || strings.Contains(_contentType, "yml")
}).out`),
		},
	},
}));
