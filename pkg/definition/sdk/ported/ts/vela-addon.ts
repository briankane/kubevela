// vela-addon, generated from its CUE by structured.GenerateSDK.
import { at, boolType, call, context, decl, def, eq, field, firstOf, fmt, gt, hidden, len, Let, local, oneOf, onlyIf, paramRefs, sourceSchema, stringType, t } from "../../ts/typed";
import { defineSource } from "../../ts/roles";
import { application } from "../../ts/kinds";
import { kube } from "../../ts/source";

const p = paramRefs();
const ctx = context();
const applicationKind = def("ApplicationKind");
const liveStatus = local("LiveStatus");
const addonNamespace = hidden("addonNamespace");
const apps = kube.List.hidden("apps");
const found = hidden("found");
const items = hidden("items");

console.log(defineSource({
	name: "vela-addon",
	imports: ["vela/kube"],
	helpers: {
		[applicationKind]: application({}),
		// A source reporting live status: kept for a minute, and never served stale.
		[Let("LiveStatus")]: sourceSchema.with({
			storage: {
				storageTTL: "1m",
				onStaleFailure: "fail",
			},
		}),
	},
	with: [liveStatus],
	description: "Whether a KubeVela addon is installed and running, and the name and namespace of the Application it built - chain into vela-app for the detail. It lists the addon's Applications in vela-system (or the namespace given), so it is for Applications in that namespace; an Application elsewhere needs that namespace to grant it reads (definition.oam.dev/readable-from).",
	params: decl({
		"name": t.string().describe("Name of the addon, as `vela addon list` reports it"),
		"namespace": t.string().describe("Namespace addon Applications are installed into. Set it where the chart was installed with a non-default systemDefinitionNamespace. An Application outside it needs it to grant reads with definition.oam.dev/readable-from.").default("vela-system"),
	}),
	schema: {
		installed: boolType,
		running: boolType,
		app: stringType,
		namespace: stringType,
	},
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
		[items]: oneOf([]).default(apps.returns().get("items")),
		[found]: gt(len(items), 0),
		output: {
			installed: found,
			running: firstOf(onlyIf(found, onlyIf(eq(oneOf("").default(field(at(items, 0), "status", "status")), "running"), true)), false),
			app: firstOf(onlyIf(found, field(at(items, 0), "metadata", "name")), ""),
			namespace: addonNamespace,
		},
	},
}));
