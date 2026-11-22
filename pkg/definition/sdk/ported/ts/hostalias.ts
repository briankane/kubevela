// hostalias, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, fmt, For, If, Let, listType, local, ne, not, or, orElse, paramOf, paramRefs, patchStrategy, rawParam, stringType, t } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";
import { list, strings } from "../../ts/stdlib";

const p = paramRefs();
const ctx = context();
const a = local("a");
const b = local("b");
const e = local("e");
const existing = local("existing");
const h = local("h");
const have = local("have");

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
		each(Clause("for a in aliases if a.ip == _|_"), fmt`a host alias needs an ip: ${strings.join(a.hostnames, ", ")}`),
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
									each(Clause("for a in aliases if a.ip == e.ip"), a.hostnames),
								]),
								ip: e.ip,
								hostnames: list.concat([
									have,
									[
										each(Clause("for i, h in extra if !list.Contains(have, h) \u0026\u0026 !list.Contains(list.Slice(extra, 0, i), h)"), h),
									],
								]),
							}),
						],
						[
							each(Clause("for i, a in aliases if !list.Contains(existingIPs, a.ip) \u0026\u0026 !list.Contains([for b in list.Slice(aliases, 0, i) {b.ip}], a.ip)"), {
								[Let("names")]: list.concat([
									each(Clause("for b in aliases if b.ip == a.ip"), b.hostnames),
								]),
								ip: a.ip,
								hostnames: [
									each(Clause("for j, h in names if !list.Contains(list.Slice(names, 0, j), h)"), h),
								],
							}),
						],
					]),
				},
			},
		},
	},
}));
