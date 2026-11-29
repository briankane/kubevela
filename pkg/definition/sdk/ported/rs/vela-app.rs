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
	let app = KUBE_GET.hidden("app");
	let clusters = hidden("clusters");
	let names = hidden("names");
	let ns = hidden("ns");
	let placed = hidden("placed");
	let services = hidden("services");
	let status = hidden("status");
	SourceDefinition {
		name: "vela-app",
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
		description: "The status of another KubeVela Application - phase, overall health, workflow state, and per-component status broken down by the cluster each is placed in. Status only; never its spec.".into(),
		params: decl(obj! {
			"name" => t::string().describe("Name of the Application to read"),
			"namespace" => t::string().describe("Namespace it lives in. Defaults to the consuming Application's own.").optional(),
		}).into(),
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
		run: obj! {
			ns => one_of!(ctx().get("namespace")).default(p("namespace")),
			app => call(KUBE_GET, KubeGetParams {
				resource: as_val(application_.clone().with(obj! {
					name => p("name"),
					namespace => ns.clone(),
				})),
				..Default::default()
			}),
			status => one_of!(obj! {}).default(app.returns().0.get("status")),
			services => one_of!(arr![]).default(status.get("services")),
			placed => list_for(services.clone(), |service2| obj! {
					"name" => service2.get("name"),
					"cluster" => field!(clusterOf.clone().with(obj! {
						service => service2.clone(),
					}), "out"),
					"healthy" => service2.get("healthy"),
					"message" => one_of!("").default(service2.get("message")),
					"namespace" => one_of!("").default(service2.get("namespace")),
				}),
			names => list_for(obj! {
				..obj_for(placed.clone(), |placed2| obj! {
						key(fmt!("{}", placed2.get("name"))) => placed2.get("name"),
					}),
			}, |item| item.clone()),
			clusters => list_for(obj! {
				..obj_for(placed.clone(), |placed2| obj! {
						key(fmt!("{}", placed2.get("cluster"))) => placed2.get("cluster"),
					}),
			}, |item| item.clone()),
			"output" => obj! {
				"name" => p("name"),
				"namespace" => ns.clone(),
				"phase" => one_of!("unknown").default(status.get("status")),
				"healthy" => and(gt(len(services.clone()), 0), eq(len(list_for(services.clone(), |service2| only_if(not(service2.get("healthy")), service2.clone()))), 0)),
				If(status.get("latestRevision").is_set()) => obj! {
					"revision" => status.get(["latestRevision", "name"]),
				},
				If(status.get("workflow").is_set()) => obj! {
					"workflow" => obj! {
						"mode" => one_of!("").default(status.get(["workflow", "mode"])),
						"phase" => one_of!("unknown").default(status.get(["workflow", "status"])),
						"suspend" => one_of!(false).default(status.get(["workflow", "suspend"])),
						"terminated" => one_of!(false).default(status.get(["workflow", "terminated"])),
						"finished" => one_of!(false).default(status.get(["workflow", "finished"])),
						"message" => one_of!("").default(status.get(["workflow", "message"])),
					},
				},
				"components" => names.clone(),
				"clusters" => clusters.clone(),
				"services" => obj! {
					..obj_for(names.clone(), |name2| obj! {
							key(fmt!("{}", name2.clone())) => obj! {
								"healthy" => eq(len(list_for(placed.clone(), |placed2| only_if(eq(placed2.get("name"), name2.clone()), only_if(not(placed2.get("healthy")), placed2.clone())))), 0),
								"clusters" => obj! {
									..obj_for(placed.clone(), |placed2| only_if(eq(placed2.get("name"), name2.clone()), obj! {
											key(fmt!("{}", placed2.get("cluster"))) => obj! {
												"healthy" => placed2.get("healthy"),
												"message" => placed2.get("message"),
												"namespace" => placed2.get("namespace"),
											},
										})),
								},
							},
						}),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
