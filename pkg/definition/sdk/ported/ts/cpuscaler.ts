// cpuscaler, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, intType, Let, ne, not, or, paramRefs, paramsSchema, rawParam, stringType, t, traitSchema } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(defineTrait({
	name: "cpuscaler",
	helpers: {
		// The replica bounds and scale target every HorizontalPodAutoscaler trait takes.
		"#ScaleParams": all(paramsSchema, {
			min: {
				type: intType,
				default: 1,
				description: "Specify the minimal number of replicas to which the autoscaler can scale down",
			},
			max: {
				type: intType,
				default: 10,
				description: "Specify the maximum number of of replicas to which the autoscaler can scale up",
			},
			targetAPIVersion: {
				type: stringType,
				default: "apps/v1",
				description: "Specify the apiVersion of scale target",
			},
			targetKind: {
				type: stringType,
				default: "Deployment",
				description: "Specify the kind of scale target",
			},
		}),
		// The spec fields of a HorizontalPodAutoscaler set from #ScaleParams.
		"#ScaleSpec": cue(String.raw`{
	#params: _
	scaleTargetRef: {
		apiVersion: #params.targetAPIVersion.value
		kind:       #params.targetKind.value
		name:       context.name
	}
	minReplicas: #params.min.value
	maxReplicas: #params.max.value
	...
}`),
		[Let("Autoscaler")]: all(traitSchema, {
			appliesTo: [
				"deployments.apps",
				"statefulsets.apps",
			],
			params: cue("#ScaleParams"),
		}),
	},
	with: [cue("Autoscaler")],
	description: "Automatically scale the component based on CPU usage.",
	params: decl({
		"cpuUtil": t.int().describe("Specify the average CPU utilization, for example, 50 means the CPU usage is 50%").default(50),
	}),
	outputs: {
		cpuscaler: {
			resource: {
				apiVersion: "autoscaling/v1",
				kind: "HorizontalPodAutoscaler",
				metadata: {
					name: ctx.name,
				},
				spec: all(all(cue("#ScaleSpec"), {
					"#params": cue("params"),
				}), {
					targetCPUUtilizationPercentage: p.cpuUtil,
				}),
			},
		},
	},
}));
