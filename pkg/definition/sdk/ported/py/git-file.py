"""git-file, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"source",
	"git-file",
	{
		"description": "Reads a file from a registry configured in this cluster, optionally at a given branch or tag. YAML and JSON are parsed; anything else comes back as a string.",
		"schema": {
			"content": cue("_"),
			"found": cue("bool"),
		},
		"storage": {
			"storageTTL": "30m",
			"onStaleFailure": "use-stale",
		},
		"params": decl({
			"registry": string().describe("Name of a registry configured in this cluster"),
			"path": string().describe("Path of the file within that registry"),
			"ref": string().describe("Branch, tag or commit to read at. Defaults to whatever the registry pinned.").optional(),
			"required": boolean().describe("Fail resolution when the file is absent. Set false to read an optional file, which then resolves with found: false and content: null.").default(True),
		}),
		"run": {
			"_file": all_of(cue("registry.#ReadFile"), {
				"$params": {
					"registry": p.registry,
					"path": p.path,
					If(p.ref.is_set()): {
						"ref": p.ref,
					},
				},
			}),
			"errs": cue(r'''[if params.required.value && !_file.$returns.found {
	"required file \"\(params.path.value)\" is not in registry \"\(params.registry.value)\"; set required: false to read it as an optional file"
}]'''),
			"_path": p.path,
			"output": {
				"found": cue("_file.$returns.found"),
				"content": cue(r'''[
	if !_file.$returns.found {null},
	(#Decoded & {
		#text: _file.$returns.content
		#json: strings.HasSuffix(_path, ".json")
		#yaml: strings.HasSuffix(_path, ".yaml") || strings.HasSuffix(_path, ".yml")
	}).out,
][0]'''),
			},
		},
	},
	imports=["encoding/json", "encoding/yaml", "strings", "vela/registry"],
	helpers={
		# Text decoded as JSON or YAML when it is marked as such, and kept as a string otherwise.
		"#Decoded": {
			"#text": cue("string"),
			"#json": cue("bool"),
			"#yaml": cue("bool"),
			"out": cue(r'''[
	if #json {json.Unmarshal(#text)},
	if #yaml {yaml.Unmarshal(#text)},
	#text,
][0]'''),
		},
	},
))
