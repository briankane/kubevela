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
			Let("existing") => or_else(ctx().get(["output", "spec", "template", "spec", "hostAliases"]), arr![]),
			Let("existingIPs") => list_for(existing.clone(), |existing2| existing2.get("ip")),
		},
		description: "Add host aliases on K8s pod for your workload which follows the pod spec in path 'spec.template'.".into(),
		params: decl(obj! {
			"hostAliases" => param_of(list_type(obj! {
			"ip" => string_type(),
			"hostnames" => list_type(string_type()),
		})).describe("Specify the hostAliases to add"),
		}).into(),
		pod_disruptive: false.into(),
		applies_to: arr![
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
		].into(),
		patch: obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						"hostAliases" => marked(list::concat(arr![
							arr![
								list_for(existing.clone(), |existing2| obj! {
										// a pod's alias may have no hostnames
										Let("have") => or_else(existing2.get("hostnames"), arr![]),
										Let("extra") => list::concat(list_for(aliases.clone(), |aliase| only_if(eq(aliase.get("ip"), existing2.get("ip")), aliase.get("hostnames")))),
										"ip" => existing2.get("ip"),
										"hostnames" => list::concat(arr![
											have.clone(),
											arr![
												list_for_kv(extra.clone(), |key_, extra2| only_if(and(not(list::contains(have.clone(), extra2.clone())), not(list::contains(list::slice(extra.clone(), 0, key_.clone()), extra2.clone()))), extra2.clone())),
											],
										]),
									}),
							],
							arr![
								list_for_kv(aliases.clone(), |key_, aliase| only_if(and(not(list::contains(existingIPs.clone(), aliase.get("ip"))), not(list::contains(list_for(list::slice(aliases.clone(), 0, key_.clone()), |item| item.get("ip")), aliase.get("ip")))), obj! {
										Let("names") => list::concat(list_for(aliases.clone(), |aliase2| only_if(eq(aliase2.get("ip"), aliase.get("ip")), aliase2.get("hostnames")))),
										"ip" => aliase.get("ip"),
										"hostnames" => list_for_kv(names.clone(), |key2, name| only_if(not(list::contains(list::slice(names.clone(), 0, key2.clone()), name.clone())), name.clone())),
									})),
							],
						])).patch_strategy("replace"),
					},
				},
			},
		}.into(),
		errors: list_for(aliases.clone(), |aliase| only_if(aliase.get("ip").is_unset(), fmt!("a host alias needs an ip: {}", strings::join(aliase.get("hostnames"), ", ")))).into(),
		..Default::default()
	}
	.publish()
}
