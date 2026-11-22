// vela-addon, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::source::*;

/// vela_addon publishes vela-addon.
pub fn vela_addon() -> String {
	Def {
		kind: "source",
		name: "vela-addon",
		imports: vec!["vela/kube"],
		helpers: Some(obj! {
			"#ApplicationKind" => obj! {
				"apiVersion" => "core.oam.dev/v1beta1",
				"kind" => "Application",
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
			"description" => "Whether a KubeVela addon is installed and running, and the name and namespace of the Application it built - chain into vela-app for the detail.",
			"schema" => obj! {
				"installed" => cue("bool"),
				"running" => cue("bool"),
				"app" => cue("string"),
				"namespace" => cue("string"),
			},
			"params" => decl(obj! {
				"name" => t::string().describe("Name of the addon, as `vela addon list` reports it"),
				"namespace" => t::string().describe("Namespace addon Applications are installed into. Set it where the chart was installed with a non-default systemDefinitionNamespace.").default("vela-system"),
			}),
			"run" => obj! {
				// interpolated, so the parameter's default is settled before it meets kube.#List's own default for filter.namespace
				"_addonNamespace" => cue("\"\\(params.namespace.value)\""),
				"_apps" => call(KUBE_LIST, KubeListParams {
					resource: cue("#ApplicationKind").into(),
					filter: KubeListParamsFilter {
						namespace: cue("_addonNamespace").into(),
						matching_labels: as_val(obj! {
							"addons.oam.dev/name" => p("name"),
						}),
						..Default::default()
					}.into(),
					..Default::default()
				}),
				"_items" => cue("*_apps.$returns.items | []"),
				"_found" => cue("len(_items) > 0"),
				"output" => obj! {
					"installed" => cue("_found"),
					"running" => cue("[if _found if (*_items[0].status.status | \"\") == \"running\" {true}, false][0]"),
					"app" => cue("[if _found {_items[0].metadata.name}, \"\"][0]"),
					"namespace" => cue("_addonNamespace"),
				},
			},
		}),
		..Default::default()
	}
	.publish()
}
