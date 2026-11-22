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
	let matches = hidden("matches");
	let named = hidden("named");
	let ns = hidden("ns");
	let services = hidden("services");
	let svc = hidden("svc");
	let traits = hidden("traits");
	let s = local("s");
	SourceDefinition {
		name: "vela-component",
		imports: vec!["strings", "vela/kube"],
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
		description: "The status of one placement of one component of a KubeVela Application - health, message, details and traits keyed by type, the first of each type where a component carries more than one. Status only; never its spec.".into(),
		schema: obj! {
			"name" => string_type(),
			"healthy" => bool_type(),
			"workloadHealthy" => bool_type(),
			"message" => string_type(),
			"details" => cue(r#"{
	[string]: string
}"#),
			"cluster" => string_type(),
			"namespace" => string_type(),
			"traits" => cue(r#"{
	[string]: {
		healthy: bool
		pending: bool
		message: string
		details: [string]: string
	}
}"#),
		}.into(),
		params: decl(obj! {
			"app" => t::string().describe("Name of the Application"),
			"component" => t::string().describe("Name of the component within it"),
			"namespace" => t::string().describe("Namespace the Application lives in. Defaults to the consumer's own.").optional(),
			"cluster" => t::string().describe("Which placement of the component to read. Defaults to local, the hub.").optional(),
		}).into(),
		run: obj! {
			ns => cue("*params.namespace.value | context.namespace"),
			app => call(KUBE_GET, KubeGetParams {
				resource: as_val(all!(application_.clone(), obj! {
					name => p("app"),
					namespace => ns.clone(),
				})),
				..Default::default()
			}),
			cluster => cue("*params.cluster.value | \"local\""),
			services => cue("*_app.$returns.status.services | []"),
			named => arr![
				each(Clause("for s in _services if s.name == params.component.value"), obj! {
					"cluster" => cue("(#ClusterOf & {#service: s}).out"),
					"svc" => s.clone(),
				}),
			],
			matches => cue("[for p in _named if p.cluster == _cluster {p}]"),
			"errs" => cue(r#"[
	if len(_named) == 0 {
		"application \(_ns)/\(params.app.value) reports no component \(params.component.value)"
	},
	if len(_named) > 0 && len(_matches) == 0 {
		"component \(params.component.value) of application \(_ns)/\(params.app.value) is not placed in cluster \(_cluster); it is in: " +
		strings.Join([for p in _named {p.cluster}], ", ")
	},
]"#),
			svc => cue("[if len(_matches) > 0 {_matches[0].svc}, {}][0]"),
			traits => cue("*_svc.traits | []"),
			"output" => obj! {
				"name" => p("component"),
				"healthy" => cue("*_svc.healthy | false"),
				"workloadHealthy" => cue("*_svc.workloadHealthy | false"),
				"message" => cue("*_svc.message | \"\""),
				"details" => cue("*_svc.details | {}"),
				"cluster" => cluster.clone(),
				"namespace" => cue("*_svc.namespace | _ns"),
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
