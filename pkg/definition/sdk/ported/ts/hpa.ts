// hpa, generated from its CUE by structured.GenerateSDK.
import { all, and, anyType, call, Clause, context, cue, decl, def, Doc, each, enumType, eq, firstOf, For, If, intType, Let, listType, local, lt, ne, not, oneOf, or, paramOf, paramRefs, paramsSchema, rawParam, stringType, t, traitSchema, usage } from "../../ts/typed";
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
const m = local("m");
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
			[value]: anyType,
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
		"cpu": paramOf({
	[Doc("type")]: usage("Specify resource metrics in terms of percentage(\"Utilization\") or direct value(\"AverageValue\")"),
	type: oneOf("AverageValue").default("Utilization"),
	[Doc("value")]: usage("Specify the value of CPU utilization or averageValue"),
	value: intType.default(50),
}),
		"mem": paramOf({
	[Doc("type")]: usage("Specify resource metrics in terms of percentage(\"Utilization\") or direct value(\"AverageValue\")"),
	type: oneOf("AverageValue").default("Utilization"),
	[Doc("value")]: usage("Specify  the value of MEM utilization or averageValue"),
	value: intType.default(50),
}).optional(),
		"podCustomMetrics": paramOf(listType({
	[Doc("name")]: usage("Specify name of custom metrics"),
	name: stringType,
	[Doc("value")]: usage("Specify target value of custom metrics"),
	value: stringType,
})).describe("Specify custom metrics of pod type").optional(),
	}),
	outputs: {
		hpa: {
			resource: {
				apiVersion: firstOf(each(If(lt(ctx.clusterVersion.minor, 23)), "autoscaling/v2beta2"), "autoscaling/v2"),
				kind: "HorizontalPodAutoscaler",
				metadata: {
					name: ctx.name,
				},
				spec: all(all(scaleSpec, {
					[params]: params_,
				}), {
					metrics: [
						{
							type: "Resource",
							resource: {
								name: "cpu",
								target: all(target, {
									[type]: p.cpu.type,
									[value]: p.cpu.value,
								}),
							},
						},
						each(If(p.mem.isSet()), {
							type: "Resource",
							resource: {
								name: "memory",
								target: all(target, {
									[type]: p.mem.type,
									[value]: p.mem.value,
								}),
							},
						}),
						each(Clause("if params.podCustomMetrics.value != _|_ for m in params.podCustomMetrics.value"), {
							type: "Pods",
							pods: {
								metric: {
									name: m.name,
								},
								target: {
									type: "AverageValue",
									averageValue: m.value,
								},
							},
						}),
					],
				}),
			},
		},
	},
}));
