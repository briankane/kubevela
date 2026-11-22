// vela-app, generated from its CUE by structured.GenerateSDK.
import { all, and, boolType, call, Clause, context, cue, decl, def, Doc, each, eq, For, hidden, If, Let, listType, local, ne, not, optional, or, paramRefs, rawParam, sourceSchema, stringType, t } from "../../ts/typed";
import { defineSource } from "../../ts/roles";
import { application } from "../../ts/kinds";
import { kube } from "../../ts/source";

const p = paramRefs();
const ctx = context();
const application_ = def("Application");
const applicationKind = def("ApplicationKind");
const clusterOf = def("ClusterOf");
const name = def("name");
const namespace = def("namespace");
const service = def("service");
const liveStatus = local("LiveStatus");
const app = hidden("app");
const clusters = hidden("clusters");
const names = hidden("names");
const ns = hidden("ns");
const placed = hidden("placed");
const services = hidden("services");
const status = hidden("status");
const s = local("s");

console.log(defineSource({
	name: "vela-app",
	imports: ["vela/kube"],
	helpers: {
		[applicationKind]: application({}),
		// An Application by name and namespace, as kube.#Get takes it.
		[application_]: cue(String.raw`{
	#ApplicationKind
	#name:      string
	#namespace: string
	metadata: {
		name:      #name
		namespace: #namespace
	}
}`),
		// The cluster an Application's service entry is placed in, the hub reporting none.
		[clusterOf]: {
			[service]: cue("_"),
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
	with: [liveStatus],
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
		[ns]: cue("*params.namespace.value | context.namespace"),
		[app]: call(kube.Get, {
			resource: all(application_, {
				[name]: p.name,
				[namespace]: ns,
			}),
		}),
		[status]: cue("*_app.$returns.status | {}"),
		[services]: cue("*_status.services | []"),
		[placed]: [
			each(For("s", services), {
				name: s.name,
				cluster: cue("(#ClusterOf \u0026 {#service: s}).out"),
				healthy: s.healthy,
				message: cue("*s.message | \"\""),
				namespace: cue("*s.namespace | \"\""),
			}),
		],
		[names]: cue("[for n in {for p in _placed {\"\\(p.name)\": p.name}} {n}]"),
		[clusters]: cue("[for c in {for p in _placed {\"\\(p.cluster)\": p.cluster}} {c}]"),
		output: {
			name: p.name,
			namespace: ns,
			phase: cue("*_status.status | \"unknown\""),
			healthy: and(cue("(len(_services) \u003e 0)"), eq(cue("len([for s in _services if !s.healthy {s}])"), 0)),
			[If(status.latestRevision.isSet())]: {
				revision: status.latestRevision.name,
			},
			[If(status.workflow.isSet())]: {
				workflow: {
					mode: cue("*_status.workflow.mode | \"\""),
					phase: cue("*_status.workflow.status | \"unknown\""),
					suspend: cue("*_status.workflow.suspend | false"),
					terminated: cue("*_status.workflow.terminated | false"),
					finished: cue("*_status.workflow.finished | false"),
					message: cue("*_status.workflow.message | \"\""),
				},
			},
			components: names,
			clusters: clusters,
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
