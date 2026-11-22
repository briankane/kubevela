// affinity, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val affinityRules = def("AffinityRules")
private val labelSelector = def("LabelSelector")
private val nodeSelectorReq = def("NodeSelectorReq")
private val nodeSelectorTerm = def("NodeSelectorTerm")
private val podAffinity = def("PodAffinity")
private val podAffinityRules = def("PodAffinityRules")
private val podAffinityTerm = def("PodAffinityTerm")
private val skipScheduling = def("SkipScheduling")
private val rules = def("rules")
private val k = local("k")
private val podSpec = local("podSpec")
private val type = local("type")

/** affinity publishes affinity. */
fun affinity(): String = defineTrait(
	name = "affinity",
	imports = listOf("list", "strings"),
	helpers = obj(
		labelSelector to obj(
			optional("matchLabels") to mapType(stringType),
			optional("matchExpressions") to listType(obj(
				"key" to stringType,
				"operator" to oneOf("NotIn", "Exists", "DoesNotExist").default("In"),
				optional("values") to listType(stringType),
			)),
		),
		podAffinityTerm to obj(
			optional("labelSelector") to labelSelector,
			optional("namespace") to stringType,
			optional("namespaces") to listType(stringType),
			"topologyKey" to stringType,
			optional("namespaceSelector") to labelSelector,
		),
		// Pod affinity or anti-affinity rules, as the trait takes them.
		podAffinityRules to obj(
			optional("required") to listType(podAffinityTerm),
			optional("preferred") to listType(obj(
				"weight" to intType.min(1).max(100),
				"podAffinityTerm" to podAffinityTerm,
			)),
		),
		nodeSelectorReq to obj(
			"key" to stringType,
			"operator" to oneOf("NotIn", "Exists", "DoesNotExist", "Gt", "Lt").default("In"),
			optional("values") to listType(stringType),
		),
		nodeSelectorTerm to obj(
			optional("matchExpressions") to listType(nodeSelectorReq),
			optional("matchFields") to listType(nodeSelectorReq),
		),
		// Named type so SDK gen-api emits AffinityRules, not Affinity (which would clash with the Affinity() constructor).
		affinityRules to obj(
			optional("nodeAffinity") to objectType,
			optional("podAffinity") to objectType,
			optional("podAntiAffinity") to objectType,
		),
		// Namespace helpers are k8s-objects named *-ns / *-namespace (addon
		// convention). A webservice named backend-ns is not skipped. raw is skipped.
		skipScheduling to obj(
			"name" to stringType,
			"type" to stringType,
			"skip" to or(eq(type, "raw"), and(eq(type, "k8s-objects"), or(cue("strings.HasSuffix(name, \"-ns\")"), cue("strings.HasSuffix(name, \"-namespace\")")))),
		),
		// The pod affinity rules in Kubernetes' spelling.
		podAffinity to obj(
			rules to podAffinityRules,
			If(rules["required"].isSet()) to obj(
				"requiredDuringSchedulingIgnoredDuringExecution" to cue("""[for k in #rules.required {
	for f in ["labelSelector", "namespace", "namespaces"] if k[f] != _|_ {(f): k[f]}
	topologyKey: k.topologyKey
	if k.namespaceSelector != _|_ {
		namespaceSelector: k.namespaceSelector
	}
}]"""),
			),
			If(rules["preferred"].isSet()) to obj(
				"preferredDuringSchedulingIgnoredDuringExecution" to arr(
					each(For("k", rules["preferred"]), obj(
						"weight" to k["weight"],
						"podAffinityTerm" to k["podAffinityTerm"],
					)),
				),
			),
		),
	),
	more = obj(
		// The parameters the author set, which pass to the pod spec as they are.
		Let("given") to cue("{for k, p in params if p.value != _|_ {(k): p.value}}"),
		Let("passed") to arr(
			"nodeSelector",
			"affinity",
			"schedulerName",
			"priorityClassName",
			"topologySpreadConstraints",
		),
		// Shared PodSpec scheduling fields. Applied to the primary workload via patch
		// and to every auxiliary with a pod template via patchOutputs (helmchart
		// helm-resource-N, etc.). Trait fields overlay chart values / prior specs.
		Let("podSpec") to cue("""{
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
}"""),
		// PodSpec scheduling keys the trait may overlay; dropped from an embedded
		// object before podSpec is applied so CUE does not conflict with prior values.
		Let("schedKeys") to arr(
			"nodeSelector",
			"affinity",
			"tolerations",
			"schedulerName",
			"priorityClassName",
			"topologySpreadConstraints",
		),
		// A pod spec with the scheduling keys replaced by the trait's.
		Let("scheduled") to cue("""{
	#spec: {...}
	for k, v in #spec if !list.Contains(schedKeys, k) {(k): v}
	podSpec
}"""),
		// For Application outputs (type: addon / type: module):
		// 1) upsert this affinity trait onto each non-skipped component so child
		//    workloads (webservice, helmchart, nested module, …) honor it;
		// 2) overlay PodSpec fields onto any k8s-objects that already embed a
		//    pod template (module aux controllers).
		Let("scheduleAppComponents") to obj(
			"components" to anyType,
			"out" to cue("""[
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
]"""),
		),
		Doc("patch") to patchStrategy("jsonMergePatch"),
		Doc("patchOutputs") to patchStrategy("jsonMergePatch"),
	),
	description = "Universal pod scheduling trait (nodeSelector, affinity, tolerations, …). Patches workloads with spec.template, helmchart chart resources, and when the component output is an Application (type: addon / type: module) upserts itself onto that Application's components and overlays auxiliary controller Deployments. Trait fields overlay any values already present.",
	labels = obj(
		"ui-hidden" to "true",
	),
	podDisruptive = true,
	// "*" so helmchart, type: addon, and type: module (Application primary) can carry the trait.
	appliesTo = arr(
		"*",
	),
	params = decl(obj(
		"nodeSelector" to paramOf(mapType(stringType)).describe("Standard Kubernetes nodeSelector; overlays any existing nodeSelector (e.g. from Helm values)").optional(),
		"affinity" to paramOf(affinityRules).describe("Raw Kubernetes affinity object. When set, used as-is and takes precedence over the wrapped podAffinity/podAntiAffinity/nodeAffinity fields below.").optional(),
		"podAffinity" to paramOf(podAffinityRules).describe("Specify the pod affinity scheduling rules (ignored when affinity is set)").optional(),
		"podAntiAffinity" to paramOf(podAffinityRules).describe("Specify the pod anti-affinity scheduling rules (ignored when affinity is set)").optional(),
		"nodeAffinity" to paramOf(obj(
			optional("required") to obj(
				"nodeSelectorTerms" to listType(nodeSelectorTerm),
			),
			optional("preferred") to listType(obj(
				"weight" to intType.min(1).max(100),
				"preference" to nodeSelectorTerm,
			)),
		)).describe("Specify the node affinity scheduling rules (ignored when affinity is set)").optional(),
		"tolerations" to paramOf(listType(obj(
			optional("key") to stringType,
			optional("operator") to oneOf("Exists").default("equal"),
			optional("value") to stringType,
			optional("effect") to enumType("NoSchedule", "PreferNoSchedule", "NoExecute"),
			Doc(optional("tolerationSeconds")) to usage("Specify the period of time the toleration"),
			optional("tolerationSeconds") to intType,
		))).describe("Standard Kubernetes tolerations; overlays any existing tolerations").optional(),
		"schedulerName" to t.string().describe("Name of the scheduler to use").optional(),
		"priorityClassName" to t.string().describe("PriorityClass name for the pod").optional(),
		"topologySpreadConstraints" to paramOf(listType(obj(
			Doc("maxSkew") to "Kubernetes rejects maxSkew < 1",
			"maxSkew" to intType.min(1),
			"topologyKey" to stringType,
			"whenUnsatisfiable" to oneOf("ScheduleAnyway").default("DoNotSchedule"),
			optional("labelSelector") to labelSelector,
			Doc(optional("minDomains")) to "Kubernetes rejects minDomains < 1; only meaningful with DoNotSchedule",
			optional("minDomains") to intType.min(1),
			optional("matchLabelKeys") to listType(stringType),
			optional("nodeAffinityPolicy") to oneOf("Ignore").default("Honor"),
			optional("nodeTaintsPolicy") to oneOf("Ignore").default("Honor"),
		))).describe("Standard Kubernetes topologySpreadConstraints; overlays any existing constraints").optional(),
	)),
	// Trait fields overlay chart values / prior specs (author intent wins).
	patch = obj(
		If(and(ctx["output"]["spec"].isSet(), ctx["output"]["spec"]["template"].isSet())) to obj(
			"spec" to obj(
				"template" to obj(
					"spec" to podSpec,
				),
			),
		),
		If(and(and(and(ctx["output"]["spec"].isSet(), ctx["output"]["spec"]["jobTemplate"].isSet()), ctx["output"]["spec"]["jobTemplate"]["spec"].isSet()), ctx["output"]["spec"]["jobTemplate"]["spec"]["template"].isSet())) to obj(
			"spec" to obj(
				"jobTemplate" to obj(
					"spec" to obj(
						"template" to obj(
							"spec" to podSpec,
						),
					),
				),
			),
		),
		If(and(and(eq(ctx["output"]["kind"], "Application"), ctx["output"]["spec"].isSet()), ctx["output"]["spec"]["components"].isSet())) to obj(
			"spec" to obj(
				"components" to cue("(scheduleAppComponents & {components: context.output.spec.components}).out"),
			),
		),
	),
	// Overlay the same fields onto every auxiliary that has a pod template
	// (helmchart chart resources, CronJobs) and onto Application auxiliaries (rare).
	// Named keys must match context.outputs.
	patchOutputs = cue("""{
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
}"""),
)
