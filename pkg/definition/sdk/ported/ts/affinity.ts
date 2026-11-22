// affinity, generated from its CUE by structured.GenerateSDK.
import { all, and, anyType, call, Clause, context, cue, decl, def, Doc, each, enumType, eq, For, If, intType, Let, listType, local, mapType, ne, not, objectType, oneOf, optional, or, paramOf, paramRefs, patchStrategy, rawParam, stringType, t, usage } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const affinityRules = def("AffinityRules");
const labelSelector = def("LabelSelector");
const nodeSelectorReq = def("NodeSelectorReq");
const nodeSelectorTerm = def("NodeSelectorTerm");
const podAffinity = def("PodAffinity");
const podAffinityRules = def("PodAffinityRules");
const podAffinityTerm = def("PodAffinityTerm");
const skipScheduling = def("SkipScheduling");
const rules = def("rules");
const k = local("k");
const podSpec = local("podSpec");
const type = local("type");

console.log(defineTrait({
	name: "affinity",
	imports: ["list", "strings"],
	helpers: {
		[labelSelector]: {
			[optional("matchLabels")]: mapType(stringType),
			[optional("matchExpressions")]: listType({
				key: stringType,
				operator: oneOf("NotIn", "Exists", "DoesNotExist").default("In"),
				[optional("values")]: listType(stringType),
			}),
		},
		[podAffinityTerm]: {
			[optional("labelSelector")]: labelSelector,
			[optional("namespace")]: stringType,
			[optional("namespaces")]: listType(stringType),
			topologyKey: stringType,
			[optional("namespaceSelector")]: labelSelector,
		},
		// Pod affinity or anti-affinity rules, as the trait takes them.
		[podAffinityRules]: {
			[optional("required")]: listType(podAffinityTerm),
			[optional("preferred")]: listType({
				weight: intType.min(1).max(100),
				podAffinityTerm: podAffinityTerm,
			}),
		},
		[nodeSelectorReq]: {
			key: stringType,
			operator: oneOf("NotIn", "Exists", "DoesNotExist", "Gt", "Lt").default("In"),
			[optional("values")]: listType(stringType),
		},
		[nodeSelectorTerm]: {
			[optional("matchExpressions")]: listType(nodeSelectorReq),
			[optional("matchFields")]: listType(nodeSelectorReq),
		},
		// Named type so SDK gen-api emits AffinityRules, not Affinity (which would clash with the Affinity() constructor).
		[affinityRules]: {
			[optional("nodeAffinity")]: objectType,
			[optional("podAffinity")]: objectType,
			[optional("podAntiAffinity")]: objectType,
		},
		// Namespace helpers are k8s-objects named *-ns / *-namespace (addon
		// convention). A webservice named backend-ns is not skipped. raw is skipped.
		[skipScheduling]: {
			name: stringType,
			type: stringType,
			skip: or(eq(type, "raw"), and(eq(type, "k8s-objects"), or(cue("strings.HasSuffix(name, \"-ns\")"), cue("strings.HasSuffix(name, \"-namespace\")")))),
		},
		// The pod affinity rules in Kubernetes' spelling.
		[podAffinity]: {
			[rules]: podAffinityRules,
			[If(rules.required.isSet())]: {
				requiredDuringSchedulingIgnoredDuringExecution: cue(String.raw`[for k in #rules.required {
	for f in ["labelSelector", "namespace", "namespaces"] if k[f] != _|_ {(f): k[f]}
	topologyKey: k.topologyKey
	if k.namespaceSelector != _|_ {
		namespaceSelector: k.namespaceSelector
	}
}]`),
			},
			[If(rules.preferred.isSet())]: {
				preferredDuringSchedulingIgnoredDuringExecution: [
					each(For("k", rules.preferred), {
						weight: k.weight,
						podAffinityTerm: k.podAffinityTerm,
					}),
				],
			},
		},
	},
	more: {
		// The parameters the author set, which pass to the pod spec as they are.
		[Let("given")]: cue("{for k, p in params if p.value != _|_ {(k): p.value}}"),
		[Let("passed")]: [
			"nodeSelector",
			"affinity",
			"schedulerName",
			"priorityClassName",
			"topologySpreadConstraints",
		],
		// Shared PodSpec scheduling fields. Applied to the primary workload via patch
		// and to every auxiliary with a pod template via patchOutputs (helmchart
		// helm-resource-N, etc.). Trait fields overlay chart values / prior specs.
		[Let("podSpec")]: cue(String.raw`{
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
}`),
		// PodSpec scheduling keys the trait may overlay; dropped from an embedded
		// object before podSpec is applied so CUE does not conflict with prior values.
		[Let("schedKeys")]: [
			"nodeSelector",
			"affinity",
			"tolerations",
			"schedulerName",
			"priorityClassName",
			"topologySpreadConstraints",
		],
		// A pod spec with the scheduling keys replaced by the trait's.
		[Let("scheduled")]: cue(String.raw`{
	#spec: {...}
	for k, v in #spec if !list.Contains(schedKeys, k) {(k): v}
	podSpec
}`),
		// For Application outputs (type: addon / type: module):
		// 1) upsert this affinity trait onto each non-skipped component so child
		//    workloads (webservice, helmchart, nested module, …) honor it;
		// 2) overlay PodSpec fields onto any k8s-objects that already embed a
		//    pod template (module aux controllers).
		[Let("scheduleAppComponents")]: {
			components: anyType,
			out: cue(String.raw`[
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
]`),
		},
		[Doc("patch")]: patchStrategy("jsonMergePatch"),
		[Doc("patchOutputs")]: patchStrategy("jsonMergePatch"),
	},
	description: "Universal pod scheduling trait (nodeSelector, affinity, tolerations, …). Patches workloads with spec.template, helmchart chart resources, and when the component output is an Application (type: addon / type: module) upserts itself onto that Application's components and overlays auxiliary controller Deployments. Trait fields overlay any values already present.",
	labels: {
		"ui-hidden": "true",
	},
	podDisruptive: true,
	// "*" so helmchart, type: addon, and type: module (Application primary) can carry the trait.
	appliesTo: [
		"*",
	],
	params: decl({
		"nodeSelector": paramOf(mapType(stringType)).describe("Standard Kubernetes nodeSelector; overlays any existing nodeSelector (e.g. from Helm values)").optional(),
		"affinity": paramOf(affinityRules).describe("Raw Kubernetes affinity object. When set, used as-is and takes precedence over the wrapped podAffinity/podAntiAffinity/nodeAffinity fields below.").optional(),
		"podAffinity": paramOf(podAffinityRules).describe("Specify the pod affinity scheduling rules (ignored when affinity is set)").optional(),
		"podAntiAffinity": paramOf(podAffinityRules).describe("Specify the pod anti-affinity scheduling rules (ignored when affinity is set)").optional(),
		"nodeAffinity": paramOf({
	[optional("required")]: {
		nodeSelectorTerms: listType(nodeSelectorTerm),
	},
	[optional("preferred")]: listType({
		weight: intType.min(1).max(100),
		preference: nodeSelectorTerm,
	}),
}).describe("Specify the node affinity scheduling rules (ignored when affinity is set)").optional(),
		"tolerations": paramOf(listType({
	[optional("key")]: stringType,
	[optional("operator")]: oneOf("Exists").default("equal"),
	[optional("value")]: stringType,
	[optional("effect")]: enumType("NoSchedule", "PreferNoSchedule", "NoExecute"),
	[Doc(optional("tolerationSeconds"))]: usage("Specify the period of time the toleration"),
	[optional("tolerationSeconds")]: intType,
})).describe("Standard Kubernetes tolerations; overlays any existing tolerations").optional(),
		"schedulerName": t.string().describe("Name of the scheduler to use").optional(),
		"priorityClassName": t.string().describe("PriorityClass name for the pod").optional(),
		"topologySpreadConstraints": paramOf(listType({
	[Doc("maxSkew")]: "Kubernetes rejects maxSkew \u003c 1",
	maxSkew: intType.min(1),
	topologyKey: stringType,
	whenUnsatisfiable: oneOf("ScheduleAnyway").default("DoNotSchedule"),
	[optional("labelSelector")]: labelSelector,
	[Doc(optional("minDomains"))]: "Kubernetes rejects minDomains \u003c 1; only meaningful with DoNotSchedule",
	[optional("minDomains")]: intType.min(1),
	[optional("matchLabelKeys")]: listType(stringType),
	[optional("nodeAffinityPolicy")]: oneOf("Ignore").default("Honor"),
	[optional("nodeTaintsPolicy")]: oneOf("Ignore").default("Honor"),
})).describe("Standard Kubernetes topologySpreadConstraints; overlays any existing constraints").optional(),
	}),
	// Trait fields overlay chart values / prior specs (author intent wins).
	patch: {
		[If(and(ctx.output.spec.isSet(), ctx.output.spec.template.isSet()))]: {
			spec: {
				template: {
					spec: podSpec,
				},
			},
		},
		[If(and(and(and(ctx.output.spec.isSet(), ctx.output.spec.jobTemplate.isSet()), ctx.output.spec.jobTemplate.spec.isSet()), ctx.output.spec.jobTemplate.spec.template.isSet()))]: {
			spec: {
				jobTemplate: {
					spec: {
						template: {
							spec: podSpec,
						},
					},
				},
			},
		},
		[If(and(and(eq(ctx.output.kind, "Application"), ctx.output.spec.isSet()), ctx.output.spec.components.isSet()))]: {
			spec: {
				components: cue("(scheduleAppComponents \u0026 {components: context.output.spec.components}).out"),
			},
		},
	},
	// Overlay the same fields onto every auxiliary that has a pod template
	// (helmchart chart resources, CronJobs) and onto Application auxiliaries (rare).
	// Named keys must match context.outputs.
	patchOutputs: cue(String.raw`{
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
}`),
}));
