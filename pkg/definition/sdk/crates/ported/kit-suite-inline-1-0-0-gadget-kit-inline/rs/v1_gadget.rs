// gadget, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_gadget publishes gadget.
pub fn v1_gadget() -> String {
	ComponentDefinition {
		name: "gadget",
		description: "gadget-kit-inline v1 Gadget custom resource.".into(),
		params: decl(obj! {
			"mode" => t::one_of(&["eco", "turbo"]).describe("Gadget mode").default("eco"),
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => obj! {
				"apiVersion" => "kitinline.example.com/v1alpha1",
				"kind" => "Gadget",
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"spec" => obj! {
					"apiLine" => "v1",
					"mode" => p("mode"),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
