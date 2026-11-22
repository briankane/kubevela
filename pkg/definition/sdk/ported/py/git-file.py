"""git-file, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, any_type, bool_type, call, context,
                                     cue, decl, def_, each, eq, hidden, ne, not_, or_, param_refs, raw_param,
                                     string_type)
from vela_definitions.roles import define_source
from vela_definitions.source import RegistryReadFile

p = param_refs()
ctx = context()
decoded = def_("Decoded")
json = def_("json")
text = def_("text")
yaml = def_("yaml")
file = hidden("file")
path = hidden("path")

print(define_source(
	"git-file",
	imports=["encoding/json", "encoding/yaml", "strings", "vela/registry"],
	helpers={
		# Text decoded as JSON or YAML when it is marked as such, and kept as a string otherwise.
		decoded: {
			text: string_type,
			json: bool_type,
			yaml: bool_type,
			"out": cue(r'''[
	if #json {json.Unmarshal(#text)},
	if #yaml {yaml.Unmarshal(#text)},
	#text,
][0]'''),
		},
	},
	description="Reads a file from a registry configured in this cluster, optionally at a given branch or tag. YAML and JSON are parsed; anything else comes back as a string.",
	schema={
		"content": any_type,
		"found": bool_type,
	},
	storage={
		"storageTTL": "30m",
		"onStaleFailure": "use-stale",
	},
	params=decl({
		"registry": string().describe("Name of a registry configured in this cluster"),
		"path": string().describe("Path of the file within that registry"),
		"ref": string().describe("Branch, tag or commit to read at. Defaults to whatever the registry pinned.").optional(),
		"required": boolean().describe("Fail resolution when the file is absent. Set false to read an optional file, which then resolves with found: false and content: null.").default(True),
	}),
	run={
		file: all_of(RegistryReadFile, {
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
		path: p.path,
		"output": {
			"found": file["$returns"].found,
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
))
