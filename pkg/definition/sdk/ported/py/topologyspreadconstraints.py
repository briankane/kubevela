"""topologyspreadconstraints, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.define import (Let, at, context, decl, def_, int_type, key, list_for, list_type, local, map_type,
                                     marked, obj_for, one_of, only_if, optional, param_of, param_refs, spread,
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
		Let("PodTrait"): trait_schema.with_({
			"podDisruptive": True,
			"appliesTo": list_type(string_type).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		labelSelector: {
			optional("matchLabels"): map_type(string_type),
			optional("matchExpressions"): list_type({
				"key": string_type,
				"operator": one_of("NotIn", "Exists", "DoesNotExist").default("In"),
				optional("values"): list_type(string_type),
			}),
		},
	},
	with_=[podTrait],
	description="Add topology spread constraints hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params=decl({
		"constraints": param_of(list_type({
	"maxSkew": marked(int_type).usage("Describe the degree to which Pods may be unevenly distributed"),
	"topologyKey": marked(string_type).usage("Specify the key of node labels"),
	"whenUnsatisfiable": marked(one_of("ScheduleAnyway").default("DoNotSchedule")).usage("Indicate how to deal with a Pod if it doesn't satisfy the spread constraint"),
	"labelSelector": marked(labelSelector).usage("labelSelector to find matching Pods"),
	optional("minDomains"): marked(int_type).usage("Indicate a minimum number of eligible domains"),
	optional("matchLabelKeys"): marked(list_type(string_type)).usage("A list of pod label keys to select the pods over which spreading will be calculated"),
	optional("nodeAffinityPolicy"): marked(one_of("Ignore").default("Honor")).usage("Indicate how we will treat Pod's nodeAffinity/nodeSelector when calculating pod topology spread skew"),
	optional("nodeTaintsPolicy"): marked(one_of("Ignore").default("Honor")).usage("Indicate how we will treat node taints when calculating pod topology spread skew"),
})),
	}),
	patch={
		"spec": {
			"template": {
				"spec": {
					"topologySpreadConstraints": list_for(p.constraints, lambda constraint: {
							"maxSkew": constraint.maxSkew,
							"topologyKey": constraint.topologyKey,
							"whenUnsatisfiable": constraint.whenUnsatisfiable,
							"labelSelector": constraint.labelSelector,
							**spread(obj_for([
								"nodeAffinityPolicy",
								"nodeTaintsPolicy",
								"minDomains",
								"matchLabelKeys",
							], lambda item: only_if(at(constraint, item).is_set(), {
									key(item): at(constraint, item),
								}))),
						}),
				},
			},
		},
	},
))
