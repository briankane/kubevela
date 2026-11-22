// vela-component, generated from its CUE by structured.GenerateSDK.
import { add, all, and, anyType, at, boolType, call, Clause, clauses, context, cue, decl, def, Doc, each, embed, eq, field, firstOf, fmt, For, gt, hidden, If, key, len, Let, local, mapType, ne, not, oneOf, or, paramRefs, rawParam, sourceSchema, stringType, t } from "../../ts/typed";
import { defineSource } from "../../ts/roles";
import { application } from "../../ts/kinds";
import { strings } from "../../ts/stdlib";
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
const matches_ = hidden("matches");
const named = hidden("named");
const ns = hidden("ns");
const services = hidden("services");
const svc = hidden("svc");
const traits = hidden("traits");
const i = local("i");
const j = local("j");
const p_ = local("p");
const s = local("s");
const t_ = local("t");
const u = local("u");

console.log(defineSource({
	name: "vela-component",
	imports: ["vela/kube"],
	helpers: {
		[applicationKind]: application({}),
		// An Application by name and namespace, as kube.#Get takes it.
		[application_]: {
			[embed()]: applicationKind,
			[name]: stringType,
			[namespace]: stringType,
			metadata: {
				name: name,
				namespace: namespace,
			},
		},
		// The cluster an Application's service entry is placed in, the hub reporting none.
		[clusterOf]: {
			[service]: anyType,
			out: firstOf(each(If(ne(oneOf("").default(service.cluster), "")), oneOf("").default(service.cluster)), "local"),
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
		details: mapType(stringType),
		cluster: stringType,
		namespace: stringType,
		traits: mapType({
			healthy: boolType,
			pending: boolType,
			message: stringType,
			details: mapType(stringType),
		}),
	},
	params: decl({
		"app": t.string().describe("Name of the Application"),
		"component": t.string().describe("Name of the component within it"),
		"namespace": t.string().describe("Namespace the Application lives in. Defaults to the consumer's own.").optional(),
		"cluster": t.string().describe("Which placement of the component to read. Defaults to local, the hub.").optional(),
	}),
	run: {
		[ns]: oneOf(ctx.namespace).default(p.namespace),
		[app]: call(kube.Get, {
			resource: all(application_, {
				[name]: p.app,
				[namespace]: ns,
			}),
		}),
		[cluster]: oneOf("local").default(p.cluster),
		[services]: oneOf([]).default(app.$returns.status.services),
		[named]: [
			each(clauses(For("s", services), If(eq(s.name, p.component))), {
				cluster: field(all(clusterOf, {
					[service]: s,
				}), "out"),
				svc: s,
			}),
		],
		[matches_]: [
			each(clauses(For("p", named), If(eq(p_.cluster, cluster))), p_),
		],
		errs: [
			each(If(eq(len(named), 0)), fmt`application ${ns}/${p.app} reports no component ${p.component}`),
			each(If(and(gt(len(named), 0), eq(len(matches_), 0))), add(fmt`component ${p.component} of application ${ns}/${p.app} is not placed in cluster ${cluster}; it is in: `, strings.join([
				each(For("p", named), p_.cluster),
			], ", "))),
		],
		[svc]: firstOf(each(If(gt(len(matches_), 0)), field(at(matches_, 0), "svc")), {}),
		[traits]: oneOf([]).default(svc.traits),
		output: {
			name: p.component,
			healthy: oneOf(false).default(svc.healthy),
			workloadHealthy: oneOf(false).default(svc.workloadHealthy),
			message: oneOf("").default(svc.message),
			details: oneOf({}).default(svc.details),
			cluster: cluster,
			namespace: oneOf(ns).default(svc.namespace),
			// Keyed by type, so where a component carries two traits of one type the first wins:
			// the guard emits an entry only at the first index of its type.
			traits: {
				[clauses(For("i, t", traits), If(eq(firstOf(each(clauses(For("j, u", traits), If(eq(u.type, t_.type))), j)), i)))]: {
					[key(fmt`${t_.type}`)]: {
						healthy: t_.healthy,
						pending: oneOf(false).default(t_.pending),
						message: oneOf("").default(t_.message),
						details: oneOf({}).default(t_.details),
					},
				},
			},
		},
	},
}));
