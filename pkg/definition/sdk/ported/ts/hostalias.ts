// hostalias, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(defineTrait({
	name: "hostalias",
	imports: ["list", "strings"],
	more: {
		// each IP appears once, in order: the pod's aliases first, then the trait's, with every hostname listed once.
		// The patch is checked without context, so its values reach the pod's aliases only through loop variables.
		[Let("aliases")]: p.hostAliases,
		[Let("existing")]: cue("[if context.output.spec.template.spec.hostAliases != _|_ {context.output.spec.template.spec.hostAliases}, []][0]"),
		[Let("existingIPs")]: cue("[for e in existing {e.ip}]"),
	},
	description: "Add host aliases on K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	podDisruptive: false,
	appliesTo: [
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	],
	params: decl({
		"hostAliases": t.cue(String.raw`[...{
	ip: string
	hostnames: [...string]
}]`).describe("Specify the hostAliases to add"),
	}),
	errors: cue("[for a in aliases if a.ip == _|_ {\"a host alias needs an ip: \\(strings.Join(a.hostnames, \", \"))\"}]"),
	patch: {
		spec: {
			template: {
				spec: {
					[Doc("hostAliases")]: "+patchStrategy=replace",
					hostAliases: cue(String.raw`list.Concat([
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
])`),
				},
			},
		},
	},
}));
