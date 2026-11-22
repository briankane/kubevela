// http-get, generated from its CUE by structured.GenerateSDK.
import { all, and, anyType, at, boolType, call, Clause, context, cue, decl, def, Doc, each, eq, field, firstOf, fmt, For, gt, hidden, If, intType, Let, lt, ne, not, oneOf, or, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { defineSource } from "../../ts/roles";
import { json, strings, yaml } from "../../ts/stdlib";
import { http } from "../../ts/source";

const p = paramRefs();
const ctx = context();
const decoded = def("Decoded");
const json_ = def("json");
const text = def("text");
const yaml_ = def("yaml");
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
			[json_]: boolType,
			[yaml_]: boolType,
			out: firstOf(each(If(json_), json.unmarshal(text)), each(If(yaml_), yaml.unmarshal(text)), text),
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
		[res]: all(http.Get, {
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
			content: field(all(decoded, {
				[text]: oneOf("").default(res.$returns.body),
				[json_]: strings.contains(contentType, "json"),
				[yaml_]: or(strings.contains(contentType, "yaml"), strings.contains(contentType, "yml")),
			}), "out"),
		},
	},
}));
