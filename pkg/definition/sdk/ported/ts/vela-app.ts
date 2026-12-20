// vela-app, generated from its CUE by structured.GenerateSDK.
import { and, anyType, at, boolType, call, context, decl, def, eq, field, firstOf, fmt, gt, hidden, If, key, len, Let, listFor, listForKV, listType, local, mapType, ne, not, objFor, objForKV, oneOf, onlyIf, optional, paramRefs, sourceSchema, spread, stringType, t } from "../../ts/typed";
import { defineSource } from "../../ts/roles";
import { application } from "../../ts/kinds";
import { json } from "../../ts/stdlib";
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
const annos = hidden("annos");
const app = kube.Get.hidden("app");
const clusters = hidden("clusters");
const labels = hidden("labels");
const names = hidden("names");
const ns = hidden("ns");
const placed = hidden("placed");
const placedByName = hidden("placedByName");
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
	description: "The status of another KubeVela Application - phase, overall health, workflow state, and per-component status broken down by the cluster each is placed in; for a crate's Application, the crate version, the registry, range and revision it was read at, which of its lines installed and the definition module each line was read from. It reads the Application's status, and a crate Application's labels and annotations; never its spec.",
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
		[optional("crate")]: {
			name: stringType,
			version: stringType,
			lines: mapType(boolType),
			lineSources: mapType({
				name: stringType,
				version: stringType,
				[optional("registry")]: stringType,
				[optional("range")]: stringType,
				[optional("revision")]: stringType,
			}),
			[optional("origin")]: {
				name: stringType,
				version: stringType,
				[optional("registry")]: stringType,
				[optional("range")]: stringType,
				[optional("revision")]: stringType,
			},
		},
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
		// The consuming Application's namespace, not the one its component is placed in.
		[ns]: oneOf(ctx.appNamespace).default(p.namespace),
		[app]: call(kube.Get, {
			resource: application_.with({
				[name]: p.name,
				[namespace]: ns,
			}),
		}),
		[status]: oneOf({}).default(app.returns().get("status")),
		[labels]: oneOf({}).default(app.returns().get("metadata", "labels")),
		[annos]: oneOf({}).default(app.returns().get("metadata", "annotations")),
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
		// Each component's placements in order, keyed by name and then position, so a
		// component's are found without scanning every placement.
		[placedByName]: {
			...spread(objForKV(placed, (key_, placed2) => ({
					[key(fmt`${placed2.name}`)]: {
						[key(fmt`${key_}`)]: placed2,
					},
				}))),
		},
		[names]: listForKV(placedByName, (key_, placedByName2) => key_),
		// Keyed to true, not to p.cluster: a key every placement in a cluster sets to a
		// computed value costs the evaluator quadratic time in their number.
		[clusters]: listForKV({
			...spread(objFor(placed, (placed2) => ({
					[key(fmt`${placed2.cluster}`)]: true,
				}))),
		}, (key_, item) => key_),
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
			[If(at(labels, "definition.oam.dev/crate").isSet())]: {
				crate: {
					name: at(labels, "definition.oam.dev/crate"),
					// definition.oam.dev/crate-version is 1.12.0-alpha.3's spelling of
					// crates.oam.dev/version, read until v1.13.
					version: firstOf(onlyIf(at(annos, "crates.oam.dev/version").isSet(), at(annos, "crates.oam.dev/version")), onlyIf(at(annos, "definition.oam.dev/crate-version").isSet(), at(annos, "definition.oam.dev/crate-version")), ""),
					lines: firstOf(onlyIf(at(annos, "crates.oam.dev/lines").isSet(), json.unmarshal(at(annos, "crates.oam.dev/lines"))), {}),
					lineSources: firstOf(onlyIf(at(annos, "crates.oam.dev/line-sources").isSet(), json.unmarshal(at(annos, "crates.oam.dev/line-sources"))), {}),
					[If(at(annos, "crates.oam.dev/origin").isSet())]: {
						origin: json.unmarshal(at(annos, "crates.oam.dev/origin")),
					},
				},
			},
			components: names,
			clusters: clusters,
			services: {
				...spread(objForKV(placedByName, (key_, placedByName2) => ({
						[key(fmt`${key_}`)]: {
							healthy: eq(len(listForKV(placedByName2, (key2, placedByName22) => onlyIf(not(placedByName22.healthy), placedByName22))), 0),
							clusters: {
								...spread(objForKV(placedByName2, (key2, placedByName22) => ({
										[key(fmt`${placedByName22.cluster}`)]: {
											healthy: placedByName22.healthy,
											message: placedByName22.message,
											namespace: placedByName22.namespace,
										},
									}))),
							},
						},
					}))),
			},
		},
	},
}));
