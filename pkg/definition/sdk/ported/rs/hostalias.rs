// hostalias, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// hostalias publishes hostalias.
pub fn hostalias() -> String {
	let a = local("a");
	let b = local("b");
	let e = local("e");
	let existing = local("existing");
	let h = local("h");
	let have = local("have");
	TraitDefinition {
		name: "hostalias",
		more: obj! {
			// each IP appears once, in order: the pod's aliases first, then the trait's, with every hostname listed once.
			// The patch is checked without context, so its values reach the pod's aliases only through loop variables.
			Let("aliases") => p("hostAliases"),
			Let("existing") => or_else(ctx().get("output").get("spec").get("template").get("spec").get("hostAliases"), arr![]),
			Let("existingIPs") => arr![
				each(For("e", existing.clone()), e.get("ip")),
			],
		},
		description: "Add host aliases on K8s pod for your workload which follows the pod spec in path 'spec.template'.".into(),
		pod_disruptive: false.into(),
		applies_to: arr![
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
		].into(),
		params: decl(obj! {
			"hostAliases" => param_of(list_type(obj! {
			"ip" => string_type(),
			"hostnames" => list_type(string_type()),
		})).describe("Specify the hostAliases to add"),
		}).into(),
		errors: arr![
			each(Clause("for a in aliases if a.ip == _|_"), fmt!("a host alias needs an ip: {}", strings::join(a.get("hostnames"), ", "))),
		].into(),
		patch: obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						Doc("hostAliases") => patch_strategy("replace"),
						"hostAliases" => list::concat(arr![
							arr![
								each(For("e", existing.clone()), obj! {
									// a pod's alias may have no hostnames
									Let("have") => or_else(e.get("hostnames"), arr![]),
									Let("extra") => list::concat(arr![
										each(Clause("for a in aliases if a.ip == e.ip"), a.get("hostnames")),
									]),
									"ip" => e.get("ip"),
									"hostnames" => list::concat(arr![
										have.clone(),
										arr![
											each(Clause("for i, h in extra if !list.Contains(have, h) && !list.Contains(list.Slice(extra, 0, i), h)"), h.clone()),
										],
									]),
								}),
							],
							arr![
								each(Clause("for i, a in aliases if !list.Contains(existingIPs, a.ip) && !list.Contains([for b in list.Slice(aliases, 0, i) {b.ip}], a.ip)"), obj! {
									Let("names") => list::concat(arr![
										each(Clause("for b in aliases if b.ip == a.ip"), b.get("hostnames")),
									]),
									"ip" => a.get("ip"),
									"hostnames" => arr![
										each(Clause("for j, h in names if !list.Contains(list.Slice(names, 0, j), h)"), h.clone()),
									],
								}),
							],
						]),
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
