// vela-config, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, ne, not, optional, or, paramRefs, rawParam, sensitive, stringType, t } from "../../ts/typed";
import { defineSource } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(defineSource({
	name: "vela-config",
	imports: ["vela/velaconfig"],
	description: "Reads a KubeVela Config: its properties, the ConfigTemplate it satisfies, and references to the Secret and named objects that template produced. Output values are never returned, only their references. A Config marked sensitive is refused.",
	schema: {
		[Doc("properties")]: sensitive(),
		properties: cue("_"),
		template: {
			name: stringType,
			[optional("namespace")]: stringType,
		},
		output: {
			apiVersion: stringType,
			kind: stringType,
			name: stringType,
			[optional("namespace")]: stringType,
		},
		outputs: cue(String.raw`{
	[string]: {
		apiVersion: string
		kind:       string
		name:       string
		namespace?: string
	}
}`),
	},
	storage: {
		storageTTL: "5m",
		onStaleFailure: "use-stale",
	},
	params: decl({
		"name": t.string().describe("Name of the Config"),
		"namespace": t.string().describe("Namespace it lives in. Defaults to vela-system.").optional(),
	}),
	run: {
		// Which configs a source may read depends on the namespace of the Application it resolves
		// for, so the resolved value is cached per namespace rather than shared across them.
		_consumerNamespace: ctx.appNamespace,
		_cfg: all(cue("velaconfig.#Read"), {
			$params: {
				name: p.name,
				[If(p.namespace.isSet())]: {
					namespace: p.namespace,
				},
			},
		}),
		output: {
			properties: cue("_cfg.$returns.properties"),
			template: cue("_cfg.$returns.template"),
			output: cue("_cfg.$returns.output"),
			outputs: cue("_cfg.$returns.outputs"),
		},
	},
}));
