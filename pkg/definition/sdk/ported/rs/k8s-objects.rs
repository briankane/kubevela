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
			"kstatus" => param_of(closed(obj! {
			"enabled" => marked(bool_type().default(false)).usage("Switch kstatus health on. Off by default here; a crate's auxiliary tiers have it on unless their kstatus block sets enabled: false."),
			"strict" => marked(bool_type().default(false)).usage("For kinds kstatus has no rules for, wait for Ready=True, Established=True or an observed generation that has caught up. kstatus otherwise calls such an object healthy before its controller has reported anything"),
			optional("exclude") => marked(list_type(obj! {
				optional("output") => string_type(),
				optional("group") => string_type(),
				optional("kind") => string_type(),
				optional("name") => string_type(),
			})).usage("Objects not checked. An entry matches an object when every field it sets matches: the output name (output, objects-1, ...), group, kind or name"),
		})).describe("Judge the objects' health with kstatus, the readiness rules kubectl and Flux use. Without it the component is healthy once its objects are applied").optional(),
		}).into(),
		// Healthy once applied, unless the kstatus parameter switches kstatus on.
		status: obj! {
			"healthy" => true,
			If(p("kstatus").is_set()) => obj! {
				"kstatus" => p("kstatus"),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
