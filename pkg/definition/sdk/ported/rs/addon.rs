// addon, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::workload::*;

/// addon publishes addon.
pub fn addon() -> String {
	let addonPlacement = def("AddonPlacement");
	let ownedAppStatus = def("OwnedAppStatus");
	let registry = local("Registry");
	let render = ADDON_RENDER.hidden("render");
	let first = local("first");
	let phase = local("phase");
	let reason = local("reason");
	let services = local("services");
	let st = local("st");
	let unhealthy = local("unhealthy");
	ComponentDefinition {
		name: "addon",
		imports: vec!["vela/addon"],
		helpers: Some(obj! {
			// #OwnedAppStatus reports the owned Application's health: Ready:<healthy>/<total>
			// of its components, the shape webservice reports, naming the first failing one.
			ownedAppStatus => status_schema().with(obj! {
				Let("st") => ctx().get(["output", "status"]),
				Let("phase") => or_else(st.get("status"), ""),
				Let("services") => or_else(st.get("services"), arr![]),
				Let("unhealthy") => list_for(services.clone(), |service| only_if(not(service.get("healthy")), service.clone())),
				Let("first") => first_of!(only_if(gt(len(unhealthy.clone()), 0), only_if(field!(at(unhealthy.clone(), 0), "name").is_set(), field!(at(unhealthy.clone(), 0), "name"))), ""),
				Let("reason") => first_of!(only_if(gt(len(unhealthy.clone()), 0), fmt!(" {} unhealthy", first.clone())), only_if(and(ne(phase.clone(), "running"), ne(phase.clone(), "")), fmt!(" {}", phase.clone())), ""),
				"healthy" => and(eq(phase.clone(), "running"), eq(len(unhealthy.clone()), 0)),
				// With nothing to count yet, the phase is all there is to report.
				"message" => first_of!(only_if(gt(len(services.clone()), 0), fmt!("Ready:{}/{}{}", sub(len(services.clone()), len(unhealthy.clone())), len(services.clone()), reason.clone())), only_if(eq(phase.clone(), ""), "pending"), phase.clone()),
			}),
			addonPlacement => obj! {
				optional("clusters") => marked(list_type(string_type())).usage("Names of the clusters, as `vela cluster list` shows them. `local` is the hub. Do not set it together with `clusterLabelSelector`."),
				optional("clusterLabelSelector") => marked(map_type(string_type())).usage("Cluster labels to match. All labels must match. Do not set it together with `clusters`."),
				optional("allowEmpty") => marked(bool_type()).usage("If true, the install succeeds when `clusterLabelSelector` matches no cluster."),
			},
			// Registry is a component rendering an owned Application. What it renders can
			// change while the properties stay the same (a new tag, or a tag re-pushed), so
			// every workflow run applies it again.
			Let("Registry") => component_schema().with(obj! {
				"annotations" => obj! {
					"definition.oam.dev/redispatch-on-workflow-run" => "true",
					// The owned Application always lives in vela-system, whichever namespace
					// installs it; this lets Applications outside it do so.
					"definition.oam.dev/allowed-system-namespace-types" => "Application.v1beta1.core.oam.dev",
				},
				"workload" => obj! {
					"type" => "autodetects.core.oam.dev",
				},
				"status" => ownedAppStatus.clone(),
			}),
		}.into_value()),
		with: vec![registry.clone().into_value()],
		more: obj! {
			render => ADDON_RENDER.call_with(obj! {
				"addon" => p("addon"),
				"version" => p("version"),
				"registry" => p("registry"),
				"properties" => p("properties"),
				"skipVersionValidate" => p("skipVersionValidation"),
				// The owned Application lives in vela-system, so this is the only
				// record of where its crates install their definitions.
				"namespace" => ctx().get("namespace"),
				If(p("placement").is_set()) => obj! {
					"placement" => p("placement"),
				},
				If(p("acknowledge").is_set()) => obj! {
					"acknowledge" => p("acknowledge"),
				},
			}),
		},
		description: "Install an addon as a component; the addon's Application is tracked by this Application.".into(),
		params: decl(obj! {
			"addon" => t::string().describe("Addon name. Defaults to the component name.").default_from(ctx().get("name")),
			"version" => t::string().describe("Exact addon version. Empty selects the latest stable version.").default(""),
			"registry" => t::string().describe("Name of an addon registry added with `vela addon registry add`. Empty searches the configured registries.").default(""),
			"properties" => param_of(object_type()).describe("The parameters of the addon itself, passed to its templates.\nAn open struct (defaults to empty) so any addon-specific parameters\nare accepted; kept as a plain struct (not a \"*{} | {...}\" union) so\nthe SDK generator produces valid code."),
			"skipVersionValidation" => t::bool().describe("If true, skip the check of the KubeVela and Kubernetes versions that the addon requires.").default(false).ui(&["advanced"]),
			"placement" => param_of(addonPlacement.clone()).describe("Clusters that the addon installs on. Its inline crates, and its imported crates that set no placement of their own, follow it and keep their hub objects on the hub. Refused for an addon that defines its own topology policy or workflow.").optional(),
			"acknowledge" => t::list(t::string()).describe("Breaking upgrade boundaries, named in the addon's upgrade rules, that this upgrade may cross.").optional().ui(&["advanced"]),
		}).into(),
		workload: obj! {
			"resource" => render.returns().application(),
		}.into(),
		..Default::default()
	}
	.publish()
}
