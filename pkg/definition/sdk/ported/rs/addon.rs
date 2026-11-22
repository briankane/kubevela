// addon, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::workload::*;

/// addon publishes addon.
pub fn addon() -> String {
	let ownedAppStatus = def("OwnedAppStatus");
	let placement = def("Placement");
	let registry = local("Registry");
	let render = hidden("render");
	let first = local("first");
	let phase = local("phase");
	let reason = local("reason");
	let s = local("s");
	let services = local("services");
	let st = local("st");
	let unhealthy = local("unhealthy");
	ComponentDefinition {
		name: "addon",
		imports: vec!["vela/addon"],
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
			render => all!(ADDON_RENDER, obj! {
				"$params" => obj! {
					"addon" => p("addon"),
					"version" => p("version"),
					"registry" => p("registry"),
					"properties" => p("properties"),
					"skipVersionValidate" => p("skipVersionValidation"),
					// The owned Application lives in vela-system, so this is the only
					// record of where its modules install their definitions.
					"namespace" => ctx().get("namespace"),
					If(p("placement").is_set()) => obj! {
						"placement" => p("placement"),
					},
				},
			}),
		},
		description: "Install an addon as a component; the addon's Application is tracked by this Application.".into(),
		params: decl(obj! {
			"addon" => t::string().describe("Addon name; defaults to the component name.").default_from(ctx().get("name")),
			"version" => t::string().describe("Exact version; empty means latest stable version.").default(""),
			"registry" => t::string().describe("Registry name; empty means the configured default.").default(""),
			"properties" => param_of(object_type()).describe("The addon's own parameters, passed through to its templates.\nAn open struct (defaults to empty) so any addon-specific parameters\nare accepted; kept as a plain struct (not a \"*{} | {...}\" union) so\nthe SDK generator produces valid code."),
			"skipVersionValidation" => t::bool().describe("Skip the addon's vela/kubernetes SystemRequirements check (mirrors the\nimperative skipVersionValidate escape hatch). Defaults to enforcing it.").default(false),
			"placement" => param_of(placement.clone()).describe("Where the addon installs, in the same form as a type: module\ncomponent's placement. Its imported modules follow it, keeping their\nhub objects on the hub. Set clusters or clusterLabelSelector. Refused\nfor an addon that defines its own topology policy or workflow.").optional(),
		}).into(),
		workload: obj! {
			"resource" => render.get("$returns").get("application"),
		}.into(),
		..Default::default()
	}
	.publish()
}
