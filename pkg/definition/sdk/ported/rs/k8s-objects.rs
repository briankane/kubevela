// k8s-objects, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// k8s_objects publishes k8s-objects.
pub fn k8s_objects() -> String {
	let objects = local("Objects");
	ComponentDefinition {
		name: "k8s-objects",
		helpers: Some(obj! {
			// Objects is a component whose objects are given as properties: the first is
			// the output and the rest are outputs, numbered from one. Each definition gives
			// the objects param its type.
			Let("Objects") => component_schema().with(obj! {
				"params" => obj! {
					"objects" => obj! {},
				},
				"workload" => obj! {
					"type" => "autodetects.core.oam.dev",
					"resource" => open(obj! {
						If(p("objects").is_set()) => obj! {
							If(gt(len(p("objects")), 0)) => obj! {
								..at(p("objects"), 0),
							},
						},
					}),
				},
				"outputs" => obj! {
					..only_if(p("objects").is_set(), obj_for_kv(p("objects"), |key_, object| only_if(gt(key_.clone(), 0), obj! {
							key(fmt!("objects-{}", key_.clone())) => obj! {
								"resource" => object.clone(),
							},
						}))),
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
