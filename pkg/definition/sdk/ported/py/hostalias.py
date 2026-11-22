"""hostalias, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, clauses, context, cue, decl,
                                     each, eq, list_type, local, ne, not_, or_, or_else, param_of, param_refs,
                                     patch_strategy, raw_param, string_type)
from vela_definitions.roles import define_trait
from vela_definitions.stdlib import list_, strings

p = param_refs()
ctx = context()
a = local("a")
aliases = local("aliases")
b = local("b")
e = local("e")
existing = local("existing")
existingIPs = local("existingIPs")
extra = local("extra")
h = local("h")
have = local("have")
i = local("i")
j = local("j")
names = local("names")

print(define_trait(
	"hostalias",
	more={
		# each IP appears once, in order: the pod's aliases first, then the trait's, with every hostname listed once.
		# The patch is checked without context, so its values reach the pod's aliases only through loop variables.
		Let("aliases"): p.hostAliases,
		Let("existing"): or_else(ctx.output.spec.template.spec.hostAliases, []),
		Let("existingIPs"): [
			each(For("e", existing), e.ip),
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
		each(clauses(For("a", aliases), If(not_(a.ip.is_set()))), fmt("a host alias needs an ip: {}", strings.join(a.hostnames, ", "))),
	],
	patch={
		"spec": {
			"template": {
				"spec": {
					Doc("hostAliases"): patch_strategy("replace"),
					"hostAliases": list_.concat([
						[
							each(For("e", existing), {
								# a pod's alias may have no hostnames
								Let("have"): or_else(e.hostnames, []),
								Let("extra"): list_.concat([
									each(clauses(For("a", aliases), If(eq(a.ip, e.ip))), a.hostnames),
								]),
								"ip": e.ip,
								"hostnames": list_.concat([
									have,
									[
										each(clauses(For("i, h", extra), If(and_(not_(list_.contains(have, h)), not_(list_.contains(list_.slice(extra, 0, i), h))))), h),
									],
								]),
							}),
						],
						[
							each(clauses(For("i, a", aliases), If(and_(not_(list_.contains(existingIPs, a.ip)), not_(list_.contains([
								each(For("b", list_.slice(aliases, 0, i)), b.ip),
							], a.ip))))), {
								Let("names"): list_.concat([
									each(clauses(For("b", aliases), If(eq(b.ip, a.ip))), b.hostnames),
								]),
								"ip": a.ip,
								"hostnames": [
									each(clauses(For("j, h", names), If(not_(list_.contains(list_.slice(names, 0, j), h)))), h),
								],
							}),
						],
					]),
				},
			},
		},
	},
))
