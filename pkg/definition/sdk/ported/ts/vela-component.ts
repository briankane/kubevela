// vela-component, generated from its CUE by structured.GenerateSDK.
import { add, and, anyType, at, boolType, call, context, decl, def, eq, field, firstOf, fmt, gt, hidden, key, len, Let, listFor, listForKV, local, mapType, ne, objForKV, oneOf, onlyIf, paramRefs, sourceSchema, spread, stringType, t } from "../../ts/typed";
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
const app = kube.Get.hidden("app");
const cluster = hidden("cluster");
const matches_ = hidden("matches");
const named = hidden("named");
const ns = hidden("ns");
const services = hidden("services");
const svc = hidden("svc");
const traits = hidden("traits");

console.log(defineSource({
	name: "vela-component",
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
	description: "The status of one placement of one component of a KubeVela Application - health, message, details and traits keyed by type, the first of each type where a component carries more than one. Status only; never its spec.",
	params: decl({
		"app": t.string().describe("Name of the Application"),
		"component": t.string().describe("Name of the component within it"),
		"namespace": t.string().describe("Namespace the Application lives in. Defaults to the consumer's own.").optional(),
		"cluster": t.string().describe("Which placement of the component to read. Defaults to local, the hub.").optional(),
	}),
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
	run: {
		// The consuming Application's namespace, not the one its component is placed in.
		[ns]: oneOf(ctx.appNamespace).default(p.namespace),
		[app]: call(kube.Get, {
			resource: application_.with({
				[name]: p.app,
				[namespace]: ns,
			}),
		}),
		[cluster]: oneOf("local").default(p.cluster),
		[services]: oneOf([]).default(app.returns().get("status", "services")),
		[named]: listFor(services, (service2) => onlyIf(eq(service2.name, p.component), {
				cluster: field(clusterOf.with({
					[service]: service2,
				}), "out"),
				svc: service2,
			})),
		[matches_]: listFor(named, (named2) => onlyIf(eq(named2.cluster, cluster), named2)),
		errs: [
			onlyIf(eq(len(named), 0), fmt`application ${ns}/${p.app} reports no component ${p.component}`),
			onlyIf(and(gt(len(named), 0), eq(len(matches_), 0)), add(fmt`component ${p.component} of application ${ns}/${p.app} is not placed in cluster ${cluster}; it is in: `, strings.join(listFor(named, (named2) => named2.cluster), ", "))),
		],
		[svc]: firstOf(onlyIf(gt(len(matches_), 0), field(at(matches_, 0), "svc")), {}),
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
				...spread(objForKV(traits, (key_, trait) => onlyIf(eq(firstOf(listForKV(traits, (key2, trait2) => onlyIf(eq(trait2.type, trait.type), key2))), key_), {
						[key(fmt`${trait.type}`)]: {
							healthy: trait.healthy,
							pending: oneOf(false).default(trait.pending),
							message: oneOf("").default(trait.message),
							details: oneOf({}).default(trait.details),
						},
					}))),
			},
		},
	},
}));
