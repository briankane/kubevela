"""hostalias, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt
from vela_definitions.define import (Let, and_, context, decl, eq, list_for, list_for_kv, list_type, local, marked,
                                     not_, only_if, or_else, param_of, param_refs, string_type)
from vela_definitions.roles import define_trait
from vela_definitions.stdlib import list_, strings

p = param_refs()
ctx = context()
aliases = local("aliases")
existing = local("existing")
existingIPs = local("existingIPs")
extra = local("extra")
have = local("have")
names = local("names")

print(define_trait(
	"hostalias",
	more={
		# each IP appears once, in order: the pod's aliases first, then the trait's, with every hostname listed once.
		# The patch is checked without context, so its values reach the pod's aliases only through loop variables.
		Let("aliases"): p.hostAliases,
		Let("existing"): or_else(ctx.output.spec.template.spec.hostAliases, []),
		Let("existingIPs"): list_for(existing, lambda existing2: existing2.ip),
	},
	description="Add host aliases on K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params=decl({
		"hostAliases": param_of(list_type({
	"ip": string_type,
	"hostnames": list_type(string_type),
})).describe("Specify the hostAliases to add"),
	}),
	podDisruptive=False,
	appliesTo=[
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	],
	patch={
		"spec": {
			"template": {
				"spec": {
					"hostAliases": marked(list_.concat([
						[
							list_for(existing, lambda existing2: {
									# a pod's alias may have no hostnames
									Let("have"): or_else(existing2.hostnames, []),
									Let("extra"): list_.concat(list_for(aliases, lambda aliase: only_if(eq(aliase.ip, existing2.ip), aliase.hostnames))),
									"ip": existing2.ip,
									"hostnames": list_.concat([
										have,
										[
											list_for_kv(extra, lambda key_, extra2: only_if(and_(not_(list_.contains(have, extra2)), not_(list_.contains(list_.slice(extra, 0, key_), extra2))), extra2)),
										],
									]),
								}),
						],
						[
							list_for_kv(aliases, lambda key_, aliase: only_if(and_(not_(list_.contains(existingIPs, aliase.ip)), not_(list_.contains(list_for(list_.slice(aliases, 0, key_), lambda item: item.ip), aliase.ip))), {
									Let("names"): list_.concat(list_for(aliases, lambda aliase2: only_if(eq(aliase2.ip, aliase.ip), aliase2.hostnames))),
									"ip": aliase.ip,
									"hostnames": list_for_kv(names, lambda key2, name: only_if(not_(list_.contains(list_.slice(names, 0, key2), name)), name)),
								})),
						],
					])).patch_strategy("replace"),
				},
			},
		},
	},
	errors=list_for(aliases, lambda aliase: only_if(aliase.ip.is_unset(), fmt("a host alias needs an ip: {}", strings.join(aliase.hostnames, ", ")))),
))
