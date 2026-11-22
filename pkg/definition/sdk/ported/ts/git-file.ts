// git-file, generated from its CUE by structured.GenerateSDK.
import { all, and, anyType, boolType, call, Clause, context, cue, decl, def, Doc, each, eq, field, firstOf, fmt, For, hidden, If, Let, ne, not, or, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { defineSource } from "../../ts/roles";
import { json, strings, yaml } from "../../ts/stdlib";
import { registry } from "../../ts/source";

const p = paramRefs();
const ctx = context();
const decoded = def("Decoded");
const json_ = def("json");
const text = def("text");
const yaml_ = def("yaml");
const file = hidden("file");
const path = hidden("path");

console.log(defineSource({
	name: "git-file",
	imports: ["vela/registry"],
	helpers: {
		// Text decoded as JSON or YAML when it is marked as such, and kept as a string otherwise.
		[decoded]: {
			[text]: stringType,
			[json_]: boolType,
			[yaml_]: boolType,
			out: firstOf(each(If(json_), json.unmarshal(text)), each(If(yaml_), yaml.unmarshal(text)), text),
		},
	},
	description: "Reads a file from a registry configured in this cluster, optionally at a given branch or tag. YAML and JSON are parsed; anything else comes back as a string.",
	schema: {
		content: anyType,
		found: boolType,
	},
	storage: {
		storageTTL: "30m",
		onStaleFailure: "use-stale",
	},
	params: decl({
		"registry": t.string().describe("Name of a registry configured in this cluster"),
		"path": t.string().describe("Path of the file within that registry"),
		"ref": t.string().describe("Branch, tag or commit to read at. Defaults to whatever the registry pinned.").optional(),
		"required": t.bool().describe("Fail resolution when the file is absent. Set false to read an optional file, which then resolves with found: false and content: null.").default(true),
	}),
	run: {
		[file]: all(registry.ReadFile, {
			$params: {
				registry: p.registry,
				path: p.path,
				[If(p.ref.isSet())]: {
					ref: p.ref,
				},
			},
		}),
		errs: [
			each(If(and(p.required, not(file.$returns.found))), fmt`required file \"${p.path}\" is not in registry \"${p.registry}\"; set required: false to read it as an optional file`),
		],
		[path]: p.path,
		output: {
			found: file.$returns.found,
			content: firstOf(each(If(not(file.$returns.found)), null), field(all(decoded, {
				[text]: file.$returns.content,
				[json_]: strings.hasSuffix(path, ".json"),
				[yaml_]: or(strings.hasSuffix(path, ".yaml"), strings.hasSuffix(path, ".yml")),
			}), "out")),
		},
	},
}));
