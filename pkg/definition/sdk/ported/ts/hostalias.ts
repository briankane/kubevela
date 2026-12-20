// hostalias, generated from its CUE by structured.GenerateSDK.
import { and, context, decl, eq, fmt, Let, listFor, listForKV, listType, local, marked, not, onlyIf, orElse, paramOf, paramRefs, stringType } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";
import { list, strings } from "../../ts/stdlib";

const p = paramRefs();
const ctx = context();
const aliases = local("aliases");
const existing = local("existing");
const existingIPs = local("existingIPs");
const extra = local("extra");
const have = local("have");
const names = local("names");

console.log(defineTrait({
	name: "hostalias",
	more: {
		// each IP appears once, in order: the pod's aliases first, then the trait's, with every hostname listed once.
		// The patch is checked without context, so its values reach the pod's aliases only through loop variables.
		[Let("aliases")]: p.hostAliases,
		[Let("existing")]: orElse(ctx.output.spec.template.spec.hostAliases, []),
		[Let("existingIPs")]: listFor(existing, (existing2) => existing2.ip),
	},
	description: "Add host aliases on K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params: decl({
		"hostAliases": paramOf(listType({
	ip: stringType,
	hostnames: listType(stringType),
})).describe("Specify the hostAliases to add"),
	}),
	podDisruptive: false,
	appliesTo: [
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	],
	patch: {
		spec: {
			template: {
				spec: {
					hostAliases: marked(list.concat([
						[
							listFor(existing, (existing2) => ({
									// a pod's alias may have no hostnames
									[Let("have")]: orElse(existing2.hostnames, []),
									[Let("extra")]: list.concat(listFor(aliases, (aliase) => onlyIf(eq(aliase.ip, existing2.ip), aliase.hostnames))),
									ip: existing2.ip,
									hostnames: list.concat([
										have,
										[
											listForKV(extra, (key_, extra2) => onlyIf(and(not(list.contains(have, extra2)), not(list.contains(list.slice(extra, 0, key_), extra2))), extra2)),
										],
									]),
								})),
						],
						[
							listForKV(aliases, (key_, aliase) => onlyIf(and(not(list.contains(existingIPs, aliase.ip)), not(list.contains(listFor(list.slice(aliases, 0, key_), (item) => item.ip), aliase.ip))), {
									[Let("names")]: list.concat(listFor(aliases, (aliase2) => onlyIf(eq(aliase2.ip, aliase.ip), aliase2.hostnames))),
									ip: aliase.ip,
									hostnames: listForKV(names, (key2, name) => onlyIf(not(list.contains(list.slice(names, 0, key2), name)), name)),
								})),
						],
					])).patchStrategy("replace"),
				},
			},
		},
	},
	errors: listFor(aliases, (aliase) => onlyIf(aliase.ip.isUnset(), fmt`a host alias needs an ip: ${strings.join(aliase.hostnames, ", ")}`)),
}));
