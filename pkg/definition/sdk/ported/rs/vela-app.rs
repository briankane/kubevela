// vela-app, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::source::*;

/// vela_app publishes vela-app.
pub fn vela_app() -> String {
	Def {
		kind: "source",
		name: "vela-app",
		imports: vec!["vela/kube"],
		helpers: Some(obj! {
			"#ApplicationKind" => obj! {
				"apiVersion" => "core.oam.dev/v1beta1",
				"kind" => "Application",
			},
			// An Application by name and namespace, as kube.#Get takes it.
			"#Application" => cue(r#"{
	#ApplicationKind
	#name:      string
	#namespace: string
	metadata: {
		name:      #name
		namespace: #namespace
	}
}"#),
			// The cluster an Application's service entry is placed in, the hub reporting none.
			"#ClusterOf" => obj! {
				"#service" => cue("_"),
				"out" => cue("[if (*#service.cluster | \"\") != \"\" {*#service.cluster | \"\"}, \"local\"][0]"),
			},
			// A source reporting live status: kept for a minute, and never served stale.
			Let("LiveStatus") => all!(cue("definition.#Source"), obj! {
				"storage" => obj! {
					"storageTTL" => "1m",
					"onStaleFailure" => "fail",
				},
			}),
		}),
		spec: all!(cue("LiveStatus"), obj! {
			"description" => "The status of another KubeVela Application - phase, overall health, workflow state, and per-component status broken down by the cluster each is placed in. Status only; never its spec.",
			"schema" => obj! {
				"name" => cue("string"),
				"namespace" => cue("string"),
				"phase" => cue("string"),
				"healthy" => cue("bool"),
				"revision?" => cue("string"),
				"workflow?" => obj! {
					"mode" => cue("string"),
					"phase" => cue("string"),
					"suspend" => cue("bool"),
					"terminated" => cue("bool"),
					"finished" => cue("bool"),
					"message" => cue("string"),
				},
				"components" => cue("[...string]"),
				"clusters" => cue("[...string]"),
				"services" => cue(r#"{
	[string]: {
		healthy: bool
		clusters: [string]: {
			healthy:   bool
			message:   string
			namespace: string
		}
	}
}"#),
			},
			"params" => decl(obj! {
				"name" => t::string().describe("Name of the Application to read"),
				"namespace" => t::string().describe("Namespace it lives in. Defaults to the consuming Application's own.").optional(),
			}),
			"run" => obj! {
				"_ns" => cue("*params.namespace.value | context.namespace"),
				"_app" => call(KUBE_GET, KubeGetParams {
					resource: as_val(all!(cue("#Application"), obj! {
						"#name" => p("name"),
						"#namespace" => cue("_ns"),
					})),
					..Default::default()
				}),
				"_status" => cue("*_app.$returns.status | {}"),
				"_services" => cue("*_status.services | []"),
				"_placed" => arr![
					each(For("s", cue("_services")), obj! {
						"name" => cue("s.name"),
						"cluster" => cue("(#ClusterOf & {#service: s}).out"),
						"healthy" => cue("s.healthy"),
						"message" => cue("*s.message | \"\""),
						"namespace" => cue("*s.namespace | \"\""),
					}),
				],
				"_names" => cue("[for n in {for p in _placed {\"\\(p.name)\": p.name}} {n}]"),
				"_clusters" => cue("[for c in {for p in _placed {\"\\(p.cluster)\": p.cluster}} {c}]"),
				"output" => obj! {
					"name" => p("name"),
					"namespace" => cue("_ns"),
					"phase" => cue("*_status.status | \"unknown\""),
					"healthy" => and(cue("(len(_services) > 0)"), eq(cue("len([for s in _services if !s.healthy {s}])"), 0)),
					If(cue("_status.latestRevision").is_set()) => obj! {
						"revision" => cue("_status.latestRevision.name"),
					},
					If(cue("_status.workflow").is_set()) => obj! {
						"workflow" => obj! {
							"mode" => cue("*_status.workflow.mode | \"\""),
							"phase" => cue("*_status.workflow.status | \"unknown\""),
							"suspend" => cue("*_status.workflow.suspend | false"),
							"terminated" => cue("*_status.workflow.terminated | false"),
							"finished" => cue("*_status.workflow.finished | false"),
							"message" => cue("*_status.workflow.message | \"\""),
						},
					},
					"components" => cue("_names"),
					"clusters" => cue("_clusters"),
					"services" => cue(r#"{
	for n in _names {
		"\(n)": {
			healthy: len([for p in _placed if p.name == n if !p.healthy {p}]) == 0
			clusters: {
				for p in _placed if p.name == n {
					"\(p.cluster)": {
						healthy:   p.healthy
						message:   p.message
						namespace: p.namespace
					}
				}
			}
		}
	}
}"#),
				},
			},
		}),
		..Default::default()
	}
	.publish()
}
