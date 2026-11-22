"""topologyspreadconstraints, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, def_,
                                     each, eq, list_type, local, ne, not_, optional, or_, param_refs, raw_param,
                                     string_type, trait_schema)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()
labelSelector = def_("LabelSelector")
podTrait = local("PodTrait")

print(define_trait(
	"topologyspreadconstraints",
	helpers={
		# A trait patching the pod template of the common pod-owning workloads, which
		# restarts their pods.
		Let("PodTrait"): all_of(trait_schema, {
			"podDisruptive": True,
			"appliesTo": list_type(string_type).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		labelSelector: {
			optional("matchLabels"): cue(r'''{
	[string]: string
}'''),
			optional("matchExpressions"): cue(r'''[...{
	key:      string
	operator: *"In" | "NotIn" | "Exists" | "DoesNotExist"
	values?: [...string]
}]'''),
		},
	},
	with_=[podTrait],
	description="Add topology spread constraints hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params=decl({
		"constraints": cue_type(r'''[...{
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
}]'''),
	}),
	patch={
		"spec": {
			"template": {
				"spec": {
					"topologySpreadConstraints": cue(r'''[for v in params.constraints.value {
	maxSkew:           v.maxSkew
	topologyKey:       v.topologyKey
	whenUnsatisfiable: v.whenUnsatisfiable
	labelSelector:     v.labelSelector
	for k in ["nodeAffinityPolicy", "nodeTaintsPolicy", "minDomains", "matchLabelKeys"] if v[k] != _|_ {(k): v[k]}
}]'''),
				},
			},
		},
	},
))
