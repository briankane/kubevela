"""http-get, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, any_type, at, bool_type, call,
                                     context, cue, decl, def_, each, eq, field, first_of, gt, hidden, int_type, lt, ne,
                                     not_, one_of, or_, param_refs, raw_param, string_type)
from vela_definitions.roles import define_source
from vela_definitions.stdlib import json_, strings, yaml
from vela_definitions.source import HttpGet

p = param_refs()
ctx = context()
decoded = def_("Decoded")
json = def_("json")
text = def_("text")
yaml_ = def_("yaml")
contentType = hidden("contentType")
res = hidden("res")
status = hidden("status")

print(define_source(
	"http-get",
	imports=["vela/http"],
	helpers={
		# Text decoded as JSON or YAML when it is marked as such, and kept as a string otherwise.
		decoded: {
			text: string_type,
			json: bool_type,
			yaml_: bool_type,
			"out": first_of(each(If(json), json_.unmarshal(text)), each(If(yaml_), yaml.unmarshal(text)), text),
		},
	},
	description="GETs a URL. The response is parsed when Content-Type says JSON or YAML; a non-2xx fails the source rather than becoming its value.",
	schema={
		"content": any_type,
		"statusCode": int_type,
	},
	storage={
		"storageTTL": "5m",
		"onStaleFailure": "use-stale",
	},
	params=decl({
		"url": string().describe("The URL to GET"),
	}),
	run={
		res: all_of(HttpGet, {
			"$params": {
				"url": p.url,
			},
		}),
		status: res["$returns"].statusCode,
		"errs": [
			each(If(or_(lt(status, 200), gt(status, 299))), fmt("GET {} returned {}", p.url, status)),
		],
		contentType: one_of("").default(strings.to_lower(at(at(res["$returns"].header, "Content-Type"), 0))),
		"output": {
			"statusCode": status,
			"content": field(all_of(decoded, {
				text: one_of("").default(res["$returns"].body),
				json: strings.contains(contentType, "json"),
				yaml_: or_(strings.contains(contentType, "yaml"), strings.contains(contentType, "yml")),
			}), "out"),
		},
	},
))
