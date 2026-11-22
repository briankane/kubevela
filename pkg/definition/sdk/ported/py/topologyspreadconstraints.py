"""topologyspreadconstraints, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.define import (Doc, Let, all_of, at, context, decl, def_, embed, int_type, key, list_for,
                                     list_type, local, map_type, obj_for, one_of, only_if, optional, param_of,
                                     param_refs, string_type, trait_schema, usage)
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
	Doc("maxSkew"): usage("Describe the degree to which Pods may be unevenly distributed"),
	"maxSkew": int_type,
	Doc("topologyKey"): usage("Specify the key of node labels"),
	"topologyKey": string_type,
	Doc("whenUnsatisfiable"): usage("Indicate how to deal with a Pod if it doesn't satisfy the spread constraint"),
	"whenUnsatisfiable": one_of("ScheduleAnyway").default("DoNotSchedule"),
	Doc("labelSelector"): usage("labelSelector to find matching Pods"),
	"labelSelector": labelSelector,
	Doc(optional("minDomains")): usage("Indicate a minimum number of eligible domains"),
	optional("minDomains"): int_type,
	Doc(optional("matchLabelKeys")): usage("A list of pod label keys to select the pods over which spreading will be calculated"),
	optional("matchLabelKeys"): list_type(string_type),
	Doc(optional("nodeAffinityPolicy")): usage("Indicate how we will treat Pod's nodeAffinity/nodeSelector when calculating pod topology spread skew"),
	optional("nodeAffinityPolicy"): one_of("Ignore").default("Honor"),
	Doc(optional("nodeTaintsPolicy")): usage("Indicate how we will treat node taints when calculating pod topology spread skew"),
	optional("nodeTaintsPolicy"): one_of("Ignore").default("Honor"),
})),
	}),
	patch={
		"spec": {
			"template": {
				"spec": {
					"topologySpreadConstraints": [
						list_for(p.constraints, lambda v: {
								"maxSkew": v.maxSkew,
								"topologyKey": v.topologyKey,
								"whenUnsatisfiable": v.whenUnsatisfiable,
								"labelSelector": v.labelSelector,
								embed(): obj_for([
									"nodeAffinityPolicy",
									"nodeTaintsPolicy",
									"minDomains",
									"matchLabelKeys",
								], lambda k: only_if(at(v, k).is_set(), {
										key(k): at(v, k),
									})),
							}),
					],
				},
			},
		},
	},
))
