// vela-app, generated from its CUE by structured.GenerateSDK.
import { and, anyType, boolType, call, context, decl, def, eq, field, firstOf, fmt, gt, hidden, If, key, len, Let, listFor, listType, local, mapType, ne, not, objFor, oneOf, onlyIf, optional, paramRefs, sourceSchema, spread, stringType, t } from "../../ts/typed";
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
const app = kube.Get.hidden("app");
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
			...spread(applicationKind),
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
		[Let("LiveStatus")]: sourceSchema.with({
			storage: {
				storageTTL: "1m",
				onStaleFailure: "fail",
			},
		}),
	},
	with: [liveStatus],
	description: "The status of another KubeVela Application - phase, overall health, workflow state, and per-component status broken down by the cluster each is placed in. Status only; never its spec.",
	params: decl({
		"name": t.string().describe("Name of the Application to read"),
		"namespace": t.string().describe("Namespace it lives in. Defaults to the consuming Application's own.").optional(),
	}),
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
	run: {
		[ns]: oneOf(ctx.namespace).default(p.namespace),
		[app]: call(kube.Get, {
			resource: application_.with({
				[name]: p.name,
				[namespace]: ns,
			}),
		}),
		[status]: oneOf({}).default(app.returns().get("status")),
		[services]: oneOf([]).default(status.services),
		[placed]: listFor(services, (service2) => ({
				name: service2.name,
				cluster: field(clusterOf.with({
					[service]: service2,
				}), "out"),
				healthy: service2.healthy,
				message: oneOf("").default(service2.message),
				namespace: oneOf("").default(service2.namespace),
			})),
		[names]: listFor({
			...spread(objFor(placed, (placed2) => ({
					[key(fmt`${placed2.name}`)]: placed2.name,
				}))),
		}, (item) => item),
		[clusters]: listFor({
			...spread(objFor(placed, (placed2) => ({
					[key(fmt`${placed2.cluster}`)]: placed2.cluster,
				}))),
		}, (item) => item),
		output: {
			name: p.name,
			namespace: ns,
			phase: oneOf("unknown").default(status.status),
			healthy: and(gt(len(services), 0), eq(len(listFor(services, (service2) => onlyIf(not(service2.healthy), service2))), 0)),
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
				...spread(objFor(names, (name2) => ({
						[key(fmt`${name2}`)]: {
							healthy: eq(len(listFor(placed, (placed2) => onlyIf(eq(placed2.name, name2), onlyIf(not(placed2.healthy), placed2)))), 0),
							clusters: {
								...spread(objFor(placed, (placed2) => onlyIf(eq(placed2.name, name2), {
										[key(fmt`${placed2.cluster}`)]: {
											healthy: placed2.healthy,
											message: placed2.message,
											namespace: placed2.namespace,
										},
									}))),
							},
						},
					}))),
			},
		},
	},
}));
