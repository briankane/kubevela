// vela-app, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::source::*;

/// vela_app publishes vela-app.
pub fn vela_app() -> String {
	let application_ = def("Application");
	let applicationKind = def("ApplicationKind");
	let clusterOf = def("ClusterOf");
	let name = def("name");
	let namespace = def("namespace");
	let service = def("service");
	let liveStatus = local("LiveStatus");
	let app = hidden("app");
	let clusters = hidden("clusters");
	let names = hidden("names");
	let ns = hidden("ns");
	let placed = hidden("placed");
	let services = hidden("services");
	let status = hidden("status");
	let c = local("c");
	let n = local("n");
	let p_ = local("p");
	let s = local("s");
	SourceDefinition {
		name: "vela-app",
		imports: vec!["vela/kube"],
		helpers: Some(obj! {
			applicationKind => application(obj! {}),
			// An Application by name and namespace, as kube.#Get takes it.
			application_ => obj! {
				embed() => applicationKind.clone(),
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
				"out" => first_of!(each(If(ne(one_of!("").default(service.get("cluster")), "")), one_of!("").default(service.get("cluster"))), "local"),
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
		description: "The status of another KubeVela Application - phase, overall health, workflow state, and per-component status broken down by the cluster each is placed in. Status only; never its spec.".into(),
		schema: obj! {
			"name" => string_type(),
			"namespace" => string_type(),
			"phase" => string_type(),
			"healthy" => bool_type(),
			optional("revision") => string_type(),
			optional("workflow") => obj! {
				"mode" => string_type(),
				"phase" => string_type(),
				"suspend" => bool_type(),
				"terminated" => bool_type(),
				"finished" => bool_type(),
				"message" => string_type(),
			},
			"components" => list_type(string_type()),
			"clusters" => list_type(string_type()),
			"services" => map_type(obj! {
				"healthy" => bool_type(),
				"clusters" => map_type(obj! {
					"healthy" => bool_type(),
					"message" => string_type(),
					"namespace" => string_type(),
				}),
			}),
		}.into(),
		params: decl(obj! {
			"name" => t::string().describe("Name of the Application to read"),
			"namespace" => t::string().describe("Namespace it lives in. Defaults to the consuming Application's own.").optional(),
		}).into(),
		run: obj! {
			ns => one_of!(ctx().get("namespace")).default(p("namespace")),
			app => call(KUBE_GET, KubeGetParams {
				resource: as_val(all!(application_.clone(), obj! {
					name => p("name"),
					namespace => ns.clone(),
				})),
				..Default::default()
			}),
			status => one_of!(obj! {}).default(app.get("$returns").get("status")),
			services => one_of!(arr![]).default(status.get("services")),
			placed => arr![
				each(For("s", services.clone()), obj! {
					"name" => s.get("name"),
					"cluster" => field!(all!(clusterOf.clone(), obj! {
						service => s.clone(),
					}), "out"),
					"healthy" => s.get("healthy"),
					"message" => one_of!("").default(s.get("message")),
					"namespace" => one_of!("").default(s.get("namespace")),
				}),
			],
			names => arr![
				each(For("n", obj! {
					For("p", placed.clone()) => obj! {
						key(fmt!("{}", p_.get("name"))) => p_.get("name"),
					},
				}), n.clone()),
			],
			clusters => arr![
				each(For("c", obj! {
					For("p", placed.clone()) => obj! {
						key(fmt!("{}", p_.get("cluster"))) => p_.get("cluster"),
					},
				}), c.clone()),
			],
			"output" => obj! {
				"name" => p("name"),
				"namespace" => ns.clone(),
				"phase" => one_of!("unknown").default(status.get("status")),
				"healthy" => and(gt(len(services.clone()), 0), eq(len(arr![
					each(clauses!(For("s", services.clone()), If(not(s.get("healthy")))), s.clone()),
				]), 0)),
				If(status.get("latestRevision").is_set()) => obj! {
					"revision" => status.get("latestRevision").get("name"),
				},
				If(status.get("workflow").is_set()) => obj! {
					"workflow" => obj! {
						"mode" => one_of!("").default(status.get("workflow").get("mode")),
						"phase" => one_of!("unknown").default(status.get("workflow").get("status")),
						"suspend" => one_of!(false).default(status.get("workflow").get("suspend")),
						"terminated" => one_of!(false).default(status.get("workflow").get("terminated")),
						"finished" => one_of!(false).default(status.get("workflow").get("finished")),
						"message" => one_of!("").default(status.get("workflow").get("message")),
					},
				},
				"components" => names.clone(),
				"clusters" => clusters.clone(),
				"services" => obj! {
					For("n", names.clone()) => obj! {
						key(fmt!("{}", n.clone())) => obj! {
							"healthy" => eq(len(arr![
								each(clauses!(For("p", placed.clone()), If(eq(p_.get("name"), n.clone())), If(not(p_.get("healthy")))), p_.clone()),
							]), 0),
							"clusters" => obj! {
								clauses!(For("p", placed.clone()), If(eq(p_.get("name"), n.clone()))) => obj! {
									key(fmt!("{}", p_.get("cluster"))) => obj! {
										"healthy" => p_.get("healthy"),
										"message" => p_.get("message"),
										"namespace" => p_.get("namespace"),
									},
								},
							},
						},
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
