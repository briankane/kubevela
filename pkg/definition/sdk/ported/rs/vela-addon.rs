// vela-addon, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::source::*;

/// vela_addon publishes vela-addon.
pub fn vela_addon() -> String {
	let applicationKind = def("ApplicationKind");
	let liveStatus = local("LiveStatus");
	let addonNamespace = hidden("addonNamespace");
	let apps = hidden("apps");
	let found = hidden("found");
	let items = hidden("items");
	SourceDefinition {
		name: "vela-addon",
		imports: vec!["vela/kube"],
		helpers: Some(obj! {
			applicationKind => application(obj! {}),
			// A source reporting live status: kept for a minute, and never served stale.
			Let("LiveStatus") => all!(source_schema(), obj! {
				"storage" => obj! {
					"storageTTL" => "1m",
					"onStaleFailure" => "fail",
				},
			}),
		}.into_value()),
		with: vec![liveStatus.clone().into_value()],
		description: "Whether a KubeVela addon is installed and running, and the name and namespace of the Application it built - chain into vela-app for the detail.".into(),
		schema: obj! {
			"installed" => bool_type(),
			"running" => bool_type(),
			"app" => string_type(),
			"namespace" => string_type(),
		}.into(),
		params: decl(obj! {
			"name" => t::string().describe("Name of the addon, as `vela addon list` reports it"),
			"namespace" => t::string().describe("Namespace addon Applications are installed into. Set it where the chart was installed with a non-default systemDefinitionNamespace.").default("vela-system"),
		}).into(),
		run: obj! {
			// interpolated, so the parameter's default is settled before it meets kube.#List's own default for filter.namespace
			addonNamespace => fmt!("{}", p("namespace")),
			apps => call(KUBE_LIST, KubeListParams {
				resource: applicationKind.clone().into(),
				filter: KubeListParamsFilter {
					namespace: addonNamespace.clone().into(),
					matching_labels: as_val(obj! {
						"addons.oam.dev/name" => p("name"),
					}),
					..Default::default()
				}.into(),
				..Default::default()
			}),
			items => one_of!(arr![]).default(apps.get("$returns").get("items")),
			found => gt(len(items.clone()), 0),
			"output" => obj! {
				"installed" => found.clone(),
				"running" => first_of!(each(clauses!(If(found.clone()), If(eq(one_of!("").default(field!(at(items.clone(), 0), "status", "status")), "running"))), true), false),
				"app" => first_of!(each(If(found.clone()), field!(at(items.clone(), 0), "metadata", "name")), ""),
				"namespace" => addonNamespace.clone(),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
