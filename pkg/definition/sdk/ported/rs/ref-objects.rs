// ref-objects, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// ref_objects publishes ref-objects.
pub fn ref_objects() -> String {
	let k8sObject = def("K8sObject");
	let objects = local("Objects");
	let deployment = local("deployment");
	let i = local("i");
	let observed = local("observed");
	let out = local("out");
	let ready = local("ready");
	let replicas = local("replicas");
	let updated = local("updated");
	let v = local("v");
	ComponentDefinition {
		name: "ref-objects",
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
			k8sObject => open(obj! {
				Doc(optional("resource")) => usage("The resource type for the Kubernetes objects"),
				optional("resource") => string_type(),
				Doc(optional("group")) => usage("The group name for the Kubernetes objects"),
				optional("group") => string_type(),
				Doc(optional("name")) => usage("If specified, fetch the Kubernetes objects with the name, exclusive to labelSelector"),
				optional("name") => string_type(),
				Doc(optional("namespace")) => usage("If specified, fetch the Kubernetes objects from the namespace. Otherwise, fetch from the application's namespace."),
				optional("namespace") => string_type(),
				Doc(optional("cluster")) => usage("If specified, fetch the Kubernetes objects from the cluster. Otherwise, fetch from the local cluster."),
				optional("cluster") => string_type(),
				Doc(optional("labelSelector")) => usage("If specified, fetch the Kubernetes objects according to the label selector, exclusive to name"),
				optional("labelSelector") => map_type(string_type()),
			}),
		}.into_value()),
		with: vec![objects.clone().into_value()],
		description: "Ref-objects allow users to specify ref objects to use. Notice that this component type have special handle logic.".into(),
		labels: obj! {
			"ui-hidden" => "true",
		}.into(),
		params: decl(obj! {
			"objects" => param_of(list_type(k8sObject.clone())).describe("If specified, application will fetch native Kubernetes objects according to the object description").optional(),
			"urls" => t::list(t::string()).describe("If specified, the objects in the urls will be loaded.").optional(),
		}).into(),
		// A Deployment reports its replicas; anything else is healthy as it stands.
		status: obj! {
			Let("out") => ctx().get("output"),
			Let("deployment") => and(eq(out.get("apiVersion"), "apps/v1"), eq(out.get("kind"), "Deployment")),
			Let("ready") => or_else(out.get("status").get("readyReplicas"), 0),
			Let("updated") => or_else(out.get("status").get("updatedReplicas"), 0),
			Let("replicas") => or_else(out.get("status").get("replicas"), 0),
			Let("observed") => or_else(out.get("status").get("observedGeneration"), 0),
			"healthy" => first_of!(each(If(deployment.clone()), and(and(and(eq(out.get("spec").get("replicas"), ready.clone()), eq(out.get("spec").get("replicas"), updated.clone())), eq(out.get("spec").get("replicas"), replicas.clone())), ge(observed.clone(), out.get("metadata").get("generation")))), true),
			"message" => first_of!(each(If(deployment.clone()), fmt!("Ready:{}/{}", ready.clone(), out.get("spec").get("replicas"))), ""),
		}.into(),
		..Default::default()
	}
	.publish()
}
