// hostalias, generated from its CUE by structured.GenerateSDK.
import { and, context, decl, Doc, eq, fmt, Let, listFor, listForKV, listType, local, not, onlyIf, orElse, paramOf, paramRefs, patchStrategy, stringType } from "../../ts/typed";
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
		[Let("existingIPs")]: [
			listFor(existing, (e) => e.ip),
		],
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
		"hostAliases": paramOf(listType({
	ip: stringType,
	hostnames: listType(stringType),
})).describe("Specify the hostAliases to add"),
	}),
	errors: [
		listFor(aliases, (a) => onlyIf(not(a.ip.isSet()), fmt`a host alias needs an ip: ${strings.join(a.hostnames, ", ")}`)),
	],
	patch: {
		spec: {
			template: {
				spec: {
					[Doc("hostAliases")]: patchStrategy("replace"),
					hostAliases: list.concat([
						[
							listFor(existing, (e) => ({
									// a pod's alias may have no hostnames
									[Let("have")]: orElse(e.hostnames, []),
									[Let("extra")]: list.concat([
										listFor(aliases, (a) => onlyIf(eq(a.ip, e.ip), a.hostnames)),
									]),
									ip: e.ip,
									hostnames: list.concat([
										have,
										[
											listForKV(extra, (i, h) => onlyIf(and(not(list.contains(have, h)), not(list.contains(list.slice(extra, 0, i), h))), h)),
										],
									]),
								})),
						],
						[
							listForKV(aliases, (i, a) => onlyIf(and(not(list.contains(existingIPs, a.ip)), not(list.contains([
									listFor(list.slice(aliases, 0, i), (b) => b.ip),
								], a.ip))), {
									[Let("names")]: list.concat([
										listFor(aliases, (b) => onlyIf(eq(b.ip, a.ip), b.hostnames)),
									]),
									ip: a.ip,
									hostnames: [
										listForKV(names, (j, h) => onlyIf(not(list.contains(list.slice(names, 0, j), h)), h)),
									],
								})),
						],
					]),
				},
			},
		},
	},
}));
