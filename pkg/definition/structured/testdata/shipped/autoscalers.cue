import "vela/definition"

// The replica bounds and scale target every HorizontalPodAutoscaler trait takes.
#ScaleParams: definition.#Params & {
	min: {type: int, default: 1, description: "Specify the minimal number of replicas to which the autoscaler can scale down"}
	max: {type: int, default: 10, description: "Specify the maximum number of of replicas to which the autoscaler can scale up"}
	targetAPIVersion: {type: string, default: "apps/v1", description: "Specify the apiVersion of scale target"}
	targetKind: {type: string, default: "Deployment", description: "Specify the kind of scale target"}
}

// The spec fields of a HorizontalPodAutoscaler set from #ScaleParams.
#ScaleSpec: {
	#params: _
	scaleTargetRef: {
		apiVersion: #params.targetAPIVersion.value
		kind:       #params.targetKind.value
		name:       context.name
	}
	minReplicas: #params.min.value
	maxReplicas: #params.max.value
	...
}

// A metric target: a percentage of the request, or a direct value.
#Target: {
	#type:  "Utilization" | "AverageValue"
	#value: _
	type:   #type
	if #type == "Utilization" {averageUtilization: #value}
	if #type == "AverageValue" {averageValue: #value}
}

let Autoscaler = definition.#Trait & {
	appliesTo: ["deployments.apps", "statefulsets.apps"]
	params: #ScaleParams
}

cpuscaler: Autoscaler & {
	description: "Automatically scale the component based on CPU usage."
	params: cpuUtil: {type: int, default: 50, description: "Specify the average CPU utilization, for example, 50 means the CPU usage is 50%"}
	outputs: cpuscaler: resource: {
		apiVersion: "autoscaling/v1"
		kind:       "HorizontalPodAutoscaler"
		metadata: name: context.name
		spec: #ScaleSpec & {#params: params}
		spec: targetCPUUtilizationPercentage: params.cpuUtil.value
	}
}

hpa: Autoscaler & {
	description:   "Configure k8s HPA for Deployment or Statefulsets"
	podDisruptive: false
	params: {
		cpu: {
			required: true
			type: {
				// +usage=Specify resource metrics in terms of percentage("Utilization") or direct value("AverageValue")
				type: *"Utilization" | "AverageValue"
				// +usage=Specify the value of CPU utilization or averageValue
				value: *50 | int
			}
		}
		mem: type: {
			// +usage=Specify resource metrics in terms of percentage("Utilization") or direct value("AverageValue")
			type: *"Utilization" | "AverageValue"
			// +usage=Specify  the value of MEM utilization or averageValue
			value: *50 | int
		}
		podCustomMetrics: {
			description: "Specify custom metrics of pod type"
			type: [...{
				// +usage=Specify name of custom metrics
				name: string
				// +usage=Specify target value of custom metrics
				value: string
			}]
		}
	}
	outputs: hpa: resource: {
		apiVersion: [if context.clusterVersion.minor < 23 {"autoscaling/v2beta2"}, "autoscaling/v2"][0]
		kind: "HorizontalPodAutoscaler"
		metadata: name: context.name
		spec: #ScaleSpec & {#params: params}
		spec: metrics: [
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
		]
	}
}
