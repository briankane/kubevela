// read-object, generated from its CUE by structured.GenerateSDK.
import { and, at, call, context, decl, eq, fail, firstOf, fmt, hidden, If, len, Let, local, onlyIf, orElse, paramRefs, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { list } from "../../ts/stdlib";
import { kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const place = hidden("place");
const at_ = local("at");

console.log(defineWorkflowStep({
	name: "read-object",
	imports: ["vela/kube"],
	description: "Read Kubernetes objects from cluster for your workflow steps",
	params: decl({
		"apiVersion": t.string().describe("Specify the apiVersion of the object, defaults to 'core.oam.dev/v1beta1'").default("core.oam.dev/v1beta1"),
		"kind": t.string().describe("Specify the kind of the object, defaults to Application").default("Application"),
		"name": t.string().describe("Specify the name of the object"),
		"environment": t.string().describe("The project's environment to use, in place of a namespace").optional(),
		"namespace": t.string().describe("The namespace of the resource you want to read").default("default"),
		"cluster": t.string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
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
		output: call(kube.Read, {
			cluster: place.cluster,
			value: {
				apiVersion: p.apiVersion,
				kind: p.kind,
				metadata: {
					name: p.name,
					namespace: place.namespace,
				},
			},
		}),
	},
}));
