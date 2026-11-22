// module, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::workload::*;

/// module publishes module.
pub fn module() -> String {
	let ownedAppStatus = def("OwnedAppStatus");
	let placement = def("Placement");
	let registry = local("Registry");
	let namespace = hidden("namespace");
	let render = hidden("render");
	let first = local("first");
	let fromAddon = local("fromAddon");
	let phase = local("phase");
	let reason = local("reason");
	let s = local("s");
	let services = local("services");
	let st = local("st");
	let unhealthy = local("unhealthy");
	ComponentDefinition {
		name: "module",
		imports: vec!["vela/module"],
		helpers: Some(obj! {
			// #OwnedAppStatus reports the owned Application's health: Ready:<healthy>/<total>
			// of its components, the shape webservice reports, naming the first failing one.
			ownedAppStatus => all!(status_schema(), obj! {
				Let("st") => ctx().get("output").get("status"),
				Let("phase") => or_else(st.get("status"), ""),
				Let("services") => or_else(st.get("services"), arr![]),
				Let("unhealthy") => arr![
					each(clauses!(For("s", services.clone()), If(not(s.get("healthy")))), s.clone()),
				],
				Let("first") => first_of!(each(clauses!(If(gt(len(unhealthy.clone()), 0)), If(field!(at(unhealthy.clone(), 0), "name").is_set())), field!(at(unhealthy.clone(), 0), "name")), ""),
				Let("reason") => first_of!(each(If(gt(len(unhealthy.clone()), 0)), fmt!(" {} unhealthy", first.clone())), each(If(and(ne(phase.clone(), "running"), ne(phase.clone(), ""))), fmt!(" {}", phase.clone())), ""),
				"healthy" => and(eq(phase.clone(), "running"), eq(len(unhealthy.clone()), 0)),
				// With nothing to count yet, the phase is all there is to report.
				"message" => first_of!(each(If(gt(len(services.clone()), 0)), fmt!("Ready:{}/{}{}", sub(len(services.clone()), len(unhealthy.clone())), len(services.clone()), reason.clone())), each(If(eq(phase.clone(), "")), "pending"), phase.clone()),
			}),
			placement => obj! {
				optional("clusters") => list_type(string_type()),
				optional("clusterLabelSelector") => map_type(string_type()),
				optional("allowEmpty") => bool_type(),
			},
			// Registry is a component rendering an owned Application. What it renders can
			// change while the properties stay the same (a new tag, or a tag re-pushed), so
			// every workflow run applies it again.
			Let("Registry") => all!(component_schema(), obj! {
				"annotations" => obj! {
					"definition.oam.dev/redispatch-on-workflow-run" => "true",
				},
				"workload" => obj! {
					"type" => "autodetects.core.oam.dev",
				},
				"status" => ownedAppStatus.clone(),
			}),
		}.into_value()),
		with: vec![registry.clone().into_value()],
		more: obj! {
			// The definitions install into the namespace of the Application installing
			// the module. An owned addon Application lives in vela-system, so it carries
			// the installing namespace in an annotation, honoured only there.
			Let("fromAddon") => and(at(ctx().get("appLabels"), "addons.oam.dev/name").is_set(), at(ctx().get("appAnnotations"), "modules.oam.dev/install-namespace").is_set()),
			namespace => first_of!(each(If(fromAddon.clone()), at(ctx().get("appAnnotations"), "modules.oam.dev/install-namespace")), ctx().get("namespace")),
			// The provider checks placement, during admission too.
			render => all!(MODULE_RENDER, obj! {
				"$params" => obj! {
					"module" => p("module"),
					"registry" => p("registry"),
					"namespace" => namespace.clone(),
					"version" => p("version"),
					If(p("placement").is_set()) => obj! {
						"placement" => p("placement"),
					},
				},
			}),
		},
		description: "Install a module: fetch it and render its owned Application".into(),
		params: decl(obj! {
			"module" => t::string().describe("Module name; defaults to the component name.").default_from(ctx().get("name")),
			"registry" => t::string().describe("Registry name; empty means the configured default.").default(""),
			"version" => t::string().describe("Module package version (the OCI/ECR tag vela module publish writes from\n_module.cue's version field). Empty means the latest published version.\nThis is not the API line (apiVersion v1/v2), which is unaffected.").default(""),
			"placement" => param_of(placement.clone()).describe("Where objects marked runtime are installed. Unmarked objects and\ndefinitions stay on the hub. Set clusters or clusterLabelSelector.").optional(),
			"namespace" => param_of(any_type()).optional().removed("namespace is no longer accepted: a module's definitions install into the namespace of the Application that installs it"),
		}).into(),
		workload: obj! {
			"resource" => render.get("$returns").get("application"),
		}.into(),
		..Default::default()
	}
	.publish()
}
