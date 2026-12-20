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
	let app = KUBE_GET.hidden("app");
	let cluster = hidden("cluster");
	let matches_ = hidden("matches");
	let named = hidden("named");
	let ns = hidden("ns");
	let services = hidden("services");
	let svc = hidden("svc");
	let traits = hidden("traits");
	SourceDefinition {
		name: "vela-component",
		imports: vec!["vela/kube"],
		helpers: Some(obj! {
			applicationKind => application(obj! {}),
			// An Application by name and namespace, as kube.#Get takes it.
			application_ => obj! {
				..applicationKind.clone(),
				name => string_type(),
				namespace => string_type(),
				"metadata" => obj! {
					"name" => name.clone(),
					"namespace" => namespace.clone(),
				},
			},
			// The cluster an Application's service entry is placed in, the hub reporting none.
			clusterOf => obj! {
				service => any_type(),
				"out" => first_of!(only_if(ne(one_of!("").default(service.get("cluster")), ""), one_of!("").default(service.get("cluster"))), "local"),
			},
			// A source reporting live status: kept for a minute, and never served stale.
			Let("LiveStatus") => source_schema().with(obj! {
				"storage" => obj! {
					"storageTTL" => "1m",
					"onStaleFailure" => "fail",
				},
			}),
		}.into_value()),
		with: vec![liveStatus.clone().into_value()],
		description: "The status of one placement of one component of a KubeVela Application - health, message, details and traits keyed by type, the first of each type where a component carries more than one. Status only; never its spec.".into(),
		params: decl(obj! {
			"app" => t::string().describe("Name of the Application"),
			"component" => t::string().describe("Name of the component within it"),
			"namespace" => t::string().describe("Namespace the Application lives in. Defaults to the consumer's own.").optional(),
			"cluster" => t::string().describe("Which placement of the component to read. Defaults to local, the hub.").optional(),
		}).into(),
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
		run: obj! {
			// The consuming Application's namespace, not the one its component is placed in.
			ns => one_of!(ctx().get("appNamespace")).default(p("namespace")),
			app => call(KUBE_GET, KubeGetParams {
				resource: as_val(application_.clone().with(obj! {
					name => p("app"),
					namespace => ns.clone(),
				})),
				..Default::default()
			}),
			cluster => one_of!("local").default(p("cluster")),
			services => one_of!(arr![]).default(app.returns().0.get(["status", "services"])),
			named => list_for(services.clone(), |service2| only_if(eq(service2.get("name"), p("component")), obj! {
					"cluster" => field!(clusterOf.clone().with(obj! {
						service => service2.clone(),
					}), "out"),
					"svc" => service2.clone(),
				})),
			matches_ => list_for(named.clone(), |named2| only_if(eq(named2.get("cluster"), cluster.clone()), named2.clone())),
			"errs" => arr![
				only_if(eq(len(named.clone()), 0), fmt!("application {}/{} reports no component {}", ns.clone(), p("app"), p("component"))),
				only_if(and(gt(len(named.clone()), 0), eq(len(matches_.clone()), 0)), add(fmt!("component {} of application {}/{} is not placed in cluster {}; it is in: ", p("component"), ns.clone(), p("app"), cluster.clone()), strings::join(list_for(named.clone(), |named2| named2.get("cluster")), ", "))),
			],
			svc => first_of!(only_if(gt(len(matches_.clone()), 0), field!(at(matches_.clone(), 0), "svc")), obj! {}),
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
				"traits" => obj! {
					..obj_for_kv(traits.clone(), |key_, trait_| only_if(eq(first_of!(list_for_kv(traits.clone(), |key2, trait2| only_if(eq(trait2.get("type"), trait_.get("type")), key2.clone()))), key_.clone()), obj! {
							key(fmt!("{}", trait_.get("type"))) => obj! {
								"healthy" => trait_.get("healthy"),
								"pending" => one_of!(false).default(trait_.get("pending")),
								"message" => one_of!("").default(trait_.get("message")),
								"details" => one_of!(obj! {}).default(trait_.get("details")),
							},
						})),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
