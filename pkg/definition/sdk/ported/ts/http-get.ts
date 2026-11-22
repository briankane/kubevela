// http-get, generated from its CUE by structured.GenerateSDK.
import { all, and, boolType, call, Clause, context, cue, decl, Doc, each, eq, For, If, intType, Let, ne, not, or, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { defineSource } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(defineSource({
	name: "http-get",
	imports: ["encoding/json", "encoding/yaml", "strings", "vela/http"],
	helpers: {
		// Text decoded as JSON or YAML when it is marked as such, and kept as a string otherwise.
		"#Decoded": {
			"#text": stringType,
			"#json": boolType,
			"#yaml": boolType,
			out: cue(String.raw`[
	if #json {json.Unmarshal(#text)},
	if #yaml {yaml.Unmarshal(#text)},
	#text,
][0]`),
		},
	},
	description: "GETs a URL. The response is parsed when Content-Type says JSON or YAML; a non-2xx fails the source rather than becoming its value.",
	schema: {
		content: cue("_"),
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
		_res: all(cue("http.#Get"), {
			$params: {
				url: p.url,
			},
		}),
		_status: cue("_res.$returns.statusCode"),
		errs: cue("[if _status \u003c 200 || _status \u003e 299 {\"GET \\(params.url.value) returned \\(_status)\"}]"),
		_contentType: cue("*strings.ToLower(_res.$returns.header[\"Content-Type\"][0]) | \"\""),
		output: {
			statusCode: cue("_status"),
			content: cue(String.raw`(#Decoded & {
	#text: *_res.$returns.body | ""
	#json: strings.Contains(_contentType, "json")
	#yaml: strings.Contains(_contentType, "yaml") || strings.Contains(_contentType, "yml")
}).out`),
		},
	},
}));
