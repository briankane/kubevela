// topologyspreadconstraints, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, Let, listType, local, ne, not, optional, or, paramRefs, rawParam, stringType, t, traitSchema } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const labelSelector = def("LabelSelector");
const podTrait = local("PodTrait");

console.log(defineTrait({
	name: "topologyspreadconstraints",
	helpers: {
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		[Let("PodTrait")]: all(traitSchema, {
			podDisruptive: true,
			appliesTo: listType(stringType).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		[labelSelector]: {
			[optional("matchLabels")]: cue(String.raw`{
	[string]: string
}`),
			[optional("matchExpressions")]: cue(String.raw`[...{
	key:      string
	operator: *"In" | "NotIn" | "Exists" | "DoesNotExist"
	values?: [...string]
}]`),
		},
	},
	with: [podTrait],
	description: "Add topology spread constraints hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params: decl({
		"constraints": t.cue(String.raw`[...{
	// +usage=Describe the degree to which Pods may be unevenly distributed
	maxSkew: int
	// +usage=Specify the key of node labels
	topologyKey: string
	// +usage=Indicate how to deal with a Pod if it doesn't satisfy the spread constraint
	whenUnsatisfiable: *"DoNotSchedule" | "ScheduleAnyway"
	// +usage=labelSelector to find matching Pods
	labelSelector: #LabelSelector
	// +usage=Indicate a minimum number of eligible domains
	minDomains?: int
	// +usage=A list of pod label keys to select the pods over which spreading will be calculated
	matchLabelKeys?: [...string]
	// +usage=Indicate how we will treat Pod's nodeAffinity/nodeSelector when calculating pod topology spread skew
	nodeAffinityPolicy?: *"Honor" | "Ignore"
	// +usage=Indicate how we will treat node taints when calculating pod topology spread skew
	nodeTaintsPolicy?: *"Honor" | "Ignore"
}]`),
	}),
	patch: {
		spec: {
			template: {
				spec: {
					topologySpreadConstraints: cue(String.raw`[for v in params.constraints.value {
	maxSkew:           v.maxSkew
	topologyKey:       v.topologyKey
	whenUnsatisfiable: v.whenUnsatisfiable
	labelSelector:     v.labelSelector
	for k in ["nodeAffinityPolicy", "nodeTaintsPolicy", "minDomains", "matchLabelKeys"] if v[k] != _|_ {(k): v[k]}
}]`),
				},
			},
		},
	},
}));
