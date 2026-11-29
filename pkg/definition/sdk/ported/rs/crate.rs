// crate, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::workload::*;

/// crate_ publishes crate.
pub fn crate_() -> String {
	let cratePlacement = def("CratePlacement");
	let ownedAppStatus = def("OwnedAppStatus");
	let registry = local("Registry");
	let namespace = hidden("namespace");
	let render = CRATE_RENDER.hidden("render");
	let first = local("first");
	let fromAddon = local("fromAddon");
	let phase = local("phase");
	let reason = local("reason");
	let services = local("services");
	let st = local("st");
	let unhealthy = local("unhealthy");
	ComponentDefinition {
		name: "crate",
		imports: vec!["vela/crate"],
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
			cratePlacement => obj! {
				optional("clusters") => marked(list_type(string_type())).usage("Names of the clusters, as `vela cluster list` shows them. `local` is the hub. Do not set it together with `clusterLabelSelector`."),
				optional("clusterLabelSelector") => marked(map_type(string_type())).usage("Cluster labels to match. All labels must match. Do not set it together with `clusters`."),
				optional("allowEmpty") => marked(bool_type()).usage("If true, the install succeeds when `clusterLabelSelector` matches no cluster. A name in `clusters` that is not a cluster always fails."),
			},
			// Registry is a component rendering an owned Application. What it renders can
			// change while the properties stay the same (a new tag, or a tag re-pushed), so
			// every workflow run applies it again.
			Let("Registry") => component_schema().with(obj! {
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
			// the crate. An owned addon Application lives in vela-system, so it carries
			// the installing namespace in an annotation, honoured only there.
			Let("fromAddon") => and(at(ctx().get("appLabels"), "addons.oam.dev/name").is_set(), at(ctx().get("appAnnotations"), "crates.oam.dev/install-namespace").is_set()),
			namespace => first_of!(only_if(fromAddon.clone(), at(ctx().get("appAnnotations"), "crates.oam.dev/install-namespace")), ctx().get("namespace")),
			// The provider checks placement, during admission too.
			render => CRATE_RENDER.call_with(obj! {
				"crate" => p("crate"),
				"registry" => p("registry"),
				"namespace" => namespace.clone(),
				"version" => p("version"),
				If(p("placement").is_set()) => obj! {
					"placement" => p("placement"),
				},
				If(p("install").is_set()) => obj! {
					"install" => p("install"),
				},
			}),
		},
		description: "Install a crate: fetch it and render its owned Application".into(),
		params: decl(obj! {
			"crate" => t::string().describe("Crate name. It must match `crate` in the `_crate.cue` of the package. Defaults to the component name.").default_from(ctx().get("name")),
			"registry" => t::string().describe("Name of a crate registry added with `vela crate registry add`. Empty selects the only configured registry, or the one named `catalog` when several exist.").default(""),
			"version" => t::string().describe("Package version, which is the OCI tag that `vela crate publish` writes from the `version` field of `_crate.cue`. Empty selects the highest published semver tag when the workflow of the Application runs. This is not the API line (`v1`, `v2`).").default(""),
			"placement" => param_of(cratePlacement.clone()).describe("Clusters that receive the objects that the crate marks `runtime`. Objects with no mark and definitions stay on the hub. Without `placement`, all objects install on the hub.").optional(),
			"install" => param_of(object_type()).describe("Values of the crate's install parameters").optional(),
			"namespace" => param_of(any_type()).optional().removed("namespace is no longer accepted: a crate's definitions install into the namespace of the Application that installs it"),
		}).into(),
		// The members the crate's Application renders with install beside it.
		outputs: obj! {
			..obj_for_kv(render.returns().bootstrap(), |key_, bootstrap2| obj! {
					key(fmt!("bootstrap-{}", key_.clone())) => obj! {
						"resource" => bootstrap2.clone(),
					},
				}),
		}.into(),
		workload: obj! {
			"resource" => render.returns().application(),
		}.into(),
		..Default::default()
	}
	.publish()
}
