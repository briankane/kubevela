//! The acme-web crate written with the Rust SDK. It prints the crate
//! document, or with --addon the addon that installs it. It reads the
//! crate's package from naming.cue in the working directory.
mod naming;

use naming::*;
use vela_definitions::source::*;
use vela_definitions::*;

/// install is what an install of acme-web sets: the settings its workloads read.
fn install() -> String {
	ComponentDefinition {
		name: "install",
		description: "The settings every acme-web workload reads.".into(),
		params: decl(obj! {
			"team" => t::string().describe("The team that owns the platform").default("platform"),
			"tier" => t::string().describe("The service tier").default("standard"),
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {"name" => "acme-web-settings"},
				"data" => obj! {"team" => p("team"), "tier" => p("tier")},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}

/// push adds a field to an object.
fn push(o: &mut Value, k: &str, v: impl IntoValue) {
	if let Value::Obj(fields) = o {
		fields.push((k.to_string(), v.into_value()));
	}
}

/// web_service is a Deployment labelled with its owner's name, from the crate's own naming package.
fn web_service(line: &str) -> String {
	let owner = NAMING_NAME.hidden("owner");
	let labels = obj! {"app.oam.dev/component" => ctx().get("name")};
	let mut params = obj! {
		"image" => t::string().describe("Image to run"),
		"team" => t::string().describe("The team that owns it").default("platform"),
	};
	let mut spec = obj! {
		"selector" => obj! {"matchLabels" => labels.clone()},
		"template" => obj! {
			"metadata" => obj! {"labels" => labels},
			"spec" => obj! {"containers" => arr![obj! {"name" => ctx().get("name"), "image" => p("image")}]},
		},
	};
	if line == "v2" {
		push(&mut params, "replicas", t::int().describe("How many to run").default(1));
		push(&mut spec, "replicas", p("replicas"));
	}
	ComponentDefinition {
		name: "web-service",
		imports: vec!["acme-web/v1/naming"],
		more: obj! {
			owner.clone() => call(NAMING_NAME, NamingNameParams { team: p("team").into(), app: ctx().get("name").into() }),
		},
		description: "A web service, named for the team that owns it.".into(),
		params: decl(params).into(),
		workload: obj! {
			"type" => "deployments.apps",
			"resource" => obj! {
				"apiVersion" => "apps/v1",
				"kind" => "Deployment",
				"metadata" => obj! {"labels" => obj! {"acme.com/owner" => owner.returns().name(), "acme.com/line" => line}},
				"spec" => spec,
			},
		}.into(),
		..Default::default()
	}
	.publish()
}

/// scaler sets how many a workload runs.
fn scaler() -> String {
	TraitDefinition {
		name: "scaler",
		description: "Sets how many replicas a web service runs.".into(),
		applies_to: arr!["deployments.apps"].into(),
		params: decl(obj! {"replicas" => t::int().describe("How many to run").default(1)}).into(),
		patch: obj! {"spec" => obj! {"replicas" => p("replicas")}}.into(),
		..Default::default()
	}
	.publish()
}

/// v2_enabled holds while a ConfigMap in the crate's namespace switches v2 on.
fn v2_enabled() -> String {
	let flags = KUBE_LIST.hidden("flags");
	let items = hidden("items");
	SourceDefinition {
		name: "enabled",
		imports: vec!["vela/kube"],
		description: "Whether acme-web's v2 line is switched on.".into(),
		schema: obj! {"enabled" => bool_type()}.into(),
		storage: obj! {"storageTTL" => "30s", "onStaleFailure" => "use-stale"}.into(),
		run: obj! {
			flags.clone() => call(KUBE_LIST, KubeListParams {
				resource: as_val(obj! {"apiVersion" => "v1", "kind" => "ConfigMap"}),
				filter: KubeListParamsFilter {
					namespace: ctx().get("namespace").into(),
					matching_labels: as_val(obj! {"acme.com/flags" => "acme-web", "acme.com/enable-v2" => "true"}),
					..Default::default()
				}.into(),
				..Default::default()
			}),
			// A list matching nothing may hold no items at all.
			items.clone() => one_of!(arr![]).default(flags.returns().0.get("items")),
			"output" => obj! {"enabled" => gt(len(items), 0)},
		}.into(),
		..Default::default()
	}
	.publish()
}

fn main() {
	let naming_cue = std::fs::read_to_string("naming.cue").expect("naming.cue");
	let mut c = Crate::new("acme-web", "0.1.0", "Web services for Acme, named by team.");
	c.install(install());
	c.line("v1")
		.package("naming", &[("naming.cue", naming_cue.as_str())])
		.definition(web_service("v1"))
		.definition(scaler())
		.resource(obj! {
			"apiVersion" => "v1", "kind" => "ConfigMap",
			"metadata" => obj! {"name" => "acme-web-v1-info"},
			"data" => obj! {"line" => "v1"},
		});
	c.line("v2").enabled_when(v2_enabled()).definition(web_service("v2"));
	if std::env::args().any(|a| a == "--addon") {
		println!("{}", Addon { name: "acme-web", version: "0.1.0", description: "Installs the acme-web crate.", crates: vec![&c] }.publish());
	} else {
		println!("{}", c.publish());
	}
}
