// vela-addon, generated from its CUE by structured.GenerateSDK.
import { all, and, at, boolType, call, Clause, clauses, context, cue, decl, def, Doc, each, eq, field, firstOf, fmt, For, gt, hidden, If, len, Let, local, ne, not, oneOf, or, paramRefs, rawParam, sourceSchema, stringType, t } from "../../ts/typed";
import { defineSource } from "../../ts/roles";
import { application } from "../../ts/kinds";
import { kube } from "../../ts/source";

const p = paramRefs();
const ctx = context();
const applicationKind = def("ApplicationKind");
const liveStatus = local("LiveStatus");
const addonNamespace = hidden("addonNamespace");
const apps = hidden("apps");
const found = hidden("found");
const items = hidden("items");

console.log(defineSource({
	name: "vela-addon",
	imports: ["vela/kube"],
	helpers: {
		[applicationKind]: application({}),
		// A source reporting live status: kept for a minute, and never served stale.
		[Let("LiveStatus")]: all(sourceSchema, {
			storage: {
				storageTTL: "1m",
				onStaleFailure: "fail",
			},
		}),
	},
	with: [liveStatus],
	description: "Whether a KubeVela addon is installed and running, and the name and namespace of the Application it built - chain into vela-app for the detail.",
	schema: {
		installed: boolType,
		running: boolType,
		app: stringType,
		namespace: stringType,
	},
	params: decl({
		"name": t.string().describe("Name of the addon, as `vela addon list` reports it"),
		"namespace": t.string().describe("Namespace addon Applications are installed into. Set it where the chart was installed with a non-default systemDefinitionNamespace.").default("vela-system"),
	}),
	run: {
		// interpolated, so the parameter's default is settled before it meets kube.#List's own default for filter.namespace
		[addonNamespace]: fmt`${p.namespace}`,
		[apps]: call(kube.List, {
			resource: applicationKind,
			filter: {
				namespace: addonNamespace,
				matchingLabels: {
					"addons.oam.dev/name": p.name,
				},
			},
		}),
		[items]: oneOf([]).default(apps.$returns.items),
		[found]: gt(len(items), 0),
		output: {
			installed: found,
			running: firstOf(each(clauses(If(found), If(eq(oneOf("").default(field(at(items, 0), "status", "status")), "running"))), true), false),
			app: firstOf(each(If(found), field(at(items, 0), "metadata", "name")), ""),
			namespace: addonNamespace,
		},
	},
}));
