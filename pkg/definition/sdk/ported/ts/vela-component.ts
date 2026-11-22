// vela-component, generated from its CUE by structured.GenerateSDK.
import { all, and, boolType, call, Clause, context, cue, decl, def, Doc, each, eq, For, hidden, If, Let, local, ne, not, or, paramRefs, rawParam, sourceSchema, stringType, t } from "../../ts/typed";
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
const cluster = hidden("cluster");
const matches = hidden("matches");
const named = hidden("named");
const ns = hidden("ns");
const services = hidden("services");
const svc = hidden("svc");
const traits = hidden("traits");
const s = local("s");

console.log(defineSource({
	name: "vela-component",
	imports: ["strings", "vela/kube"],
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
	description: "The status of one placement of one component of a KubeVela Application - health, message, details and traits keyed by type, the first of each type where a component carries more than one. Status only; never its spec.",
	schema: {
		name: stringType,
		healthy: boolType,
		workloadHealthy: boolType,
		message: stringType,
		details: cue(String.raw`{
	[string]: string
}`),
		cluster: stringType,
		namespace: stringType,
		traits: cue(String.raw`{
	[string]: {
		healthy: bool
		pending: bool
		message: string
		details: [string]: string
	}
}`),
	},
	params: decl({
		"app": t.string().describe("Name of the Application"),
		"component": t.string().describe("Name of the component within it"),
		"namespace": t.string().describe("Namespace the Application lives in. Defaults to the consumer's own.").optional(),
		"cluster": t.string().describe("Which placement of the component to read. Defaults to local, the hub.").optional(),
	}),
	run: {
		[ns]: cue("*params.namespace.value | context.namespace"),
		[app]: call(kube.Get, {
			resource: all(application_, {
				[name]: p.app,
				[namespace]: ns,
			}),
		}),
		[cluster]: cue("*params.cluster.value | \"local\""),
		[services]: cue("*_app.$returns.status.services | []"),
		[named]: [
			each(Clause("for s in _services if s.name == params.component.value"), {
				cluster: cue("(#ClusterOf \u0026 {#service: s}).out"),
				svc: s,
			}),
		],
		[matches]: cue("[for p in _named if p.cluster == _cluster {p}]"),
		errs: cue(String.raw`[
	if len(_named) == 0 {
		"application \(_ns)/\(params.app.value) reports no component \(params.component.value)"
	},
	if len(_named) > 0 && len(_matches) == 0 {
		"component \(params.component.value) of application \(_ns)/\(params.app.value) is not placed in cluster \(_cluster); it is in: " +
		strings.Join([for p in _named {p.cluster}], ", ")
	},
]`),
		[svc]: cue("[if len(_matches) \u003e 0 {_matches[0].svc}, {}][0]"),
		[traits]: cue("*_svc.traits | []"),
		output: {
			name: p.component,
			healthy: cue("*_svc.healthy | false"),
			workloadHealthy: cue("*_svc.workloadHealthy | false"),
			message: cue("*_svc.message | \"\""),
			details: cue("*_svc.details | {}"),
			cluster: cluster,
			namespace: cue("*_svc.namespace | _ns"),
			// Keyed by type, so where a component carries two traits of one type the first wins:
			// the guard emits an entry only at the first index of its type.
			traits: cue(String.raw`{
	for i, t in _traits if [for j, u in _traits if u.type == t.type {j}][0] == i {
		"\(t.type)": {
			healthy: t.healthy
			pending: *t.pending | false
			message: *t.message | ""
			details: *t.details | {}
		}
	}
}`),
		},
	},
}));
