"""hostalias, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     list_type, ne, not_, or_, or_else, param_of, param_refs, patch_strategy, raw_param,
                                     string_type)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

print(define_trait(
	"hostalias",
	imports=["list", "strings"],
	more={
		# each IP appears once, in order: the pod's aliases first, then the trait's, with every hostname listed once.
		# The patch is checked without context, so its values reach the pod's aliases only through loop variables.
		Let("aliases"): p.hostAliases,
		Let("existing"): or_else(ctx.output.spec.template.spec.hostAliases, []),
		Let("existingIPs"): cue("[for e in existing {e.ip}]"),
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
	errors=cue("[for a in aliases if a.ip == _|_ {\"a host alias needs an ip: \\(strings.Join(a.hostnames, \", \"))\"}]"),
	patch={
		"spec": {
			"template": {
				"spec": {
					Doc("hostAliases"): patch_strategy("replace"),
					"hostAliases": cue(r'''list.Concat([
	[for e in existing {
		// a pod's alias may have no hostnames
		let have = [if e.hostnames != _|_ {e.hostnames}, []][0]
		let extra = list.Concat([for a in aliases if a.ip == e.ip {a.hostnames}])
		ip: e.ip
		hostnames: list.Concat([have, [for i, h in extra if !list.Contains(have, h) && !list.Contains(list.Slice(extra, 0, i), h) {h}]])
	}],
	[for i, a in aliases if !list.Contains(existingIPs, a.ip) && !list.Contains([for b in list.Slice(aliases, 0, i) {b.ip}], a.ip) {
		let names = list.Concat([for b in aliases if b.ip == a.ip {b.hostnames}])
		ip: a.ip
		hostnames: [for j, h in names if !list.Contains(list.Slice(names, 0, j), h) {h}]
	}],
])'''),
				},
			},
		},
	},
))
