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
			Let("Objects") => all!(component_schema(), obj! {
				"params" => obj! {
					"objects" => obj! {},
				},
				"workload" => obj! {
					"type" => "autodetects.core.oam.dev",
					"resource" => cue(r#"{
	if params.objects.value != _|_ if len(params.objects.value) > 0 {
		params.objects.value[0]
	}
	...
}"#),
				},
				"outputs" => cue(r#"{
	if params.objects.value != _|_ for i, v in params.objects.value if i > 0 {
		"objects-\(i)": resource: v
	}
}"#),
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
