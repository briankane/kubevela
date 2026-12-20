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
	let annos = hidden("annos");
	let app = KUBE_GET.hidden("app");
	let clusters = hidden("clusters");
	let labels = hidden("labels");
	let names = hidden("names");
	let ns = hidden("ns");
	let placed = hidden("placed");
	let placedByName = hidden("placedByName");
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
		description: "The status of another KubeVela Application - phase, overall health, workflow state, and per-component status broken down by the cluster each is placed in; for a crate's Application, the crate version, the registry, range and revision it was read at, which of its lines installed and the definition module each line was read from. It reads the Application's status, and a crate Application's labels and annotations; never its spec.".into(),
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
			optional("crate") => obj! {
				"name" => string_type(),
				"version" => string_type(),
				"lines" => map_type(bool_type()),
				"lineSources" => map_type(obj! {
					"name" => string_type(),
					"version" => string_type(),
					optional("registry") => string_type(),
					optional("range") => string_type(),
					optional("revision") => string_type(),
				}),
				optional("origin") => obj! {
					"name" => string_type(),
					"version" => string_type(),
					optional("registry") => string_type(),
					optional("range") => string_type(),
					optional("revision") => string_type(),
				},
			},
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
			// The consuming Application's namespace, not the one its component is placed in.
			ns => one_of!(ctx().get("appNamespace")).default(p("namespace")),
			app => call(KUBE_GET, KubeGetParams {
				resource: as_val(application_.clone().with(obj! {
					name => p("name"),
					namespace => ns.clone(),
				})),
				..Default::default()
			}),
			status => one_of!(obj! {}).default(app.returns().0.get("status")),
			labels => one_of!(obj! {}).default(app.returns().0.get(["metadata", "labels"])),
			annos => one_of!(obj! {}).default(app.returns().0.get(["metadata", "annotations"])),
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
			// Each component's placements in order, keyed by name and then position, so a
			// component's are found without scanning every placement.
			placedByName => obj! {
				..obj_for_kv(placed.clone(), |key_, placed2| obj! {
						key(fmt!("{}", placed2.get("name"))) => obj! {
							key(fmt!("{}", key_.clone())) => placed2.clone(),
						},
					}),
			},
			names => list_for_kv(placedByName.clone(), |key_, placedByName2| key_.clone()),
			// Keyed to true, not to p.cluster: a key every placement in a cluster sets to a
			// computed value costs the evaluator quadratic time in their number.
			clusters => list_for_kv(obj! {
				..obj_for(placed.clone(), |placed2| obj! {
						key(fmt!("{}", placed2.get("cluster"))) => true,
					}),
			}, |key_, item| key_.clone()),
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
				If(at(labels.clone(), "definition.oam.dev/crate").is_set()) => obj! {
					"crate" => obj! {
						"name" => at(labels.clone(), "definition.oam.dev/crate"),
						// definition.oam.dev/crate-version is 1.12.0-alpha.3's spelling of
						// crates.oam.dev/version, read until v1.13.
						"version" => first_of!(only_if(at(annos.clone(), "crates.oam.dev/version").is_set(), at(annos.clone(), "crates.oam.dev/version")), only_if(at(annos.clone(), "definition.oam.dev/crate-version").is_set(), at(annos.clone(), "definition.oam.dev/crate-version")), ""),
						"lines" => first_of!(only_if(at(annos.clone(), "crates.oam.dev/lines").is_set(), json::unmarshal(at(annos.clone(), "crates.oam.dev/lines"))), obj! {}),
						"lineSources" => first_of!(only_if(at(annos.clone(), "crates.oam.dev/line-sources").is_set(), json::unmarshal(at(annos.clone(), "crates.oam.dev/line-sources"))), obj! {}),
						If(at(annos.clone(), "crates.oam.dev/origin").is_set()) => obj! {
							"origin" => json::unmarshal(at(annos.clone(), "crates.oam.dev/origin")),
						},
					},
				},
				"components" => names.clone(),
				"clusters" => clusters.clone(),
				"services" => obj! {
					..obj_for_kv(placedByName.clone(), |key_, placedByName2| obj! {
							key(fmt!("{}", key_.clone())) => obj! {
								"healthy" => eq(len(list_for_kv(placedByName2.clone(), |key2, placedByName22| only_if(not(placedByName22.get("healthy")), placedByName22.clone()))), 0),
								"clusters" => obj! {
									..obj_for_kv(placedByName2.clone(), |key2, placedByName22| obj! {
											key(fmt!("{}", placedByName22.get("cluster"))) => obj! {
												"healthy" => placedByName22.get("healthy"),
												"message" => placedByName22.get("message"),
												"namespace" => placedByName22.get("namespace"),
											},
										}),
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
