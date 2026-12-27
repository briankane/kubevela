// export2config, generated from its CUE by structured.GenerateSDK.
import { and, at, call, cast, context, decl, def, eq, fail, firstOf, fmt, hidden, If, len, Let, local, onlyIf, orElse, parameterSchema, paramOf, paramRefs, stringType, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { configMap } from "../../ts/kinds";
import { list } from "../../ts/stdlib";
import type { ConfigMap } from "../../ts/k8s";
import { kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const exportCluster = def("ExportCluster");
const place = hidden("place");
const at_ = local("at");

console.log(defineWorkflowStep({
	name: "export2config",
	imports: ["vela/kube"],
	helpers: {
		[exportCluster]: parameterSchema.with({
			type: stringType,
			default: "",
		}),
	},
	description: "Export data to specified Kubernetes ConfigMap in your workflow.",
	params: decl({
		"configName": t.string().describe("Specify the name of the config map"),
		"environment": t.string().describe("The project's environment to use, in place of a namespace").optional(),
		"namespace": t.string().describe("Specify the namespace of the config map").optional(),
		"data": paramOf({}).describe("Specify the data of config map"),
		"cluster": exportCluster.with({
			description: "Specify the cluster of the config map",
		}),
	}),
	category: "Resource Management",
	idempotent: true,
	run: {
		// The environment's namespace and cluster, or those given.
		[place]: {
			[If(p.environment.isUnset())]: {
				namespace: orElse(p.namespace, ctx.namespace),
				cluster: p.cluster,
			},
			[If(p.environment.isSet())]: {
				[Let("at")]: orElse(at(ctx.project.environments, p.environment), fail(fmt`the project has no environment ${p.environment}`)),
				namespace: at_.namespace,
				cluster: firstOf(onlyIf(and(eq(p.cluster, ""), eq(len(at_.clusters), 1)), at(at_.clusters, 0)), onlyIf(eq(p.cluster, ""), fail(fmt`environment ${p.environment} is on several clusters: set cluster`)), onlyIf(list.contains(at_.clusters, p.cluster), p.cluster), fail(fmt`environment ${p.environment} is not on cluster ${p.cluster}`)),
			},
		},
		apply: call(kube.Apply.of<ConfigMap>(), {
			cluster: place.cluster,
			value: cast<ConfigMap>(configMap({
				metadata: {
					name: p.configName,
					namespace: place.namespace,
				},
				data: p.data,
			})),
		}),
	},
}));
