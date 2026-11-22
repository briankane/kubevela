"""hostalias, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt
from vela_definitions.define import (Doc, Let, and_, context, decl, eq, list_for, list_for_kv, list_type, local, not_,
                                     only_if, or_else, param_of, param_refs, patch_strategy, string_type)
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
		Let("existingIPs"): [
			list_for(existing, lambda e: e.ip),
		],
	},
	description="Add host aliases on K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	podDisruptive=False,
	appliesTo=[
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	],
	params=decl({
		"hostAliases": param_of(list_type({
	"ip": string_type,
	"hostnames": list_type(string_type),
})).describe("Specify the hostAliases to add"),
	}),
	errors=[
		list_for(aliases, lambda a: only_if(not_(a.ip.is_set()), fmt("a host alias needs an ip: {}", strings.join(a.hostnames, ", ")))),
	],
	patch={
		"spec": {
			"template": {
				"spec": {
					Doc("hostAliases"): patch_strategy("replace"),
					"hostAliases": list_.concat([
						[
							list_for(existing, lambda e: {
									# a pod's alias may have no hostnames
									Let("have"): or_else(e.hostnames, []),
									Let("extra"): list_.concat([
										list_for(aliases, lambda a: only_if(eq(a.ip, e.ip), a.hostnames)),
									]),
									"ip": e.ip,
									"hostnames": list_.concat([
										have,
										[
											list_for_kv(extra, lambda i, h: only_if(and_(not_(list_.contains(have, h)), not_(list_.contains(list_.slice(extra, 0, i), h))), h)),
										],
									]),
								}),
						],
						[
							list_for_kv(aliases, lambda i, a: only_if(and_(not_(list_.contains(existingIPs, a.ip)), not_(list_.contains([
									list_for(list_.slice(aliases, 0, i), lambda b: b.ip),
								], a.ip))), {
									Let("names"): list_.concat([
										list_for(aliases, lambda b: only_if(eq(b.ip, a.ip), b.hostnames)),
									]),
									"ip": a.ip,
									"hostnames": [
										list_for_kv(names, lambda j, h: only_if(not_(list_.contains(list_.slice(names, 0, j), h)), h)),
									],
								})),
						],
					]),
				},
			},
		},
	},
))
