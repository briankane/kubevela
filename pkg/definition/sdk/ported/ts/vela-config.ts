// vela-config, generated from its CUE by structured.GenerateSDK.
import { all, and, anyType, call, Clause, context, cue, decl, Doc, each, eq, For, hidden, If, Let, mapType, ne, not, optional, or, paramRefs, rawParam, sensitive, stringType, t } from "../../ts/typed";
import { defineSource } from "../../ts/roles";
import { velaconfig } from "../../ts/source";

const p = paramRefs();
const ctx = context();
const cfg = hidden("cfg");
const consumerNamespace = hidden("consumerNamespace");

console.log(defineSource({
	name: "vela-config",
	imports: ["vela/velaconfig"],
	description: "Reads a KubeVela Config: its properties, the ConfigTemplate it satisfies, and references to the Secret and named objects that template produced. Output values are never returned, only their references. A Config marked sensitive is refused.",
	schema: {
		[Doc("properties")]: sensitive(),
		properties: anyType,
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
		outputs: mapType({
			apiVersion: stringType,
			kind: stringType,
			name: stringType,
			[optional("namespace")]: stringType,
		}),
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
		[consumerNamespace]: ctx.appNamespace,
		[cfg]: all(velaconfig.Read, {
			$params: {
				name: p.name,
				[If(p.namespace.isSet())]: {
					namespace: p.namespace,
				},
			},
		}),
		output: {
			properties: cfg.$returns.properties,
			template: cfg.$returns.template,
			output: cfg.$returns.output,
			outputs: cfg.$returns.outputs,
		},
	},
}));
