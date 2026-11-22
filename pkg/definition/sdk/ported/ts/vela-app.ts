// vela-app, generated from its CUE by structured.GenerateSDK.
import { all, and, anyType, boolType, call, context, decl, def, embed, eq, field, firstOf, fmt, gt, hidden, If, key, len, Let, listFor, listType, local, mapType, ne, not, objFor, oneOf, onlyIf, optional, paramRefs, sourceSchema, stringType, t } from "../../ts/typed";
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

console.log(defineSource({
	name: "vela-app",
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
			out: firstOf(onlyIf(ne(oneOf("").default(service.cluster), ""), oneOf("").default(service.cluster)), "local"),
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
			listFor(services, (s) => ({
					name: s.name,
					cluster: field(all(clusterOf, {
						[service]: s,
					}), "out"),
					healthy: s.healthy,
					message: oneOf("").default(s.message),
					namespace: oneOf("").default(s.namespace),
				})),
		],
		[names]: [
			listFor({
				[embed()]: objFor(placed, (p_) => ({
						[key(fmt`${p_.name}`)]: p_.name,
					})),
			}, (n) => n),
		],
		[clusters]: [
			listFor({
				[embed()]: objFor(placed, (p_) => ({
						[key(fmt`${p_.cluster}`)]: p_.cluster,
					})),
			}, (c) => c),
		],
		output: {
			name: p.name,
			namespace: ns,
			phase: oneOf("unknown").default(status.status),
			healthy: and(gt(len(services), 0), eq(len([
				listFor(services, (s) => onlyIf(not(s.healthy), s)),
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
			services: {
				[embed()]: objFor(names, (n) => ({
						[key(fmt`${n}`)]: {
							healthy: eq(len([
								listFor(placed, (p_) => onlyIf(eq(p_.name, n), onlyIf(not(p_.healthy), p_))),
							]), 0),
							clusters: {
								[embed()]: objFor(placed, (p_) => onlyIf(eq(p_.name, n), {
										[key(fmt`${p_.cluster}`)]: {
											healthy: p_.healthy,
											message: p_.message,
											namespace: p_.namespace,
										},
									})),
							},
						},
					})),
			},
		},
	},
}));
