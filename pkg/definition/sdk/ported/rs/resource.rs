// resource, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// resource publishes resource.
pub fn resource() -> String {
	TraitDefinition {
		name: "resource",
		helpers: Some(obj! {
			// A trait patching the pod template of the common pod-owning workloads, which
			// restarts their pods.
			Let("PodTrait") => all!(trait_schema(), obj! {
				"podDisruptive" => true,
				"appliesTo" => list_type(string_type()).default(arr![
					"deployments.apps",
					"statefulsets.apps",
					"daemonsets.apps",
					"jobs.batch",
				]),
			}),
			"#Quantity" => cue("=~\"^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)$\""),
		}.into_value()),
		with: vec![cue("PodTrait").into_value()],
		more: obj! {
			Let("c") => p("cpu"),
			Let("m") => p("memory"),
			Let("req") => p("requests"),
			Let("lim") => p("limits"),
			Let("both") => obj! {
				"resources" => obj! {
					If(and(and(and(cue("c").is_set(), cue("m").is_set()), not(cue("req").is_set())), not(cue("lim").is_set()))) => obj! {
						Doc("requests") => "+patchStrategy=retainKeys",
						"requests" => obj! {
							"cpu" => cue("c"),
							"memory" => cue("m"),
						},
						Doc("limits") => "+patchStrategy=retainKeys",
						"limits" => obj! {
							"cpu" => cue("c"),
							"memory" => cue("m"),
						},
					},
					If(cue("req").is_set()) => obj! {
						Doc("requests") => "+patchStrategy=retainKeys",
						"requests" => obj! {
							"cpu" => cue("req.cpu"),
							"memory" => cue("req.memory"),
						},
					},
					If(cue("lim").is_set()) => obj! {
						Doc("limits") => "+patchStrategy=retainKeys",
						"limits" => obj! {
							"cpu" => cue("lim.cpu"),
							"memory" => cue("lim.memory"),
						},
					},
				},
			},
			// cpu or memory alone sets only itself, leaving whatever the workload asks of
			// the other. It is a patch of its own because CUE carries a field's
			// patch-strategy comment from every branch that declares it, taken or not,
			// and retainKeys would drop the other.
			Let("onlyOne") => and(and(ne(cue("c").is_set(), cue("m").is_set()), not(cue("req").is_set())), not(cue("lim").is_set())),
			// retainKeys on a scalar replaces it in place, where a plain patch would conflict.
			Let("one") => obj! {
				If(cue("c").is_set()) => obj! {
					Doc("cpu") => "+patchStrategy=retainKeys",
					"cpu" => cue("c"),
				},
				If(cue("m").is_set()) => obj! {
					Doc("memory") => "+patchStrategy=retainKeys",
					"memory" => cue("m"),
				},
			},
			Let("content") => cue("[if onlyOne {{resources: {requests: one, limits: one}}}, if !onlyOne {both}][0]"),
		},
		description: "Add resource requests and limits on K8s pod for your workload which follows the pod spec in path 'spec.template.'".into(),
		applies_to: arr![
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
			"cronjobs.batch",
		].into(),
		// cpu and memory are optional, so their defaults sit in their types: a default
		// would set them, and either one set alone patches only itself.
		params: decl(obj! {
			"cpu" => t::cue("*1 | number | string").describe("Specify the amount of cpu for requests and limits; set alone, memory is left as the workload sets it").optional(),
			"memory" => t::cue("*\"2048Mi\" | #Quantity").describe("Specify the amount of memory for requests and limits; set alone, cpu is left as the workload sets it").optional(),
			"requests" => t::cue(r#"{
	// +usage=Specify the amount of cpu for requests
	cpu: *1 | number | string
	// +usage=Specify the amount of memory for requests
	memory: *"2048Mi" | #Quantity
}"#).describe("Specify the resources in requests").optional(),
			"limits" => t::cue(r#"{
	// +usage=Specify the amount of cpu for limits
	cpu: *1 | number | string
	// +usage=Specify the amount of memory for limits
	memory: *"2048Mi" | #Quantity
}"#).describe("Specify the resources in limits").optional(),
		}).into(),
		patch: obj! {
			Clause("if context.output.spec != _|_ if context.output.spec.template != _|_") => obj! {
				"spec" => obj! {
					"template" => obj! {
						"spec" => obj! {
							Doc("containers") => "+patchKey=name",
							"containers" => arr![
								cue("content"),
							],
						},
					},
				},
			},
			Clause("if context.output.spec != _|_ if context.output.spec.jobTemplate != _|_") => obj! {
				"spec" => obj! {
					"jobTemplate" => obj! {
						"spec" => obj! {
							"template" => obj! {
								"spec" => obj! {
									Doc("containers") => "+patchKey=name",
									"containers" => arr![
										cue("content"),
									],
								},
							},
						},
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
