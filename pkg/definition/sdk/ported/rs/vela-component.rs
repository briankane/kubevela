// vela-component, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::source::*;

/// vela_component publishes vela-component.
pub fn vela_component() -> String {
	let application_ = def("Application");
	let applicationKind = def("ApplicationKind");
	let clusterOf = def("ClusterOf");
	let name = def("name");
	let namespace = def("namespace");
	let service = def("service");
	let liveStatus = local("LiveStatus");
	let app = hidden("app");
	let cluster = hidden("cluster");
	let matches_ = hidden("matches");
	let named = hidden("named");
	let ns = hidden("ns");
	let services = hidden("services");
	let svc = hidden("svc");
	let traits = hidden("traits");
	let p_ = local("p");
	let s = local("s");
	SourceDefinition {
		name: "vela-component",
		imports: vec!["vela/kube"],
		helpers: Some(obj! {
			applicationKind => application(obj! {}),
			// An Application by name and namespace, as kube.#Get takes it.
			application_ => cue(r#"{
	#ApplicationKind
	#name:      string
	#namespace: string
	metadata: {
		name:      #name
		namespace: #namespace
	}
}"#),
			// The cluster an Application's service entry is placed in, the hub reporting none.
			clusterOf => obj! {
				service => any_type(),
				"out" => first_of!(each(If(cue("(*#service.cluster | \"\") != \"\"")), one_of!("").default(service.get("cluster"))), "local"),
			},
			// A source reporting live status: kept for a minute, and never served stale.
			Let("LiveStatus") => all!(source_schema(), obj! {
				"storage" => obj! {
					"storageTTL" => "1m",
					"onStaleFailure" => "fail",
				},
			}),
		}.into_value()),
		with: vec![liveStatus.clone().into_value()],
		description: "The status of one placement of one component of a KubeVela Application - health, message, details and traits keyed by type, the first of each type where a component carries more than one. Status only; never its spec.".into(),
		schema: obj! {
			"name" => string_type(),
			"healthy" => bool_type(),
			"workloadHealthy" => bool_type(),
			"message" => string_type(),
			"details" => map_type(string_type()),
			"cluster" => string_type(),
			"namespace" => string_type(),
			"traits" => map_type(obj! {
				"healthy" => bool_type(),
				"pending" => bool_type(),
				"message" => string_type(),
				"details" => map_type(string_type()),
			}),
		}.into(),
		params: decl(obj! {
			"app" => t::string().describe("Name of the Application"),
			"component" => t::string().describe("Name of the component within it"),
			"namespace" => t::string().describe("Namespace the Application lives in. Defaults to the consumer's own.").optional(),
			"cluster" => t::string().describe("Which placement of the component to read. Defaults to local, the hub.").optional(),
		}).into(),
		run: obj! {
			ns => one_of!(ctx().get("namespace")).default(p("namespace")),
			app => call(KUBE_GET, KubeGetParams {
				resource: as_val(all!(application_.clone(), obj! {
					name => p("app"),
					namespace => ns.clone(),
				})),
				..Default::default()
			}),
			cluster => one_of!("local").default(p("cluster")),
			services => one_of!(arr![]).default(app.get("$returns").get("status").get("services")),
			named => arr![
				each(Clause("for s in _services if s.name == params.component.value"), obj! {
					"cluster" => cue("(#ClusterOf & {#service: s}).out"),
					"svc" => s.clone(),
				}),
			],
			matches_ => arr![
				each(Clause("for p in _named if p.cluster == _cluster"), p_.clone()),
			],
			"errs" => arr![
				each(If(eq(len(named.clone()), 0)), fmt!("application {}/{} reports no component {}", ns.clone(), p("app"), p("component"))),
				each(If(and(gt(len(named.clone()), 0), eq(len(matches_.clone()), 0))), add(fmt!("component {} of application {}/{} is not placed in cluster {}; it is in: ", p("component"), ns.clone(), p("app"), cluster.clone()), strings::join(arr![
					each(For("p", named.clone()), p_.get("cluster")),
				], ", "))),
			],
			svc => first_of!(each(If(gt(len(matches_.clone()), 0)), cue("_matches[0].svc")), obj! {}),
			traits => one_of!(arr![]).default(svc.get("traits")),
			"output" => obj! {
				"name" => p("component"),
				"healthy" => one_of!(false).default(svc.get("healthy")),
				"workloadHealthy" => one_of!(false).default(svc.get("workloadHealthy")),
				"message" => one_of!("").default(svc.get("message")),
				"details" => one_of!(obj! {}).default(svc.get("details")),
				"cluster" => cluster.clone(),
				"namespace" => one_of!(ns.clone()).default(svc.get("namespace")),
				// Keyed by type, so where a component carries two traits of one type the first wins:
				// the guard emits an entry only at the first index of its type.
				"traits" => cue(r#"{
	for i, t in _traits if [for j, u in _traits if u.type == t.type {j}][0] == i {
		"\(t.type)": {
			healthy: t.healthy
			pending: *t.pending | false
			message: *t.message | ""
			details: *t.details | {}
		}
	}
}"#),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
