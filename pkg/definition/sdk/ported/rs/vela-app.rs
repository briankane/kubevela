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
	let s = local("s");
	SourceDefinition {
		name: "vela-app",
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
				service => cue("_"),
				"out" => cue("[if (*#service.cluster | \"\") != \"\" {*#service.cluster | \"\"}, \"local\"][0]"),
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
		}.into(),
		params: decl(obj! {
			"name" => t::string().describe("Name of the Application to read"),
			"namespace" => t::string().describe("Namespace it lives in. Defaults to the consuming Application's own.").optional(),
		}).into(),
		run: obj! {
			ns => cue("*params.namespace.value | context.namespace"),
			app => call(KUBE_GET, KubeGetParams {
				resource: as_val(all!(application_.clone(), obj! {
					name => p("name"),
					namespace => ns.clone(),
				})),
				..Default::default()
			}),
			status => cue("*_app.$returns.status | {}"),
			services => cue("*_status.services | []"),
			placed => arr![
				each(For("s", services.clone()), obj! {
					"name" => s.get("name"),
					"cluster" => cue("(#ClusterOf & {#service: s}).out"),
					"healthy" => s.get("healthy"),
					"message" => cue("*s.message | \"\""),
					"namespace" => cue("*s.namespace | \"\""),
				}),
			],
			names => cue("[for n in {for p in _placed {\"\\(p.name)\": p.name}} {n}]"),
			clusters => cue("[for c in {for p in _placed {\"\\(p.cluster)\": p.cluster}} {c}]"),
			"output" => obj! {
				"name" => p("name"),
				"namespace" => ns.clone(),
				"phase" => cue("*_status.status | \"unknown\""),
				"healthy" => and(cue("(len(_services) > 0)"), eq(cue("len([for s in _services if !s.healthy {s}])"), 0)),
				If(status.get("latestRevision").is_set()) => obj! {
					"revision" => status.get("latestRevision").get("name"),
				},
				If(status.get("workflow").is_set()) => obj! {
					"workflow" => obj! {
						"mode" => cue("*_status.workflow.mode | \"\""),
						"phase" => cue("*_status.workflow.status | \"unknown\""),
						"suspend" => cue("*_status.workflow.suspend | false"),
						"terminated" => cue("*_status.workflow.terminated | false"),
						"finished" => cue("*_status.workflow.finished | false"),
						"message" => cue("*_status.workflow.message | \"\""),
					},
				},
				"components" => names.clone(),
				"clusters" => clusters.clone(),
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
		}.into(),
		..Default::default()
	}
	.publish()
}
