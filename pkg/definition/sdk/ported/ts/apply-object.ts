// apply-object, generated from its CUE by structured.GenerateSDK.
import { and, at, context, decl, eq, fail, firstOf, fmt, hidden, If, len, Let, local, objectType, onlyIf, orElse, paramOf, paramRefs, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { list } from "../../ts/stdlib";
import { kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const place = hidden("place");
const at_ = local("at");

console.log(defineWorkflowStep({
	name: "apply-object",
	imports: ["vela/kube"],
	description: "Apply raw kubernetes objects for your workflow steps",
	params: decl({
		"value": paramOf(objectType).describe("Specify Kubernetes native resource object to be applied"),
		"environment": t.string().describe("The project's environment to use, in place of a namespace").optional(),
		"cluster": t.string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
	}),
	category: "Resource Management",
	idempotent: true,
	run: {
		// The environment's namespace and cluster, or those given.
		[place]: {
			[If(p.environment.isUnset())]: {
				cluster: p.cluster,
			},
			[If(p.environment.isSet())]: {
				[Let("at")]: orElse(at(ctx.project.environments, p.environment), fail(fmt`the project has no environment ${p.environment}`)),
				namespace: at_.namespace,
				cluster: firstOf(onlyIf(and(eq(p.cluster, ""), eq(len(at_.clusters), 1)), at(at_.clusters, 0)), onlyIf(eq(p.cluster, ""), fail(fmt`environment ${p.environment} is on several clusters: set cluster`)), onlyIf(list.contains(at_.clusters, p.cluster), p.cluster), fail(fmt`environment ${p.environment} is not on cluster ${p.cluster}`)),
			},
		},
		apply: kube.Apply.callWith({
			value: p.value,
			cluster: place.cluster,
			[If(p.environment.isSet())]: {
				value: {
					metadata: {
						namespace: place.namespace,
					},
				},
			},
		}),
	},
}));
