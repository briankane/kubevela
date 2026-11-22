// hostalias, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, clauses, context, cue, decl, Doc, each, eq, fmt, For, If, Let, listType, local, ne, not, or, orElse, paramOf, paramRefs, patchStrategy, rawParam, stringType, t } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";
import { list, strings } from "../../ts/stdlib";

const p = paramRefs();
const ctx = context();
const a = local("a");
const aliases = local("aliases");
const b = local("b");
const e = local("e");
const existing = local("existing");
const existingIPs = local("existingIPs");
const extra = local("extra");
const h = local("h");
const have = local("have");
const i = local("i");
const j = local("j");
const names = local("names");

console.log(defineTrait({
	name: "hostalias",
	more: {
		// each IP appears once, in order: the pod's aliases first, then the trait's, with every hostname listed once.
		// The patch is checked without context, so its values reach the pod's aliases only through loop variables.
		[Let("aliases")]: p.hostAliases,
		[Let("existing")]: orElse(ctx.output.spec.template.spec.hostAliases, []),
		[Let("existingIPs")]: [
			each(For("e", existing), e.ip),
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
		each(clauses(For("a", aliases), If(not(a.ip.isSet()))), fmt`a host alias needs an ip: ${strings.join(a.hostnames, ", ")}`),
	],
	patch: {
		spec: {
			template: {
				spec: {
					[Doc("hostAliases")]: patchStrategy("replace"),
					hostAliases: list.concat([
						[
							each(For("e", existing), {
								// a pod's alias may have no hostnames
								[Let("have")]: orElse(e.hostnames, []),
								[Let("extra")]: list.concat([
									each(clauses(For("a", aliases), If(eq(a.ip, e.ip))), a.hostnames),
								]),
								ip: e.ip,
								hostnames: list.concat([
									have,
									[
										each(clauses(For("i, h", extra), If(and(not(list.contains(have, h)), not(list.contains(list.slice(extra, 0, i), h))))), h),
									],
								]),
							}),
						],
						[
							each(clauses(For("i, a", aliases), If(and(not(list.contains(existingIPs, a.ip)), not(list.contains([
								each(For("b", list.slice(aliases, 0, i)), b.ip),
							], a.ip))))), {
								[Let("names")]: list.concat([
									each(clauses(For("b", aliases), If(eq(b.ip, a.ip))), b.hostnames),
								]),
								ip: a.ip,
								hostnames: [
									each(clauses(For("j, h", names), If(not(list.contains(list.slice(names, 0, j), h)))), h),
								],
							}),
						],
					]),
				},
			},
		},
	},
}));
