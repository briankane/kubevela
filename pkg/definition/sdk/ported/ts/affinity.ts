// affinity, generated from its CUE by structured.GenerateSDK.
import { all, and, anyType, at, context, decl, def, Doc, embed, enumType, eq, field, fmt, If, intType, key, Let, listFor, listType, local, mapType, ne, not, objectType, objFor, objForKV, oneOf, onlyIf, optional, or, paramOf, paramRefs, patchStrategy, stringType, t, usage } from "../../ts/typed";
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
const name_ = local("name");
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
			skip: or(eq(type, "raw"), and(eq(type, "k8s-objects"), or(strings.hasSuffix(name_, "-ns"), strings.hasSuffix(name_, "-namespace")))),
		},
		// The pod affinity rules in Kubernetes' spelling.
		[podAffinity]: {
			[rules]: podAffinityRules,
			[If(rules.required.isSet())]: {
				requiredDuringSchedulingIgnoredDuringExecution: [
					listFor(rules.required, (k) => ({
							[embed()]: objFor([
								"labelSelector",
								"namespace",
								"namespaces",
							], (f) => onlyIf(at(k, f).isSet(), {
									[key(f)]: at(k, f),
								})),
							topologyKey: k.topologyKey,
							[If(k.namespaceSelector.isSet())]: {
								namespaceSelector: k.namespaceSelector,
							},
						})),
				],
			},
			[If(rules.preferred.isSet())]: {
				preferredDuringSchedulingIgnoredDuringExecution: [
					listFor(rules.preferred, (k) => ({
							weight: k.weight,
							podAffinityTerm: k.podAffinityTerm,
						})),
				],
			},
		},
	},
	more: {
		// The parameters the author set, which pass to the pod spec as they are.
		[Let("given")]: {
			[embed()]: objForKV(params, (k, p_) => onlyIf(p_.value.isSet(), {
					[key(k)]: p_.value,
				})),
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
			[embed()]: objFor(passed, (k) => onlyIf(at(given, k).isSet(), {
					[key(k)]: at(given, k),
				})),
			[If(not(given.affinity.isSet()))]: {
				[If(given.podAffinity.isSet())]: {
					affinity: {
						podAffinity: all(podAffinity, {
							[rules]: given.podAffinity,
						}),
					},
				},
				[If(given.podAntiAffinity.isSet())]: {
					affinity: {
						podAntiAffinity: all(podAffinity, {
							[rules]: given.podAntiAffinity,
						}),
					},
				},
				[If(given.nodeAffinity.isSet())]: {
					affinity: {
						nodeAffinity: {
							[If(given.nodeAffinity.required.isSet())]: {
								requiredDuringSchedulingIgnoredDuringExecution: {
									nodeSelectorTerms: [
										listFor(given.nodeAffinity.required.nodeSelectorTerms, (k) => ({
												[embed()]: objFor([
													"matchExpressions",
													"matchFields",
												], (f) => onlyIf(at(k, f).isSet(), {
														[key(f)]: at(k, f),
													})),
											})),
									],
								},
							},
							[If(given.nodeAffinity.preferred.isSet())]: {
								preferredDuringSchedulingIgnoredDuringExecution: [
									listFor(given.nodeAffinity.preferred, (k) => ({
											weight: k.weight,
											preference: k.preference,
										})),
								],
							},
						},
					},
				},
			},
			[If(given.tolerations.isSet())]: {
				tolerations: [
					listFor(given.tolerations, (k) => ({
							[embed()]: objFor([
								"key",
								"effect",
								"value",
								"tolerationSeconds",
							], (f) => onlyIf(at(k, f).isSet(), {
									[key(f)]: at(k, f),
								})),
							[If(k.operator.isSet())]: {
								operator: fmt`${k.operator}`,
							},
							[If(not(k.operator.isSet()))]: {
								operator: "equal",
							},
						})),
				],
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
			[embed()]: objForKV(spec, (k, v) => onlyIf(not(list.contains(schedKeys, k)), {
					[key(k)]: v,
				})),
			[embed()]: podSpec,
		},
		// For Application outputs (type: addon / type: module):
		// 1) upsert this affinity trait onto each non-skipped component so child
		//    workloads (webservice, helmchart, nested module, …) honor it;
		// 2) overlay PodSpec fields onto any k8s-objects that already embed a
		//    pod template (module aux controllers).
		[Let("scheduleAppComponents")]: {
			components: anyType,
			out: [
				listFor(components, (c) => ({
						[If(field(all(skipScheduling, {
							name: c.name,
							type: c.type,
						}), "skip"))]: {
							[embed()]: c,
						},
						[If(not(field(all(skipScheduling, {
							name: c.name,
							type: c.type,
						}), "skip")))]: {
							[embed()]: {
								[embed()]: objForKV(c, (k, v) => onlyIf(and(ne(k, "traits"), ne(k, "properties")), {
										[key(k)]: v,
									})),
								[If(c.properties.isSet())]: {
									properties: {
										[embed()]: objForKV(c.properties, (k, v) => onlyIf(ne(k, "objects"), {
												[key(k)]: v,
											})),
										[If(c.properties.objects.isSet())]: {
											objects: [
												listFor(c.properties.objects, (o) => ({
														[If(and(and(o.spec.isSet(), o.spec.template.isSet()), o.spec.template.spec.isSet()))]: {
															[embed()]: {
																[embed()]: objForKV(o, (k, v) => onlyIf(ne(k, "spec"), {
																		[key(k)]: v,
																	})),
																spec: {
																	[embed()]: objForKV(o.spec, (k, v) => onlyIf(ne(k, "template"), {
																			[key(k)]: v,
																		})),
																	template: {
																		[embed()]: objForKV(o.spec.template, (k, v) => onlyIf(ne(k, "spec"), {
																				[key(k)]: v,
																			})),
																		spec: all(scheduled, {
																			[spec]: o.spec.template.spec,
																		}),
																	},
																},
															},
														},
														[If(and(and(and(and(o.spec.isSet(), o.spec.jobTemplate.isSet()), o.spec.jobTemplate.spec.isSet()), o.spec.jobTemplate.spec.template.isSet()), o.spec.jobTemplate.spec.template.spec.isSet()))]: {
															[embed()]: {
																[embed()]: objForKV(o, (k, v) => onlyIf(ne(k, "spec"), {
																		[key(k)]: v,
																	})),
																spec: {
																	[embed()]: objForKV(o.spec, (k, v) => onlyIf(ne(k, "jobTemplate"), {
																			[key(k)]: v,
																		})),
																	jobTemplate: {
																		[embed()]: objForKV(o.spec.jobTemplate, (k, v) => onlyIf(ne(k, "spec"), {
																				[key(k)]: v,
																			})),
																		spec: {
																			[embed()]: objForKV(o.spec.jobTemplate.spec, (k, v) => onlyIf(ne(k, "template"), {
																					[key(k)]: v,
																				})),
																			template: {
																				[embed()]: objForKV(o.spec.jobTemplate.spec.template, (k, v) => onlyIf(ne(k, "spec"), {
																						[key(k)]: v,
																					})),
																				spec: all(scheduled, {
																					[spec]: o.spec.jobTemplate.spec.template.spec,
																				}),
																			},
																		},
																	},
																},
															},
														},
														[If(and(or(or(not(o.spec.isSet()), not(o.spec.template.isSet())), not(o.spec.template.spec.isSet())), or(or(or(or(not(o.spec.isSet()), not(o.spec.jobTemplate.isSet())), not(o.spec.jobTemplate.spec.isSet())), not(o.spec.jobTemplate.spec.template.isSet())), not(o.spec.jobTemplate.spec.template.spec.isSet()))))]: {
															[embed()]: o,
														},
													})),
											],
										},
									},
								},
								traits: list.concat([
									[
										onlyIf(c.traits.isSet(), listFor(c.traits, (t_) => onlyIf(and(ne(t_.type, "affinity"), ne(t_.type, "scheduling")), t_))),
									],
									[
										{
											type: "affinity",
											properties: given,
										},
									],
								]),
							},
						},
					})),
			],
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
				components: field(all(scheduleAppComponents, {
					components: ctx.output.spec.components,
				}), "out"),
			},
		},
	},
	// Overlay the same fields onto every auxiliary that has a pod template
	// (helmchart chart resources, CronJobs) and onto Application auxiliaries (rare).
	// Named keys must match context.outputs.
	patchOutputs: {
		[embed()]: objForKV(ctx.outputs, (name, o) => ({
				[If(and(o.spec.isSet(), o.spec.template.isSet()))]: {
					[key(name)]: {
						spec: {
							template: {
								spec: podSpec,
							},
						},
					},
				},
				[If(and(and(and(o.spec.isSet(), o.spec.jobTemplate.isSet()), o.spec.jobTemplate.spec.isSet()), o.spec.jobTemplate.spec.template.isSet()))]: {
					[key(name)]: {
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
				[If(and(and(eq(o.kind, "Application"), o.spec.isSet()), o.spec.components.isSet()))]: {
					[key(name)]: {
						spec: {
							components: field(all(scheduleAppComponents, {
								components: o.spec.components,
							}), "out"),
						},
					},
				},
			})),
	},
}));
