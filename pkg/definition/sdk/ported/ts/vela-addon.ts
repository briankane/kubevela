// vela-addon, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";
import { kube } from "../../ts/source";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "source",
	name: "vela-addon",
	imports: ["vela/kube"],
	helpers: {
		"#ApplicationKind": {
			apiVersion: "core.oam.dev/v1beta1",
			kind: "Application",
		},
		// A source reporting live status: kept for a minute, and never served stale.
		[Let("LiveStatus")]: all(cue("definition.#Source"), {
			storage: {
				storageTTL: "1m",
				onStaleFailure: "fail",
			},
		}),
	},
	spec: all(cue("LiveStatus"), {
		description: "Whether a KubeVela addon is installed and running, and the name and namespace of the Application it built - chain into vela-app for the detail.",
		schema: {
			installed: cue("bool"),
			running: cue("bool"),
			app: cue("string"),
			namespace: cue("string"),
		},
		params: decl({
			"name": t.string().describe("Name of the addon, as `vela addon list` reports it"),
			"namespace": t.string().describe("Namespace addon Applications are installed into. Set it where the chart was installed with a non-default systemDefinitionNamespace.").default("vela-system"),
		}),
		run: {
			// interpolated, so the parameter's default is settled before it meets kube.#List's own default for filter.namespace
			_addonNamespace: cue("\"\\(params.namespace.value)\""),
			_apps: call(kube.List, {
				resource: cue("#ApplicationKind"),
				filter: {
					namespace: cue("_addonNamespace"),
					matchingLabels: {
						"addons.oam.dev/name": p.name,
					},
				},
			}),
			_items: cue("*_apps.$returns.items | []"),
			_found: cue("len(_items) \u003e 0"),
			output: {
				installed: cue("_found"),
				running: cue("[if _found if (*_items[0].status.status | \"\") == \"running\" {true}, false][0]"),
				app: cue("[if _found {_items[0].metadata.name}, \"\"][0]"),
				namespace: cue("_addonNamespace"),
			},
		},
	}),
}));
