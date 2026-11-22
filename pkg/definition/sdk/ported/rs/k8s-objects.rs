// k8s-objects, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// k8s_objects publishes k8s-objects.
pub fn k8s_objects() -> String {
	let objects = local("Objects");
	let i = local("i");
	let v = local("v");
	ComponentDefinition {
		name: "k8s-objects",
		helpers: Some(obj! {
			// Objects is a component whose objects are given as properties: the first is
			// the output and the rest are outputs, numbered from one. Each definition gives
			// the objects param its type.
			Let("Objects") => all!(component_schema(), obj! {
				"params" => obj! {
					"objects" => obj! {},
				},
				"workload" => obj! {
					"type" => "autodetects.core.oam.dev",
					"resource" => open(obj! {
						clauses!(If(p("objects").is_set()), If(gt(len(p("objects")), 0))) => obj! {
							embed() => at(p("objects"), 0),
						},
					}),
				},
				"outputs" => obj! {
					clauses!(If(p("objects").is_set()), For("i, v", p("objects")), If(gt(i.clone(), 0))) => obj! {
						key(fmt!("objects-{}", i.clone())) => obj! {
							"resource" => v.clone(),
						},
					},
				},
			}),
		}.into_value()),
		with: vec![objects.clone().into_value()],
		description: "K8s-objects allow users to specify raw K8s objects in properties".into(),
		params: decl(obj! {
			"objects" => param_of(list_type(obj! {})),
		}).into(),
		..Default::default()
	}
	.publish()
}
