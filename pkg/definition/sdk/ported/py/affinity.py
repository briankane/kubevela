"""affinity, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, any_type, call, context, cue, decl,
                                     def_, each, enum_type, eq, int_type, list_type, local, map_type, ne, not_,
                                     object_type, one_of, optional, or_, param_of, param_refs, patch_strategy,
                                     raw_param, string_type, usage)
from vela_definitions.roles import define_trait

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
k = local("k")
podSpec = local("podSpec")
type = local("type")

print(define_trait(
	"affinity",
	imports=["list", "strings"],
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
			"skip": or_(eq(type, "raw"), and_(eq(type, "k8s-objects"), or_(cue("strings.HasSuffix(name, \"-ns\")"), cue("strings.HasSuffix(name, \"-namespace\")")))),
		},
		# The pod affinity rules in Kubernetes' spelling.
		podAffinity: {
			rules: podAffinityRules,
			If(rules.required.is_set()): {
				"requiredDuringSchedulingIgnoredDuringExecution": cue(r'''[for k in #rules.required {
	for f in ["labelSelector", "namespace", "namespaces"] if k[f] != _|_ {(f): k[f]}
	topologyKey: k.topologyKey
	if k.namespaceSelector != _|_ {
		namespaceSelector: k.namespaceSelector
	}
}]'''),
			},
			If(rules.preferred.is_set()): {
				"preferredDuringSchedulingIgnoredDuringExecution": [
					each(For("k", rules.preferred), {
						"weight": k.weight,
						"podAffinityTerm": k.podAffinityTerm,
					}),
				],
			},
		},
	},
	more={
		# The parameters the author set, which pass to the pod spec as they are.
		Let("given"): cue("{for k, p in params if p.value != _|_ {(k): p.value}}"),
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
		Let("podSpec"): cue(r'''{
	for k in passed if given[k] != _|_ {(k): given[k]}
	if given.affinity == _|_ {
		if given.podAffinity != _|_ {
			affinity: podAffinity: #PodAffinity & {#rules: given.podAffinity}
		}
		if given.podAntiAffinity != _|_ {
			affinity: podAntiAffinity: #PodAffinity & {#rules: given.podAntiAffinity}
		}
		if given.nodeAffinity != _|_ {
			affinity: nodeAffinity: {
				if given.nodeAffinity.required != _|_ {
					requiredDuringSchedulingIgnoredDuringExecution: nodeSelectorTerms: [
						for k in given.nodeAffinity.required.nodeSelectorTerms {
							for f in ["matchExpressions", "matchFields"] if k[f] != _|_ {(f): k[f]}
						}]
				}
				if given.nodeAffinity.preferred != _|_ {
					preferredDuringSchedulingIgnoredDuringExecution: [
						for k in given.nodeAffinity.preferred {
							weight:     k.weight
							preference: k.preference
						}]
				}
			}
		}
	}
	if given.tolerations != _|_ {
		tolerations: [for k in given.tolerations {
			for f in ["key", "effect", "value", "tolerationSeconds"] if k[f] != _|_ {(f): k[f]}
			if k.operator != _|_ {
				operator: "\(k.operator)"
			}
			if k.operator == _|_ {
				operator: "equal"
			}
		}]
	}
}'''),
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
		Let("scheduled"): cue(r'''{
	#spec: {...}
	for k, v in #spec if !list.Contains(schedKeys, k) {(k): v}
	podSpec
}'''),
		# For Application outputs (type: addon / type: module):
		# 1) upsert this affinity trait onto each non-skipped component so child
		#    workloads (webservice, helmchart, nested module, …) honor it;
		# 2) overlay PodSpec fields onto any k8s-objects that already embed a
		#    pod template (module aux controllers).
		Let("scheduleAppComponents"): {
			"components": any_type,
			"out": cue(r'''[
	for c in components {
		if (#SkipScheduling & {name: c.name, type: c.type}).skip {
			c
		}
		if !(#SkipScheduling & {name: c.name, type: c.type}).skip {
			{
				// Preserve every ApplicationComponent field; only replace
				// traits and (when present) properties.objects.
				for k, v in c if k != "traits" && k != "properties" {(k): v}
				if c.properties != _|_ {
					properties: {
						for k, v in c.properties if k != "objects" {(k): v}
						if c.properties.objects != _|_ {
							objects: [
								for o in c.properties.objects {
									if o.spec != _|_ && o.spec.template != _|_ && o.spec.template.spec != _|_ {
										{
											for k, v in o if k != "spec" {(k): v}
											spec: {
												for k, v in o.spec if k != "template" {(k): v}
												template: {
													for k, v in o.spec.template if k != "spec" {(k): v}
													spec: scheduled & {#spec: o.spec.template.spec}
												}
											}
										}
									}
									if o.spec != _|_ && o.spec.jobTemplate != _|_ && o.spec.jobTemplate.spec != _|_ && o.spec.jobTemplate.spec.template != _|_ && o.spec.jobTemplate.spec.template.spec != _|_ {
										{
											for k, v in o if k != "spec" {(k): v}
											spec: {
												for k, v in o.spec if k != "jobTemplate" {(k): v}
												jobTemplate: {
													for k, v in o.spec.jobTemplate if k != "spec" {(k): v}
													spec: {
														for k, v in o.spec.jobTemplate.spec if k != "template" {(k): v}
														template: {
															for k, v in o.spec.jobTemplate.spec.template if k != "spec" {(k): v}
															spec: scheduled & {#spec: o.spec.jobTemplate.spec.template.spec}
														}
													}
												}
											}
										}
									}
									if (o.spec == _|_ || o.spec.template == _|_ || o.spec.template.spec == _|_) && (o.spec == _|_ || o.spec.jobTemplate == _|_ || o.spec.jobTemplate.spec == _|_ || o.spec.jobTemplate.spec.template == _|_ || o.spec.jobTemplate.spec.template.spec == _|_) {
										o
									}
								},
							]
						}
					}
				}
				traits: list.Concat([
					[if c.traits != _|_ for t in c.traits if t.type != "affinity" && t.type != "scheduling" {t}],
					// Trait properties copied onto owned Application components (same
					// fields the author set on this trait). Child components then apply
					// scheduling when they render (webservice, helmchart, type: module, …).
					[{type: "affinity", properties: given}],
				])
			}
		}
	},
]'''),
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
				"components": cue("(scheduleAppComponents \u0026 {components: context.output.spec.components}).out"),
			},
		},
	},
	# Overlay the same fields onto every auxiliary that has a pod template
	# (helmchart chart resources, CronJobs) and onto Application auxiliaries (rare).
	# Named keys must match context.outputs.
	patchOutputs=cue(r'''{
	for name, o in context.outputs {
		if o.spec != _|_ && o.spec.template != _|_ {
			(name): spec: template: spec: podSpec
		}
		if o.spec != _|_ && o.spec.jobTemplate != _|_ && o.spec.jobTemplate.spec != _|_ && o.spec.jobTemplate.spec.template != _|_ {
			(name): spec: jobTemplate: spec: template: spec: podSpec
		}
		if o.kind == "Application" && o.spec != _|_ && o.spec.components != _|_ {
			(name): spec: components: (scheduleAppComponents & {components: o.spec.components}).out
		}
	}
}'''),
))
