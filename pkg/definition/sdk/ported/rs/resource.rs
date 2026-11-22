// resource, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// resource publishes resource.
pub fn resource() -> String {
	let quantity = def("Quantity");
	let podTrait = local("PodTrait");
	let both = local("both");
	let c = local("c");
	let content = local("content");
	let lim = local("lim");
	let m = local("m");
	let one = local("one");
	let onlyOne = local("onlyOne");
	let req = local("req");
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
			quantity => any_type().matches("^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)$"),
		}.into_value()),
		with: vec![podTrait.clone().into_value()],
		more: obj! {
			Let("c") => p("cpu"),
			Let("m") => p("memory"),
			Let("req") => p("requests"),
			Let("lim") => p("limits"),
			Let("both") => obj! {
				"resources" => obj! {
					If(and(and(and(c.clone().is_set(), m.clone().is_set()), not(req.clone().is_set())), not(lim.clone().is_set()))) => obj! {
						Doc("requests") => patch_strategy("retainKeys"),
						"requests" => obj! {
							"cpu" => c.clone(),
							"memory" => m.clone(),
						},
						Doc("limits") => patch_strategy("retainKeys"),
						"limits" => obj! {
							"cpu" => c.clone(),
							"memory" => m.clone(),
						},
					},
					If(req.clone().is_set()) => obj! {
						Doc("requests") => patch_strategy("retainKeys"),
						"requests" => obj! {
							"cpu" => req.get("cpu"),
							"memory" => req.get("memory"),
						},
					},
					If(lim.clone().is_set()) => obj! {
						Doc("limits") => patch_strategy("retainKeys"),
						"limits" => obj! {
							"cpu" => lim.get("cpu"),
							"memory" => lim.get("memory"),
						},
					},
				},
			},
			// cpu or memory alone sets only itself, leaving whatever the workload asks of
			// the other. It is a patch of its own because CUE carries a field's
			// patch-strategy comment from every branch that declares it, taken or not,
			// and retainKeys would drop the other.
			Let("onlyOne") => and(and(ne(c.clone().is_set(), m.clone().is_set()), not(req.clone().is_set())), not(lim.clone().is_set())),
			// retainKeys on a scalar replaces it in place, where a plain patch would conflict.
			Let("one") => obj! {
				If(c.clone().is_set()) => obj! {
					Doc("cpu") => patch_strategy("retainKeys"),
					"cpu" => c.clone(),
				},
				If(m.clone().is_set()) => obj! {
					Doc("memory") => patch_strategy("retainKeys"),
					"memory" => m.clone(),
				},
			},
			Let("content") => first_of!(each(If(onlyOne.clone()), obj! {
				"resources" => obj! {
					"requests" => one.clone(),
					"limits" => one.clone(),
				},
			}), each(If(not(onlyOne.clone())), both.clone())),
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
			"cpu" => param_of(one_of!(number_type(), string_type()).default(1)).describe("Specify the amount of cpu for requests and limits; set alone, memory is left as the workload sets it").optional(),
			"memory" => param_of(one_of!(quantity.clone()).default("2048Mi")).describe("Specify the amount of memory for requests and limits; set alone, cpu is left as the workload sets it").optional(),
			"requests" => param_of(obj! {
			Doc("cpu") => usage("Specify the amount of cpu for requests"),
			"cpu" => one_of!(number_type(), string_type()).default(1),
			Doc("memory") => usage("Specify the amount of memory for requests"),
			"memory" => one_of!(quantity.clone()).default("2048Mi"),
		}).describe("Specify the resources in requests").optional(),
			"limits" => param_of(obj! {
			Doc("cpu") => usage("Specify the amount of cpu for limits"),
			"cpu" => one_of!(number_type(), string_type()).default(1),
			Doc("memory") => usage("Specify the amount of memory for limits"),
			"memory" => one_of!(quantity.clone()).default("2048Mi"),
		}).describe("Specify the resources in limits").optional(),
		}).into(),
		patch: obj! {
			clauses!(If(ctx().get("output").get("spec").is_set()), If(ctx().get("output").get("spec").get("template").is_set())) => obj! {
				"spec" => obj! {
					"template" => obj! {
						"spec" => obj! {
							Doc("containers") => patch_key("name"),
							"containers" => arr![
								content.clone(),
							],
						},
					},
				},
			},
			clauses!(If(ctx().get("output").get("spec").is_set()), If(ctx().get("output").get("spec").get("jobTemplate").is_set())) => obj! {
				"spec" => obj! {
					"jobTemplate" => obj! {
						"spec" => obj! {
							"template" => obj! {
								"spec" => obj! {
									Doc("containers") => patch_key("name"),
									"containers" => arr![
										content.clone(),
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
