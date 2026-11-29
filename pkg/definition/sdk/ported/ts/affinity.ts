// affinity, generated from its CUE by structured.GenerateSDK.
import { and, anyType, at, context, decl, def, enumType, eq, field, fmt, If, intType, key, Let, listFor, listType, local, mapType, marked, ne, not, objectType, objFor, objForKV, oneOf, onlyIf, optional, or, paramOf, paramRefs, spread, stringType, t } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";
import { list, strings } from "../../ts/stdlib";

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
const spec = def("spec");
const components = local("components");
const given = local("given");
const name = local("name");
const params = local("params");
const passed = local("passed");
const podSpec = local("podSpec");
const schedKeys = local("schedKeys");
const scheduleAppComponents = local("scheduleAppComponents");
const scheduled = local("scheduled");
const type = local("type");

console.log(defineTrait({
	name: "affinity",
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
			skip: or(eq(type, "raw"), and(eq(type, "k8s-objects"), or(strings.hasSuffix(name, "-ns"), strings.hasSuffix(name, "-namespace")))),
		},
		// The pod affinity rules in Kubernetes' spelling.
		[podAffinity]: {
			[rules]: podAffinityRules,
			[If(rules.required.isSet())]: {
				requiredDuringSchedulingIgnoredDuringExecution: listFor(rules.required, (required2) => ({
						...spread(objFor([
							"labelSelector",
							"namespace",
							"namespaces",
						], (item) => onlyIf(at(required2, item).isSet(), {
								[key(item)]: at(required2, item),
							}))),
						topologyKey: required2.topologyKey,
						[If(required2.namespaceSelector.isSet())]: {
							namespaceSelector: required2.namespaceSelector,
						},
					})),
			},
			[If(rules.preferred.isSet())]: {
				preferredDuringSchedulingIgnoredDuringExecution: listFor(rules.preferred, (preferred2) => ({
						weight: preferred2.weight,
						podAffinityTerm: preferred2.podAffinityTerm,
					})),
			},
		},
	},
	more: {
		// The parameters the author set, which pass to the pod spec as they are.
		[Let("given")]: {
			...spread(objForKV(params, (key_, param) => onlyIf(param.value.isSet(), {
					[key(key_)]: param.value,
				}))),
		},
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
		[Let("podSpec")]: {
			...spread(objFor(passed, (passed2) => onlyIf(at(given, passed2).isSet(), {
					[key(passed2)]: at(given, passed2),
				}))),
			[If(given.affinity.isUnset())]: {
				[If(given.podAffinity.isSet())]: {
					affinity: {
						podAffinity: podAffinity.with({
							[rules]: given.podAffinity,
						}),
					},
				},
				[If(given.podAntiAffinity.isSet())]: {
					affinity: {
						podAntiAffinity: podAffinity.with({
							[rules]: given.podAntiAffinity,
						}),
					},
				},
				[If(given.nodeAffinity.isSet())]: {
					affinity: {
						nodeAffinity: {
							[If(given.nodeAffinity.required.isSet())]: {
								requiredDuringSchedulingIgnoredDuringExecution: {
									nodeSelectorTerms: listFor(given.nodeAffinity.required.nodeSelectorTerms, (nodeSelectorTerm2) => ({
											...spread(objFor([
												"matchExpressions",
												"matchFields",
											], (item) => onlyIf(at(nodeSelectorTerm2, item).isSet(), {
													[key(item)]: at(nodeSelectorTerm2, item),
												}))),
										})),
								},
							},
							[If(given.nodeAffinity.preferred.isSet())]: {
								preferredDuringSchedulingIgnoredDuringExecution: listFor(given.nodeAffinity.preferred, (preferred2) => ({
										weight: preferred2.weight,
										preference: preferred2.preference,
									})),
							},
						},
					},
				},
			},
			[If(given.tolerations.isSet())]: {
				tolerations: listFor(given.tolerations, (toleration) => ({
						...spread(objFor([
							"key",
							"effect",
							"value",
							"tolerationSeconds",
						], (item) => onlyIf(at(toleration, item).isSet(), {
								[key(item)]: at(toleration, item),
							}))),
						[If(toleration.operator.isSet())]: {
							operator: fmt`${toleration.operator}`,
						},
						[If(toleration.operator.isUnset())]: {
							operator: "Equal",
						},
					})),
			},
		},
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
		[Let("scheduled")]: {
			[spec]: objectType,
			...spread(objForKV(spec, (key_, item) => onlyIf(not(list.contains(schedKeys, key_)), {
					[key(key_)]: item,
				}))),
			...spread(podSpec),
		},
		// For Application outputs (type: addon / type: crate):
		// 1) upsert this affinity trait onto each non-skipped component so child
		//    workloads (webservice, helmchart, nested crate, …) honor it;
		// 2) overlay PodSpec fields onto any k8s-objects that already embed a
		//    pod template (crate aux controllers).
		[Let("scheduleAppComponents")]: {
			components: anyType,
			out: listFor(components, (component) => ({
					[If(field(skipScheduling.with({
						name: component.name,
						type: component.type,
					}), "skip"))]: {
						...spread(component),
					},
					[If(not(field(skipScheduling.with({
						name: component.name,
						type: component.type,
					}), "skip")))]: {
						...spread({
							...spread(objForKV(component, (key_, component2) => onlyIf(and(ne(key_, "traits"), ne(key_, "properties")), {
									[key(key_)]: component2,
								}))),
							[If(component.properties.isSet())]: {
								properties: {
									...spread(objForKV(component.properties, (key_, property) => onlyIf(ne(key_, "objects"), {
											[key(key_)]: property,
										}))),
									[If(component.properties.objects.isSet())]: {
										objects: listFor(component.properties.objects, (object) => ({
												[If(and(and(object.spec.isSet(), object.spec.template.isSet()), object.spec.template.spec.isSet()))]: {
													...spread({
														...spread(objForKV(object, (key_, object2) => onlyIf(ne(key_, "spec"), {
																[key(key_)]: object2,
															}))),
														spec: {
															...spread(objForKV(object.spec, (key_, item) => onlyIf(ne(key_, "template"), {
																	[key(key_)]: item,
																}))),
															template: {
																...spread(objForKV(object.spec.template, (key_, template2) => onlyIf(ne(key_, "spec"), {
																		[key(key_)]: template2,
																	}))),
																spec: scheduled.with({
																	[spec]: object.spec.template.spec,
																}),
															},
														},
													}),
												},
												[If(and(and(and(and(object.spec.isSet(), object.spec.jobTemplate.isSet()), object.spec.jobTemplate.spec.isSet()), object.spec.jobTemplate.spec.template.isSet()), object.spec.jobTemplate.spec.template.spec.isSet()))]: {
													...spread({
														...spread(objForKV(object, (key_, object2) => onlyIf(ne(key_, "spec"), {
																[key(key_)]: object2,
															}))),
														spec: {
															...spread(objForKV(object.spec, (key_, item) => onlyIf(ne(key_, "jobTemplate"), {
																	[key(key_)]: item,
																}))),
															jobTemplate: {
																...spread(objForKV(object.spec.jobTemplate, (key_, jobTemplate2) => onlyIf(ne(key_, "spec"), {
																		[key(key_)]: jobTemplate2,
																	}))),
																spec: {
																	...spread(objForKV(object.spec.jobTemplate.spec, (key_, item) => onlyIf(ne(key_, "template"), {
																			[key(key_)]: item,
																		}))),
																	template: {
																		...spread(objForKV(object.spec.jobTemplate.spec.template, (key_, template2) => onlyIf(ne(key_, "spec"), {
																				[key(key_)]: template2,
																			}))),
																		spec: scheduled.with({
																			[spec]: object.spec.jobTemplate.spec.template.spec,
																		}),
																	},
																},
															},
														},
													}),
												},
												[If(and(or(or(object.spec.isUnset(), object.spec.template.isUnset()), object.spec.template.spec.isUnset()), or(or(or(or(object.spec.isUnset(), object.spec.jobTemplate.isUnset()), object.spec.jobTemplate.spec.isUnset()), object.spec.jobTemplate.spec.template.isUnset()), object.spec.jobTemplate.spec.template.spec.isUnset())))]: {
													...spread(object),
												},
											})),
									},
								},
							},
							traits: list.concat([
								[
									onlyIf(component.traits.isSet(), listFor(component.traits, (trait2) => onlyIf(and(ne(trait2.type, "affinity"), ne(trait2.type, "scheduling")), trait2))),
								],
								[
									{
										type: "affinity",
										properties: given,
									},
								],
							]),
						}),
					},
				})),
		},
	},
	description: "Universal pod scheduling trait (nodeSelector, affinity, tolerations, …). Patches workloads with spec.template, helmchart chart resources, and when the component output is an Application (type: addon / type: crate) upserts itself onto that Application's components and overlays auxiliary controller Deployments. Trait fields overlay any values already present.",
	labels: {
		"ui-hidden": "true",
	},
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
	[optional("operator")]: oneOf("Exists").default("Equal"),
	[optional("value")]: stringType,
	[optional("effect")]: enumType("NoSchedule", "PreferNoSchedule", "NoExecute"),
	[optional("tolerationSeconds")]: marked(intType).usage("Specify the period of time the toleration"),
})).describe("Standard Kubernetes tolerations; overlays any existing tolerations").optional(),
		"schedulerName": t.string().describe("Name of the scheduler to use").optional(),
		"priorityClassName": t.string().describe("PriorityClass name for the pod").optional(),
		"topologySpreadConstraints": paramOf(listType({
	maxSkew: marked(intType.min(1)).comment("Kubernetes rejects maxSkew \u003c 1"),
	topologyKey: stringType,
	whenUnsatisfiable: oneOf("ScheduleAnyway").default("DoNotSchedule"),
	[optional("labelSelector")]: labelSelector,
	[optional("minDomains")]: marked(intType.min(1)).comment("Kubernetes rejects minDomains \u003c 1; only meaningful with DoNotSchedule"),
	[optional("matchLabelKeys")]: listType(stringType),
	[optional("nodeAffinityPolicy")]: oneOf("Ignore").default("Honor"),
	[optional("nodeTaintsPolicy")]: oneOf("Ignore").default("Honor"),
})).describe("Standard Kubernetes topologySpreadConstraints; overlays any existing constraints").optional(),
	}),
	podDisruptive: true,
	// "*" so helmchart, type: addon, and type: crate (Application primary) can carry the trait.
	appliesTo: [
		"*",
	],
	// Trait fields overlay chart values / prior specs (author intent wins).
	patch: marked({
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
				components: field(scheduleAppComponents.with({
					components: ctx.output.spec.components,
				}), "out"),
			},
		},
	}).patchStrategy("jsonMergePatch"),
	// Overlay the same fields onto every auxiliary that has a pod template
	// (helmchart chart resources, CronJobs) and onto Application auxiliaries (rare).
	// Named keys must match context.outputs.
	patchOutputs: marked({
		...spread(objForKV(ctx.outputs, (key_, output2) => ({
				[If(and(output2.spec.isSet(), output2.spec.template.isSet()))]: {
					[key(key_)]: {
						spec: {
							template: {
								spec: podSpec,
							},
						},
					},
				},
				[If(and(and(and(output2.spec.isSet(), output2.spec.jobTemplate.isSet()), output2.spec.jobTemplate.spec.isSet()), output2.spec.jobTemplate.spec.template.isSet()))]: {
					[key(key_)]: {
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
				},
				[If(and(and(eq(output2.kind, "Application"), output2.spec.isSet()), output2.spec.components.isSet()))]: {
					[key(key_)]: {
						spec: {
							components: field(scheduleAppComponents.with({
								components: output2.spec.components,
							}), "out"),
						},
					},
				},
			}))),
	}).patchStrategy("jsonMergePatch"),
}));
