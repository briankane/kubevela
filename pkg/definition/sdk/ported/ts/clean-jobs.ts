// clean-jobs, generated from its CUE by structured.GenerateSDK.
import { and, at, call, context, decl, eq, fail, firstOf, fmt, hidden, If, len, Let, local, objectType, onlyIf, orElse, paramOf, paramRefs, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { job } from "../../ts/kinds";
import { list } from "../../ts/stdlib";
import { kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const place = hidden("place");
const at_ = local("at");
const filter = local("filter");
const targetNamespace = local("targetNamespace");

console.log(defineWorkflowStep({
	name: "clean-jobs",
	imports: ["vela/kube"],
	description: "clean applied jobs in the cluster",
	params: decl({
		"labelselector": paramOf(objectType).optional(),
		"namespace": t.string().default(ctx.namespace),
		"cluster": t.string().describe("The cluster to clean, default is the current control plane cluster").default(""),
		"environment": t.string().describe("The project's environment to use, in place of a namespace").optional(),
	}),
	category: "Resource Management",
	idempotent: true,
	run: {
		// The environment's namespace and cluster, or those given.
		[place]: {
			[If(p.environment.isUnset())]: {
				namespace: p.namespace,
				cluster: p.cluster,
			},
			[If(p.environment.isSet())]: {
				[Let("at")]: orElse(at(ctx.project.environments, p.environment), fail(fmt`the project has no environment ${p.environment}`)),
				namespace: at_.namespace,
				cluster: firstOf(onlyIf(and(eq(p.cluster, ""), eq(len(at_.clusters), 1)), at(at_.clusters, 0)), onlyIf(eq(p.cluster, ""), fail(fmt`environment ${p.environment} is on several clusters: set cluster`)), onlyIf(list.contains(at_.clusters, p.cluster), p.cluster), fail(fmt`environment ${p.environment} is not on cluster ${p.cluster}`)),
			},
		},
		// Interpolating resolves the parameter's default before it meets kube.#Delete's own default.
		[Let("targetNamespace")]: fmt`${place.namespace}`,
		[Let("filter")]: {
			namespace: targetNamespace,
			[If(p.labelselector.isSet())]: {
				matchingLabels: p.labelselector,
			},
			[If(p.labelselector.isUnset())]: {
				matchingLabels: {
					"workflow.oam.dev/name": ctx.name,
				},
			},
		},
		cleanJobs: call(kube.Delete, {
			cluster: place.cluster,
			value: job({
				metadata: {
					name: ctx.name,
					namespace: targetNamespace,
				},
			}),
			filter: filter,
		}),
		cleanPods: call(kube.Delete, {
			cluster: place.cluster,
			value: {
				apiVersion: "v1",
				kind: "pod",
				metadata: {
					name: ctx.name,
					namespace: targetNamespace,
				},
			},
			filter: filter,
		}),
	},
}));
