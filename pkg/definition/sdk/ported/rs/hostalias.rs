// hostalias, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// hostalias publishes hostalias.
pub fn hostalias() -> String {
	let aliases = local("aliases");
	let existing = local("existing");
	let existingIPs = local("existingIPs");
	let extra = local("extra");
	let have = local("have");
	let names = local("names");
	TraitDefinition {
		name: "hostalias",
		more: obj! {
			// each IP appears once, in order: the pod's aliases first, then the trait's, with every hostname listed once.
			// The patch is checked without context, so its values reach the pod's aliases only through loop variables.
			Let("aliases") => p("hostAliases"),
			Let("existing") => or_else(ctx().get("output").get("spec").get("template").get("spec").get("hostAliases"), arr![]),
			Let("existingIPs") => arr![
				list_for(existing.clone(), |e| e.get("ip")),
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
			list_for(aliases.clone(), |a| only_if(not(a.get("ip").is_set()), fmt!("a host alias needs an ip: {}", strings::join(a.get("hostnames"), ", ")))),
		].into(),
		patch: obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						Doc("hostAliases") => patch_strategy("replace"),
						"hostAliases" => list::concat(arr![
							arr![
								list_for(existing.clone(), |e| obj! {
										// a pod's alias may have no hostnames
										Let("have") => or_else(e.get("hostnames"), arr![]),
										Let("extra") => list::concat(arr![
											list_for(aliases.clone(), |a| only_if(eq(a.get("ip"), e.get("ip")), a.get("hostnames"))),
										]),
										"ip" => e.get("ip"),
										"hostnames" => list::concat(arr![
											have.clone(),
											arr![
												list_for_kv(extra.clone(), |i, h| only_if(and(not(list::contains(have.clone(), h.clone())), not(list::contains(list::slice(extra.clone(), 0, i.clone()), h.clone()))), h.clone())),
											],
										]),
									}),
							],
							arr![
								list_for_kv(aliases.clone(), |i, a| only_if(and(not(list::contains(existingIPs.clone(), a.get("ip"))), not(list::contains(arr![
										list_for(list::slice(aliases.clone(), 0, i.clone()), |b| b.get("ip")),
									], a.get("ip")))), obj! {
										Let("names") => list::concat(arr![
											list_for(aliases.clone(), |b| only_if(eq(b.get("ip"), a.get("ip")), b.get("hostnames"))),
										]),
										"ip" => a.get("ip"),
										"hostnames" => arr![
											list_for_kv(names.clone(), |j, h| only_if(not(list::contains(list::slice(names.clone(), 0, j.clone()), h.clone())), h.clone())),
										],
									})),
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
