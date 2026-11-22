"""affinity, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt, string
from vela_definitions.define import (Doc, If, Let, all_of, and_, any_type, at, context, decl, def_, embed, enum_type,
                                     eq, field, int_type, key, list_for, list_type, local, map_type, ne, not_, obj_for,
                                     obj_for_kv, object_type, one_of, only_if, optional, or_, param_of, param_refs,
                                     patch_strategy, string_type, usage)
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
name_ = local("name")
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
			"skip": or_(eq(type, "raw"), and_(eq(type, "k8s-objects"), or_(strings.has_suffix(name_, "-ns"), strings.has_suffix(name_, "-namespace")))),
		},
		# The pod affinity rules in Kubernetes' spelling.
		podAffinity: {
			rules: podAffinityRules,
			If(rules.required.is_set()): {
				"requiredDuringSchedulingIgnoredDuringExecution": [
					list_for(rules.required, lambda k: {
							embed(): obj_for([
								"labelSelector",
								"namespace",
								"namespaces",
							], lambda f: only_if(at(k, f).is_set(), {
									key(f): at(k, f),
								})),
							"topologyKey": k.topologyKey,
							If(k.namespaceSelector.is_set()): {
								"namespaceSelector": k.namespaceSelector,
							},
						}),
				],
			},
			If(rules.preferred.is_set()): {
				"preferredDuringSchedulingIgnoredDuringExecution": [
					list_for(rules.preferred, lambda k: {
							"weight": k.weight,
							"podAffinityTerm": k.podAffinityTerm,
						}),
				],
			},
		},
	},
	more={
		# The parameters the author set, which pass to the pod spec as they are.
		Let("given"): {
			embed(): obj_for_kv(params, lambda k, p_: only_if(p_.value.is_set(), {
					key(k): p_.value,
				})),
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
			embed(): obj_for(passed, lambda k: only_if(at(given, k).is_set(), {
					key(k): at(given, k),
				})),
			If(not_(given.affinity.is_set())): {
				If(given.podAffinity.is_set()): {
					"affinity": {
						"podAffinity": all_of(podAffinity, {
							rules: given.podAffinity,
						}),
					},
				},
				If(given.podAntiAffinity.is_set()): {
					"affinity": {
						"podAntiAffinity": all_of(podAffinity, {
							rules: given.podAntiAffinity,
						}),
					},
				},
				If(given.nodeAffinity.is_set()): {
					"affinity": {
						"nodeAffinity": {
							If(given.nodeAffinity.required.is_set()): {
								"requiredDuringSchedulingIgnoredDuringExecution": {
									"nodeSelectorTerms": [
										list_for(given.nodeAffinity.required.nodeSelectorTerms, lambda k: {
												embed(): obj_for([
													"matchExpressions",
													"matchFields",
												], lambda f: only_if(at(k, f).is_set(), {
														key(f): at(k, f),
													})),
											}),
									],
								},
							},
							If(given.nodeAffinity.preferred.is_set()): {
								"preferredDuringSchedulingIgnoredDuringExecution": [
									list_for(given.nodeAffinity.preferred, lambda k: {
											"weight": k.weight,
											"preference": k.preference,
										}),
								],
							},
						},
					},
				},
			},
			If(given.tolerations.is_set()): {
				"tolerations": [
					list_for(given.tolerations, lambda k: {
							embed(): obj_for([
								"key",
								"effect",
								"value",
								"tolerationSeconds",
							], lambda f: only_if(at(k, f).is_set(), {
									key(f): at(k, f),
								})),
							If(k.operator.is_set()): {
								"operator": fmt("{}", k.operator),
							},
							If(not_(k.operator.is_set())): {
								"operator": "equal",
							},
						}),
				],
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
			embed(): obj_for_kv(spec, lambda k, v: only_if(not_(list_.contains(schedKeys, k)), {
					key(k): v,
				})),
			embed(): podSpec,
		},
		# For Application outputs (type: addon / type: module):
		# 1) upsert this affinity trait onto each non-skipped component so child
		#    workloads (webservice, helmchart, nested module, …) honor it;
		# 2) overlay PodSpec fields onto any k8s-objects that already embed a
		#    pod template (module aux controllers).
		Let("scheduleAppComponents"): {
			"components": any_type,
			"out": [
				list_for(components, lambda c: {
						If(field(all_of(skipScheduling, {
							"name": c.name,
							"type": c.type,
						}), "skip")): {
							embed(): c,
						},
						If(not_(field(all_of(skipScheduling, {
							"name": c.name,
							"type": c.type,
						}), "skip"))): {
							embed(): {
								embed(): obj_for_kv(c, lambda k, v: only_if(and_(ne(k, "traits"), ne(k, "properties")), {
										key(k): v,
									})),
								If(c.properties.is_set()): {
									"properties": {
										embed(): obj_for_kv(c.properties, lambda k, v: only_if(ne(k, "objects"), {
												key(k): v,
											})),
										If(c.properties.objects.is_set()): {
											"objects": [
												list_for(c.properties.objects, lambda o: {
														If(and_(and_(o.spec.is_set(), o.spec.template.is_set()), o.spec.template.spec.is_set())): {
															embed(): {
																embed(): obj_for_kv(o, lambda k, v: only_if(ne(k, "spec"), {
																		key(k): v,
																	})),
																"spec": {
																	embed(): obj_for_kv(o.spec, lambda k, v: only_if(ne(k, "template"), {
																			key(k): v,
																		})),
																	"template": {
																		embed(): obj_for_kv(o.spec.template, lambda k, v: only_if(ne(k, "spec"), {
																				key(k): v,
																			})),
																		"spec": all_of(scheduled, {
																			spec: o.spec.template.spec,
																		}),
																	},
																},
															},
														},
														If(and_(and_(and_(and_(o.spec.is_set(), o.spec.jobTemplate.is_set()), o.spec.jobTemplate.spec.is_set()), o.spec.jobTemplate.spec.template.is_set()), o.spec.jobTemplate.spec.template.spec.is_set())): {
															embed(): {
																embed(): obj_for_kv(o, lambda k, v: only_if(ne(k, "spec"), {
																		key(k): v,
																	})),
																"spec": {
																	embed(): obj_for_kv(o.spec, lambda k, v: only_if(ne(k, "jobTemplate"), {
																			key(k): v,
																		})),
																	"jobTemplate": {
																		embed(): obj_for_kv(o.spec.jobTemplate, lambda k, v: only_if(ne(k, "spec"), {
																				key(k): v,
																			})),
																		"spec": {
																			embed(): obj_for_kv(o.spec.jobTemplate.spec, lambda k, v: only_if(ne(k, "template"), {
																					key(k): v,
																				})),
																			"template": {
																				embed(): obj_for_kv(o.spec.jobTemplate.spec.template, lambda k, v: only_if(ne(k, "spec"), {
																						key(k): v,
																					})),
																				"spec": all_of(scheduled, {
																					spec: o.spec.jobTemplate.spec.template.spec,
																				}),
																			},
																		},
																	},
																},
															},
														},
														If(and_(or_(or_(not_(o.spec.is_set()), not_(o.spec.template.is_set())), not_(o.spec.template.spec.is_set())), or_(or_(or_(or_(not_(o.spec.is_set()), not_(o.spec.jobTemplate.is_set())), not_(o.spec.jobTemplate.spec.is_set())), not_(o.spec.jobTemplate.spec.template.is_set())), not_(o.spec.jobTemplate.spec.template.spec.is_set())))): {
															embed(): o,
														},
													}),
											],
										},
									},
								},
								"traits": list_.concat([
									[
										only_if(c.traits.is_set(), list_for(c.traits, lambda t_: only_if(and_(ne(t_.type, "affinity"), ne(t_.type, "scheduling")), t_))),
									],
									[
										{
											"type": "affinity",
											"properties": given,
										},
									],
								]),
							},
						},
					}),
			],
		},
		Doc("patch"): patch_strategy("jsonMergePatch"),
		Doc("patchOutputs"): patch_strategy("jsonMergePatch"),
	},
	description="Universal pod scheduling trait (nodeSelector, affinity, tolerations, …). Patches workloads with spec.template, helmchart chart resources, and when the component output is an Application (type: addon / type: module) upserts itself onto that Application's components and overlays auxiliary controller Deployments. Trait fields overlay any values already present.",
	labels={
		"ui-hidden": "true",
	},
	podDisruptive=True,
	# "*" so helmchart, type: addon, and type: module (Application primary) can carry the trait.
	appliesTo=[
		"*",
	],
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
	optional("operator"): one_of("Exists").default("equal"),
	optional("value"): string_type,
	optional("effect"): enum_type("NoSchedule", "PreferNoSchedule", "NoExecute"),
	Doc(optional("tolerationSeconds")): usage("Specify the period of time the toleration"),
	optional("tolerationSeconds"): int_type,
})).describe("Standard Kubernetes tolerations; overlays any existing tolerations").optional(),
		"schedulerName": string().describe("Name of the scheduler to use").optional(),
		"priorityClassName": string().describe("PriorityClass name for the pod").optional(),
		"topologySpreadConstraints": param_of(list_type({
	Doc("maxSkew"): "Kubernetes rejects maxSkew \u003c 1",
	"maxSkew": int_type.min(1),
	"topologyKey": string_type,
	"whenUnsatisfiable": one_of("ScheduleAnyway").default("DoNotSchedule"),
	optional("labelSelector"): labelSelector,
	Doc(optional("minDomains")): "Kubernetes rejects minDomains \u003c 1; only meaningful with DoNotSchedule",
	optional("minDomains"): int_type.min(1),
	optional("matchLabelKeys"): list_type(string_type),
	optional("nodeAffinityPolicy"): one_of("Ignore").default("Honor"),
	optional("nodeTaintsPolicy"): one_of("Ignore").default("Honor"),
})).describe("Standard Kubernetes topologySpreadConstraints; overlays any existing constraints").optional(),
	}),
	# Trait fields overlay chart values / prior specs (author intent wins).
	patch={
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
				"components": field(all_of(scheduleAppComponents, {
					"components": ctx.output.spec.components,
				}), "out"),
			},
		},
	},
	# Overlay the same fields onto every auxiliary that has a pod template
	# (helmchart chart resources, CronJobs) and onto Application auxiliaries (rare).
	# Named keys must match context.outputs.
	patchOutputs={
		embed(): obj_for_kv(ctx.outputs, lambda name, o: {
				If(and_(o.spec.is_set(), o.spec.template.is_set())): {
					key(name): {
						"spec": {
							"template": {
								"spec": podSpec,
							},
						},
					},
				},
				If(and_(and_(and_(o.spec.is_set(), o.spec.jobTemplate.is_set()), o.spec.jobTemplate.spec.is_set()), o.spec.jobTemplate.spec.template.is_set())): {
					key(name): {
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
				If(and_(and_(eq(o.kind, "Application"), o.spec.is_set()), o.spec.components.is_set())): {
					key(name): {
						"spec": {
							"components": field(all_of(scheduleAppComponents, {
								"components": o.spec.components,
							}), "out"),
						},
					},
				},
			}),
	},
))
