// git-file, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.source.*

private val decoded = def("Decoded")
private val json = def("json")
private val text = def("text")
private val yaml = def("yaml")
private val file = hidden("file")
private val path = hidden("path")

/** gitFile publishes git-file. */
fun gitFile(): String = defineSource(
	name = "git-file",
	imports = listOf("encoding/json", "encoding/yaml", "strings", "vela/registry"),
	helpers = obj(
		// Text decoded as JSON or YAML when it is marked as such, and kept as a string otherwise.
		decoded to obj(
			text to stringType,
			json to boolType,
			yaml to boolType,
			"out" to cue("""[
	if #json {json.Unmarshal(#text)},
	if #yaml {yaml.Unmarshal(#text)},
	#text,
][0]"""),
		),
	),
	description = "Reads a file from a registry configured in this cluster, optionally at a given branch or tag. YAML and JSON are parsed; anything else comes back as a string.",
	schema = obj(
		"content" to anyType,
		"found" to boolType,
	),
	storage = obj(
		"storageTTL" to "30m",
		"onStaleFailure" to "use-stale",
	),
	params = decl(obj(
		"registry" to t.string().describe("Name of a registry configured in this cluster"),
		"path" to t.string().describe("Path of the file within that registry"),
		"ref" to t.string().describe("Branch, tag or commit to read at. Defaults to whatever the registry pinned.").optional(),
		"required" to t.bool().describe("Fail resolution when the file is absent. Set false to read an optional file, which then resolves with found: false and content: null.").default(true),
	)),
	run = obj(
		file to all(RegistryReadFile, obj(
			"\$params" to obj(
				"registry" to p("registry"),
				"path" to p("path"),
				If(p("ref").isSet()) to obj(
					"ref" to p("ref"),
				),
			),
		)),
		"errs" to cue("[if params.required.value && !_file.\$returns.found {\n\t\"required file \\\"\\(params.path.value)\\\" is not in registry \\\"\\(params.registry.value)\\\"; set required: false to read it as an optional file\"\n}]"),
		path to p("path"),
		"output" to obj(
			"found" to file["\$returns"]["found"],
			"content" to cue("[\n\tif !_file.\$returns.found {null},\n\t(#Decoded & {\n\t\t#text: _file.\$returns.content\n\t\t#json: strings.HasSuffix(_path, \".json\")\n\t\t#yaml: strings.HasSuffix(_path, \".yaml\") || strings.HasSuffix(_path, \".yml\")\n\t}).out,\n][0]"),
		),
	),
)
