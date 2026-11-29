"""affinity, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt, string
from vela_definitions.define import (If, Let, and_, any_type, at, context, decl, def_, enum_type, eq, field, int_type,
                                     key, list_for, list_type, local, map_type, marked, ne, not_, obj_for, obj_for_kv,
                                     object_type, one_of, only_if, optional, or_, param_of, param_refs, spread,
                                     string_type)
from vela_definitions.roles import define_trait
from vela_definitions.stdlib import list_, strings

p = param_refs()
ctx = context()
affinityRules = def_("AffinityRules")
labelSelector = def_("LabelSelector")
nodeSelectorReq = def_("NodeSelectorReq")
nodeSelectorTerm = def_("NodeSelectorTerm")
podAffinity = def_("PodAffinity")
podAffinityRules = def_("PodAffinityRules")
podAffinityTerm = def_("PodAffinityTerm")
skipScheduling = def_("SkipScheduling")
rules = def_("rules")
spec = def_("spec")
components = local("components")
given = local("given")
name = local("name")
params = local("params")
passed = local("passed")
podSpec = local("podSpec")
schedKeys = local("schedKeys")
scheduleAppComponents = local("scheduleAppComponents")
scheduled = local("scheduled")
type = local("type")

print(define_trait(
	"affinity",
	helpers={
		labelSelector: {
			optional("matchLabels"): map_type(string_type),
			optional("matchExpressions"): list_type({
				"key": string_type,
				"operator": one_of("NotIn", "Exists", "DoesNotExist").default("In"),
				optional("values"): list_type(string_type),
			}),
		},
		podAffinityTerm: {
			optional("labelSelector"): labelSelector,
			optional("namespace"): string_type,
			optional("namespaces"): list_type(string_type),
			"topologyKey": string_type,
			optional("namespaceSelector"): labelSelector,
		},
		# Pod affinity or anti-affinity rules, as the trait takes them.
		podAffinityRules: {
			optional("required"): list_type(podAffinityTerm),
			optional("preferred"): list_type({
				"weight": int_type.min(1).max(100),
				"podAffinityTerm": podAffinityTerm,
			}),
		},
		nodeSelectorReq: {
			"key": string_type,
			"operator": one_of("NotIn", "Exists", "DoesNotExist", "Gt", "Lt").default("In"),
			optional("values"): list_type(string_type),
		},
		nodeSelectorTerm: {
			optional("matchExpressions"): list_type(nodeSelectorReq),
			optional("matchFields"): list_type(nodeSelectorReq),
		},
		# Named type so SDK gen-api emits AffinityRules, not Affinity (which would clash with the Affinity() constructor).
		affinityRules: {
			optional("nodeAffinity"): object_type,
			optional("podAffinity"): object_type,
			optional("podAntiAffinity"): object_type,
		},
		# Namespace helpers are k8s-objects named *-ns / *-namespace (addon
		# convention). A webservice named backend-ns is not skipped. raw is skipped.
		skipScheduling: {
			"name": string_type,
			"type": string_type,
			"skip": or_(eq(type, "raw"), and_(eq(type, "k8s-objects"), or_(strings.has_suffix(name, "-ns"), strings.has_suffix(name, "-namespace")))),
		},
		# The pod affinity rules in Kubernetes' spelling.
		podAffinity: {
			rules: podAffinityRules,
			If(rules.required.is_set()): {
				"requiredDuringSchedulingIgnoredDuringExecution": list_for(rules.required, lambda required2: {
						**spread(obj_for([
							"labelSelector",
							"namespace",
							"namespaces",
						], lambda item: only_if(at(required2, item).is_set(), {
								key(item): at(required2, item),
							}))),
						"topologyKey": required2.topologyKey,
						If(required2.namespaceSelector.is_set()): {
							"namespaceSelector": required2.namespaceSelector,
						},
					}),
			},
			If(rules.preferred.is_set()): {
				"preferredDuringSchedulingIgnoredDuringExecution": list_for(rules.preferred, lambda preferred2: {
						"weight": preferred2.weight,
						"podAffinityTerm": preferred2.podAffinityTerm,
					}),
			},
		},
	},
	more={
		# The parameters the author set, which pass to the pod spec as they are.
		Let("given"): {
			**spread(obj_for_kv(params, lambda key_, param: only_if(param.value.is_set(), {
					key(key_): param.value,
				}))),
		},
		Let("passed"): [
			"nodeSelector",
			"affinity",
			"schedulerName",
			"priorityClassName",
			"topologySpreadConstraints",
		],
		# Shared PodSpec scheduling fields. Applied to the primary workload via patch
		# and to every auxiliary with a pod template via patchOutputs (helmchart
		# helm-resource-N, etc.). Trait fields overlay chart values / prior specs.
		Let("podSpec"): {
			**spread(obj_for(passed, lambda passed2: only_if(at(given, passed2).is_set(), {
					key(passed2): at(given, passed2),
				}))),
			If(given.affinity.is_unset()): {
				If(given.podAffinity.is_set()): {
					"affinity": {
						"podAffinity": podAffinity.with_({
							rules: given.podAffinity,
						}),
					},
				},
				If(given.podAntiAffinity.is_set()): {
					"affinity": {
						"podAntiAffinity": podAffinity.with_({
							rules: given.podAntiAffinity,
						}),
					},
				},
				If(given.nodeAffinity.is_set()): {
					"affinity": {
						"nodeAffinity": {
							If(given.nodeAffinity.required.is_set()): {
								"requiredDuringSchedulingIgnoredDuringExecution": {
									"nodeSelectorTerms": list_for(given.nodeAffinity.required.nodeSelectorTerms, lambda nodeSelectorTerm2: {
											**spread(obj_for([
												"matchExpressions",
												"matchFields",
											], lambda item: only_if(at(nodeSelectorTerm2, item).is_set(), {
													key(item): at(nodeSelectorTerm2, item),
												}))),
										}),
								},
							},
							If(given.nodeAffinity.preferred.is_set()): {
								"preferredDuringSchedulingIgnoredDuringExecution": list_for(given.nodeAffinity.preferred, lambda preferred2: {
										"weight": preferred2.weight,
										"preference": preferred2.preference,
									}),
							},
						},
					},
				},
			},
			If(given.tolerations.is_set()): {
				"tolerations": list_for(given.tolerations, lambda toleration: {
						**spread(obj_for([
							"key",
							"effect",
							"value",
							"tolerationSeconds",
						], lambda item: only_if(at(toleration, item).is_set(), {
								key(item): at(toleration, item),
							}))),
						If(toleration.operator.is_set()): {
							"operator": fmt("{}", toleration.operator),
						},
						If(toleration.operator.is_unset()): {
							"operator": "Equal",
						},
					}),
			},
		},
		# PodSpec scheduling keys the trait may overlay; dropped from an embedded
		# object before podSpec is applied so CUE does not conflict with prior values.
		Let("schedKeys"): [
			"nodeSelector",
			"affinity",
			"tolerations",
			"schedulerName",
			"priorityClassName",
			"topologySpreadConstraints",
		],
		# A pod spec with the scheduling keys replaced by the trait's.
		Let("scheduled"): {
			spec: object_type,
			**spread(obj_for_kv(spec, lambda key_, item: only_if(not_(list_.contains(schedKeys, key_)), {
					key(key_): item,
				}))),
			**spread(podSpec),
		},
		# For Application outputs (type: addon / type: crate):
		# 1) upsert this affinity trait onto each non-skipped component so child
		#    workloads (webservice, helmchart, nested crate, …) honor it;
		# 2) overlay PodSpec fields onto any k8s-objects that already embed a
		#    pod template (crate aux controllers).
		Let("scheduleAppComponents"): {
			"components": any_type,
			"out": list_for(components, lambda component: {
					If(field(skipScheduling.with_({
						"name": component.name,
						"type": component.type,
					}), "skip")): {
						**spread(component),
					},
					If(not_(field(skipScheduling.with_({
						"name": component.name,
						"type": component.type,
					}), "skip"))): {
						**spread({
							**spread(obj_for_kv(component, lambda key_, component2: only_if(and_(ne(key_, "traits"), ne(key_, "properties")), {
									key(key_): component2,
								}))),
							If(component.properties.is_set()): {
								"properties": {
									**spread(obj_for_kv(component.properties, lambda key_, property: only_if(ne(key_, "objects"), {
											key(key_): property,
										}))),
									If(component.properties.objects.is_set()): {
										"objects": list_for(component.properties.objects, lambda object: {
												If(and_(and_(object.spec.is_set(), object.spec.template.is_set()), object.spec.template.spec.is_set())): {
													**spread({
														**spread(obj_for_kv(object, lambda key_, object2: only_if(ne(key_, "spec"), {
																key(key_): object2,
															}))),
														"spec": {
															**spread(obj_for_kv(object.spec, lambda key_, item: only_if(ne(key_, "template"), {
																	key(key_): item,
																}))),
															"template": {
																**spread(obj_for_kv(object.spec.template, lambda key_, template2: only_if(ne(key_, "spec"), {
																		key(key_): template2,
																	}))),
																"spec": scheduled.with_({
																	spec: object.spec.template.spec,
																}),
															},
														},
													}),
												},
												If(and_(and_(and_(and_(object.spec.is_set(), object.spec.jobTemplate.is_set()), object.spec.jobTemplate.spec.is_set()), object.spec.jobTemplate.spec.template.is_set()), object.spec.jobTemplate.spec.template.spec.is_set())): {
													**spread({
														**spread(obj_for_kv(object, lambda key_, object2: only_if(ne(key_, "spec"), {
																key(key_): object2,
															}))),
														"spec": {
															**spread(obj_for_kv(object.spec, lambda key_, item: only_if(ne(key_, "jobTemplate"), {
																	key(key_): item,
																}))),
															"jobTemplate": {
																**spread(obj_for_kv(object.spec.jobTemplate, lambda key_, jobTemplate2: only_if(ne(key_, "spec"), {
																		key(key_): jobTemplate2,
																	}))),
																"spec": {
																	**spread(obj_for_kv(object.spec.jobTemplate.spec, lambda key_, item: only_if(ne(key_, "template"), {
																			key(key_): item,
																		}))),
																	"template": {
																		**spread(obj_for_kv(object.spec.jobTemplate.spec.template, lambda key_, template2: only_if(ne(key_, "spec"), {
																				key(key_): template2,
																			}))),
																		"spec": scheduled.with_({
																			spec: object.spec.jobTemplate.spec.template.spec,
																		}),
																	},
																},
															},
														},
													}),
												},
												If(and_(or_(or_(object.spec.is_unset(), object.spec.template.is_unset()), object.spec.template.spec.is_unset()), or_(or_(or_(or_(object.spec.is_unset(), object.spec.jobTemplate.is_unset()), object.spec.jobTemplate.spec.is_unset()), object.spec.jobTemplate.spec.template.is_unset()), object.spec.jobTemplate.spec.template.spec.is_unset()))): {
													**spread(object),
												},
											}),
									},
								},
							},
							"traits": list_.concat([
								[
									only_if(component.traits.is_set(), list_for(component.traits, lambda trait2: only_if(and_(ne(trait2.type, "affinity"), ne(trait2.type, "scheduling")), trait2))),
								],
								[
									{
										"type": "affinity",
										"properties": given,
									},
								],
							]),
						}),
					},
				}),
		},
	},
	description="Universal pod scheduling trait (nodeSelector, affinity, tolerations, …). Patches workloads with spec.template, helmchart chart resources, and when the component output is an Application (type: addon / type: crate) upserts itself onto that Application's components and overlays auxiliary controller Deployments. Trait fields overlay any values already present.",
	labels={
		"ui-hidden": "true",
	},
	params=decl({
		"nodeSelector": param_of(map_type(string_type)).describe("Standard Kubernetes nodeSelector; overlays any existing nodeSelector (e.g. from Helm values)").optional(),
		"affinity": param_of(affinityRules).describe("Raw Kubernetes affinity object. When set, used as-is and takes precedence over the wrapped podAffinity/podAntiAffinity/nodeAffinity fields below.").optional(),
		"podAffinity": param_of(podAffinityRules).describe("Specify the pod affinity scheduling rules (ignored when affinity is set)").optional(),
		"podAntiAffinity": param_of(podAffinityRules).describe("Specify the pod anti-affinity scheduling rules (ignored when affinity is set)").optional(),
		"nodeAffinity": param_of({
	optional("required"): {
		"nodeSelectorTerms": list_type(nodeSelectorTerm),
	},
	optional("preferred"): list_type({
		"weight": int_type.min(1).max(100),
		"preference": nodeSelectorTerm,
	}),
}).describe("Specify the node affinity scheduling rules (ignored when affinity is set)").optional(),
		"tolerations": param_of(list_type({
	optional("key"): string_type,
	optional("operator"): one_of("Exists").default("Equal"),
	optional("value"): string_type,
	optional("effect"): enum_type("NoSchedule", "PreferNoSchedule", "NoExecute"),
	optional("tolerationSeconds"): marked(int_type).usage("Specify the period of time the toleration"),
})).describe("Standard Kubernetes tolerations; overlays any existing tolerations").optional(),
		"schedulerName": string().describe("Name of the scheduler to use").optional(),
		"priorityClassName": string().describe("PriorityClass name for the pod").optional(),
		"topologySpreadConstraints": param_of(list_type({
	"maxSkew": marked(int_type.min(1)).comment("Kubernetes rejects maxSkew \u003c 1"),
	"topologyKey": string_type,
	"whenUnsatisfiable": one_of("ScheduleAnyway").default("DoNotSchedule"),
	optional("labelSelector"): labelSelector,
	optional("minDomains"): marked(int_type.min(1)).comment("Kubernetes rejects minDomains \u003c 1; only meaningful with DoNotSchedule"),
	optional("matchLabelKeys"): list_type(string_type),
	optional("nodeAffinityPolicy"): one_of("Ignore").default("Honor"),
	optional("nodeTaintsPolicy"): one_of("Ignore").default("Honor"),
})).describe("Standard Kubernetes topologySpreadConstraints; overlays any existing constraints").optional(),
	}),
	podDisruptive=True,
	# "*" so helmchart, type: addon, and type: crate (Application primary) can carry the trait.
	appliesTo=[
		"*",
	],
	# Trait fields overlay chart values / prior specs (author intent wins).
	patch=marked({
		If(and_(ctx.output.spec.is_set(), ctx.output.spec.template.is_set())): {
			"spec": {
				"template": {
					"spec": podSpec,
				},
			},
		},
		If(and_(and_(and_(ctx.output.spec.is_set(), ctx.output.spec.jobTemplate.is_set()), ctx.output.spec.jobTemplate.spec.is_set()), ctx.output.spec.jobTemplate.spec.template.is_set())): {
			"spec": {
				"jobTemplate": {
					"spec": {
						"template": {
							"spec": podSpec,
						},
					},
				},
			},
		},
		If(and_(and_(eq(ctx.output.kind, "Application"), ctx.output.spec.is_set()), ctx.output.spec.components.is_set())): {
			"spec": {
				"components": field(scheduleAppComponents.with_({
					"components": ctx.output.spec.components,
				}), "out"),
			},
		},
	}).patch_strategy("jsonMergePatch"),
	# Overlay the same fields onto every auxiliary that has a pod template
	# (helmchart chart resources, CronJobs) and onto Application auxiliaries (rare).
	# Named keys must match context.outputs.
	patchOutputs=marked({
		**spread(obj_for_kv(ctx.outputs, lambda key_, output2: {
				If(and_(output2.spec.is_set(), output2.spec.template.is_set())): {
					key(key_): {
						"spec": {
							"template": {
								"spec": podSpec,
							},
						},
					},
				},
				If(and_(and_(and_(output2.spec.is_set(), output2.spec.jobTemplate.is_set()), output2.spec.jobTemplate.spec.is_set()), output2.spec.jobTemplate.spec.template.is_set())): {
					key(key_): {
						"spec": {
							"jobTemplate": {
								"spec": {
									"template": {
										"spec": podSpec,
									},
								},
							},
						},
					},
				},
				If(and_(and_(eq(output2.kind, "Application"), output2.spec.is_set()), output2.spec.components.is_set())): {
					key(key_): {
						"spec": {
							"components": field(scheduleAppComponents.with_({
								"components": output2.spec.components,
							}), "out"),
						},
					},
				},
			})),
	}).patch_strategy("jsonMergePatch"),
))
