// git-file, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.source.*

private val decoded = def("Decoded")
private val json_ = def("json")
private val text = def("text")
private val yaml_ = def("yaml")
private val file = hidden("file")
private val path = hidden("path")

/** gitFile publishes git-file. */
fun gitFile(): String = defineSource(
	name = "git-file",
	imports = listOf("vela/registry"),
	helpers = obj(
		// Text decoded as JSON or YAML when it is marked as such, and kept as a string otherwise.
		decoded to obj(
			text to stringType,
			json_ to boolType,
			yaml_ to boolType,
			"out" to firstOf(each(If(json_), json.unmarshal(text)), each(If(yaml_), yaml.unmarshal(text)), text),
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
		"errs" to arr(
			each(If(and(p("required"), not(file["\$returns"]["found"]))), fmt("required file \"{}\" is not in registry \"{}\"; set required: false to read it as an optional file", p("path"), p("registry"))),
		),
		path to p("path"),
		"output" to obj(
			"found" to file["\$returns"]["found"],
			"content" to firstOf(each(If(not(file["\$returns"]["found"])), null), field(all(decoded, obj(
				text to file["\$returns"]["content"],
				json_ to strings.hasSuffix(path, ".json"),
				yaml_ to or(strings.hasSuffix(path, ".yaml"), strings.hasSuffix(path, ".yml")),
			)), "out")),
		),
	),
)
