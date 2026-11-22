// hpa, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, enumType, eq, For, If, intType, Let, local, ne, not, or, paramRefs, paramsSchema, rawParam, stringType, t, traitSchema } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const scaleParams = def("ScaleParams");
const scaleSpec = def("ScaleSpec");
const target = def("Target");
const params = def("params");
const type = def("type");
const value = def("value");
const autoscaler = local("Autoscaler");
const params_ = local("params");

console.log(defineTrait({
	name: "hpa",
	helpers: {
		// The replica bounds and scale target every HorizontalPodAutoscaler trait takes.
		[scaleParams]: all(paramsSchema, {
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
		[scaleSpec]: cue(String.raw`{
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
		// A metric target: a percentage of the request, or a direct value.
		[target]: {
			[type]: enumType("Utilization", "AverageValue"),
			[value]: cue("_"),
			type: type,
			[If(eq(type, "Utilization"))]: {
				averageUtilization: value,
			},
			[If(eq(type, "AverageValue"))]: {
				averageValue: value,
			},
		},
		[Let("Autoscaler")]: all(traitSchema, {
			appliesTo: [
				"deployments.apps",
				"statefulsets.apps",
			],
			params: scaleParams,
		}),
	},
	with: [autoscaler],
	description: "Configure k8s HPA for Deployment or Statefulsets",
	podDisruptive: false,
	params: decl({
		"cpu": t.cue(String.raw`{
	// +usage=Specify resource metrics in terms of percentage("Utilization") or direct value("AverageValue")
	type: *"Utilization" | "AverageValue"
	// +usage=Specify the value of CPU utilization or averageValue
	value: *50 | int
}`),
		"mem": t.cue(String.raw`{
	// +usage=Specify resource metrics in terms of percentage("Utilization") or direct value("AverageValue")
	type: *"Utilization" | "AverageValue"
	// +usage=Specify  the value of MEM utilization or averageValue
	value: *50 | int
}`).optional(),
		"podCustomMetrics": t.cue(String.raw`[...{
	// +usage=Specify name of custom metrics
	name: string
	// +usage=Specify target value of custom metrics
	value: string
}]`).describe("Specify custom metrics of pod type").optional(),
	}),
	outputs: {
		hpa: {
			resource: {
				apiVersion: cue("[if context.clusterVersion.minor \u003c 23 {\"autoscaling/v2beta2\"}, \"autoscaling/v2\"][0]"),
				kind: "HorizontalPodAutoscaler",
				metadata: {
					name: ctx.name,
				},
				spec: all(all(scaleSpec, {
					[params]: params_,
				}), {
					metrics: cue(String.raw`[
	{
		type: "Resource"
		resource: {
			name: "cpu"
			target: #Target & {#type: params.cpu.value.type, #value: params.cpu.value.value}
		}
	},
	if params.mem.value != _|_ {
		{
			type: "Resource"
			resource: {
				name: "memory"
				target: #Target & {#type: params.mem.value.type, #value: params.mem.value.value}
			}
		}
	},
	if params.podCustomMetrics.value != _|_ for m in params.podCustomMetrics.value {
		type: "Pods"
		pods: {
			metric: name: m.name
			target: {
				type:         "AverageValue"
				averageValue: m.value
			}
		}
	},
]`),
				}),
			},
		},
	},
}));
