// vela-app, generated from its CUE by structured.GenerateSDK.
import { all, and, boolType, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, listType, local, ne, not, optional, or, paramRefs, rawParam, sourceSchema, stringType, t } from "../../ts/typed";
import { defineSource } from "../../ts/roles";
import { application } from "../../ts/kinds";
import { kube } from "../../ts/source";

const p = paramRefs();
const ctx = context();
const s = local("s");

console.log(defineSource({
	name: "vela-app",
	imports: ["vela/kube"],
	helpers: {
		"#ApplicationKind": application({}),
		// An Application by name and namespace, as kube.#Get takes it.
		"#Application": cue(String.raw`{
	#ApplicationKind
	#name:      string
	#namespace: string
	metadata: {
		name:      #name
		namespace: #namespace
	}
}`),
		// The cluster an Application's service entry is placed in, the hub reporting none.
		"#ClusterOf": {
			"#service": cue("_"),
			out: cue("[if (*#service.cluster | \"\") != \"\" {*#service.cluster | \"\"}, \"local\"][0]"),
		},
		// A source reporting live status: kept for a minute, and never served stale.
		[Let("LiveStatus")]: all(sourceSchema, {
			storage: {
				storageTTL: "1m",
				onStaleFailure: "fail",
			},
		}),
	},
	with: [cue("LiveStatus")],
	description: "The status of another KubeVela Application - phase, overall health, workflow state, and per-component status broken down by the cluster each is placed in. Status only; never its spec.",
	schema: {
		name: stringType,
		namespace: stringType,
		phase: stringType,
		healthy: boolType,
		[optional("revision")]: stringType,
		[optional("workflow")]: {
			mode: stringType,
			phase: stringType,
			suspend: boolType,
			terminated: boolType,
			finished: boolType,
			message: stringType,
		},
		components: listType(stringType),
		clusters: listType(stringType),
		services: cue(String.raw`{
	[string]: {
		healthy: bool
		clusters: [string]: {
			healthy:   bool
			message:   string
			namespace: string
		}
	}
}`),
	},
	params: decl({
		"name": t.string().describe("Name of the Application to read"),
		"namespace": t.string().describe("Namespace it lives in. Defaults to the consuming Application's own.").optional(),
	}),
	run: {
		_ns: cue("*params.namespace.value | context.namespace"),
		_app: call(kube.Get, {
			resource: all(cue("#Application"), {
				"#name": p.name,
				"#namespace": cue("_ns"),
			}),
		}),
		_status: cue("*_app.$returns.status | {}"),
		_services: cue("*_status.services | []"),
		_placed: [
			each(For("s", cue("_services")), {
				name: s.name,
				cluster: cue("(#ClusterOf \u0026 {#service: s}).out"),
				healthy: s.healthy,
				message: cue("*s.message | \"\""),
				namespace: cue("*s.namespace | \"\""),
			}),
		],
		_names: cue("[for n in {for p in _placed {\"\\(p.name)\": p.name}} {n}]"),
		_clusters: cue("[for c in {for p in _placed {\"\\(p.cluster)\": p.cluster}} {c}]"),
		output: {
			name: p.name,
			namespace: cue("_ns"),
			phase: cue("*_status.status | \"unknown\""),
			healthy: and(cue("(len(_services) \u003e 0)"), eq(cue("len([for s in _services if !s.healthy {s}])"), 0)),
			[If(cue("_status.latestRevision").isSet())]: {
				revision: cue("_status.latestRevision.name"),
			},
			[If(cue("_status.workflow").isSet())]: {
				workflow: {
					mode: cue("*_status.workflow.mode | \"\""),
					phase: cue("*_status.workflow.status | \"unknown\""),
					suspend: cue("*_status.workflow.suspend | false"),
					terminated: cue("*_status.workflow.terminated | false"),
					finished: cue("*_status.workflow.finished | false"),
					message: cue("*_status.workflow.message | \"\""),
				},
			},
			components: cue("_names"),
			clusters: cue("_clusters"),
			services: cue(String.raw`{
	for n in _names {
		"\(n)": {
			healthy: len([for p in _placed if p.name == n if !p.healthy {p}]) == 0
			clusters: {
				for p in _placed if p.name == n {
					"\(p.cluster)": {
						healthy:   p.healthy
						message:   p.message
						namespace: p.namespace
					}
				}
			}
		}
	}
}`),
		},
	},
}));
