// ref-objects, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// ref_objects publishes ref-objects.
pub fn ref_objects() -> String {
	ComponentDefinition {
		name: "ref-objects",
		helpers: Some(obj! {
			// Objects is a component whose objects are given as properties: the first is
			// the output and the rest are outputs, numbered from one. Each definition gives
			// the objects param its type.
			Let("Objects") => all!(cue("definition.#Component"), obj! {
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
			"#K8sObject" => cue(r#"{
	// +usage=The resource type for the Kubernetes objects
	resource?: string
	// +usage=The group name for the Kubernetes objects
	group?: string
	// +usage=If specified, fetch the Kubernetes objects with the name, exclusive to labelSelector
	name?: string
	// +usage=If specified, fetch the Kubernetes objects from the namespace. Otherwise, fetch from the application's namespace.
	namespace?: string
	// +usage=If specified, fetch the Kubernetes objects from the cluster. Otherwise, fetch from the local cluster.
	cluster?: string
	// +usage=If specified, fetch the Kubernetes objects according to the label selector, exclusive to name
	labelSelector?: [string]: string
	...
}"#),
		}.into_value()),
		with: vec![cue("Objects").into_value()],
		description: "Ref-objects allow users to specify ref objects to use. Notice that this component type have special handle logic.".into(),
		labels: obj! {
			"ui-hidden" => "true",
		}.into(),
		params: decl(obj! {
			"objects" => t::cue("[...#K8sObject]").describe("If specified, application will fetch native Kubernetes objects according to the object description").optional(),
			"urls" => t::list(t::string()).describe("If specified, the objects in the urls will be loaded.").optional(),
		}).into(),
		// A Deployment reports its replicas; anything else is healthy as it stands.
		status: obj! {
			Let("out") => ctx().get("output"),
			Let("deployment") => and(eq(cue("out.apiVersion"), "apps/v1"), eq(cue("out.kind"), "Deployment")),
			Let("ready") => cue("[if out.status.readyReplicas != _|_ {out.status.readyReplicas}, 0][0]"),
			Let("updated") => cue("[if out.status.updatedReplicas != _|_ {out.status.updatedReplicas}, 0][0]"),
			Let("replicas") => cue("[if out.status.replicas != _|_ {out.status.replicas}, 0][0]"),
			Let("observed") => cue("[if out.status.observedGeneration != _|_ {out.status.observedGeneration}, 0][0]"),
			"healthy" => cue(r#"[
	if deployment {out.spec.replicas == ready && out.spec.replicas == updated && out.spec.replicas == replicas && observed >= out.metadata.generation},
	true,
][0]"#),
			"message" => cue("[if deployment {\"Ready:\\(ready)/\\(out.spec.replicas)\"}, \"\"][0]"),
		}.into(),
		..Default::default()
	}
	.publish()
}
