// vela-app, generated from its CUE by structured.GenerateSDK.
import { all, and, anyType, boolType, call, Clause, context, cue, decl, def, Doc, each, eq, firstOf, For, gt, hidden, If, len, Let, listType, local, mapType, ne, not, oneOf, optional, or, paramRefs, rawParam, sourceSchema, stringType, t } from "../../ts/typed";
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
const c = local("c");
const n = local("n");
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
			[service]: anyType,
			out: firstOf(each(If(cue("(*#service.cluster | \"\") != \"\"")), oneOf("").default(service.cluster)), "local"),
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
		services: mapType({
			healthy: boolType,
			clusters: mapType({
				healthy: boolType,
				message: stringType,
				namespace: stringType,
			}),
		}),
	},
	params: decl({
		"name": t.string().describe("Name of the Application to read"),
		"namespace": t.string().describe("Namespace it lives in. Defaults to the consuming Application's own.").optional(),
	}),
	run: {
		[ns]: oneOf(ctx.namespace).default(p.namespace),
		[app]: call(kube.Get, {
			resource: all(application_, {
				[name]: p.name,
				[namespace]: ns,
			}),
		}),
		[status]: oneOf({}).default(app.$returns.status),
		[services]: oneOf([]).default(status.services),
		[placed]: [
			each(For("s", services), {
				name: s.name,
				cluster: cue("(#ClusterOf \u0026 {#service: s}).out"),
				healthy: s.healthy,
				message: oneOf("").default(s.message),
				namespace: oneOf("").default(s.namespace),
			}),
		],
		[names]: [
			each(For("n", cue("{for p in _placed {\"\\(p.name)\": p.name}}")), n),
		],
		[clusters]: [
			each(For("c", cue("{for p in _placed {\"\\(p.cluster)\": p.cluster}}")), c),
		],
		output: {
			name: p.name,
			namespace: ns,
			phase: oneOf("unknown").default(status.status),
			healthy: and(gt(len(services), 0), eq(len([
				each(Clause("for s in _services if !s.healthy"), s),
			]), 0)),
			[If(status.latestRevision.isSet())]: {
				revision: status.latestRevision.name,
			},
			[If(status.workflow.isSet())]: {
				workflow: {
					mode: oneOf("").default(status.workflow.mode),
					phase: oneOf("unknown").default(status.workflow.status),
					suspend: oneOf(false).default(status.workflow.suspend),
					terminated: oneOf(false).default(status.workflow.terminated),
					finished: oneOf(false).default(status.workflow.finished),
					message: oneOf("").default(status.workflow.message),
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
