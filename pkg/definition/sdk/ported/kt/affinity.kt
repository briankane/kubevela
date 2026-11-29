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
private val spec = def("spec")
private val components = local("components")
private val given = local("given")
private val name = local("name")
private val params = local("params")
private val passed = local("passed")
private val podSpec = local("podSpec")
private val schedKeys = local("schedKeys")
private val scheduleAppComponents = local("scheduleAppComponents")
private val scheduled = local("scheduled")
private val type = local("type")

/** affinity publishes affinity. */
fun affinity(): String = defineTrait(
	name = "affinity",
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
			"skip" to or(eq(type, "raw"), and(eq(type, "k8s-objects"), or(strings.hasSuffix(name, "-ns"), strings.hasSuffix(name, "-namespace")))),
		),
		// The pod affinity rules in Kubernetes' spelling.
		podAffinity to obj(
			rules to podAffinityRules,
			If(rules["required"].isSet()) to obj(
				"requiredDuringSchedulingIgnoredDuringExecution" to listFor(rules["required"], { required2 -> obj(
						spread(objFor(arr(
							"labelSelector",
							"namespace",
							"namespaces",
						), { item -> onlyIf(at(required2, item).isSet(), obj(
								key(item) to at(required2, item),
							)) })),
						"topologyKey" to required2["topologyKey"],
						If(required2["namespaceSelector"].isSet()) to obj(
							"namespaceSelector" to required2["namespaceSelector"],
						),
					) }),
			),
			If(rules["preferred"].isSet()) to obj(
				"preferredDuringSchedulingIgnoredDuringExecution" to listFor(rules["preferred"], { preferred2 -> obj(
						"weight" to preferred2["weight"],
						"podAffinityTerm" to preferred2["podAffinityTerm"],
					) }),
			),
		),
	),
	more = obj(
		// The parameters the author set, which pass to the pod spec as they are.
		Let("given") to obj(
			spread(objForKV(params, { key_, param -> onlyIf(param["value"].isSet(), obj(
					key(key_) to param["value"],
				)) })),
		),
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
		Let("podSpec") to obj(
			spread(objFor(passed, { passed2 -> onlyIf(at(given, passed2).isSet(), obj(
					key(passed2) to at(given, passed2),
				)) })),
			If(given["affinity"].isUnset()) to obj(
				If(given["podAffinity"].isSet()) to obj(
					"affinity" to obj(
						"podAffinity" to podAffinity.with(obj(
							rules to given["podAffinity"],
						)),
					),
				),
				If(given["podAntiAffinity"].isSet()) to obj(
					"affinity" to obj(
						"podAntiAffinity" to podAffinity.with(obj(
							rules to given["podAntiAffinity"],
						)),
					),
				),
				If(given["nodeAffinity"].isSet()) to obj(
					"affinity" to obj(
						"nodeAffinity" to obj(
							If(given["nodeAffinity", "required"].isSet()) to obj(
								"requiredDuringSchedulingIgnoredDuringExecution" to obj(
									"nodeSelectorTerms" to listFor(given["nodeAffinity", "required", "nodeSelectorTerms"], { nodeSelectorTerm2 -> obj(
											spread(objFor(arr(
												"matchExpressions",
												"matchFields",
											), { item -> onlyIf(at(nodeSelectorTerm2, item).isSet(), obj(
													key(item) to at(nodeSelectorTerm2, item),
												)) })),
										) }),
								),
							),
							If(given["nodeAffinity", "preferred"].isSet()) to obj(
								"preferredDuringSchedulingIgnoredDuringExecution" to listFor(given["nodeAffinity", "preferred"], { preferred2 -> obj(
										"weight" to preferred2["weight"],
										"preference" to preferred2["preference"],
									) }),
							),
						),
					),
				),
			),
			If(given["tolerations"].isSet()) to obj(
				"tolerations" to listFor(given["tolerations"], { toleration -> obj(
						spread(objFor(arr(
							"key",
							"effect",
							"value",
							"tolerationSeconds",
						), { item -> onlyIf(at(toleration, item).isSet(), obj(
								key(item) to at(toleration, item),
							)) })),
						If(toleration["operator"].isSet()) to obj(
							"operator" to fmt("{}", toleration["operator"]),
						),
						If(toleration["operator"].isUnset()) to obj(
							"operator" to "Equal",
						),
					) }),
			),
		),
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
		Let("scheduled") to obj(
			spec to objectType,
			spread(objForKV(spec, { key_, item -> onlyIf(not(list.contains(schedKeys, key_)), obj(
					key(key_) to item,
				)) })),
			spread(podSpec),
		),
		// For Application outputs (type: addon / type: crate):
		// 1) upsert this affinity trait onto each non-skipped component so child
		//    workloads (webservice, helmchart, nested crate, …) honor it;
		// 2) overlay PodSpec fields onto any k8s-objects that already embed a
		//    pod template (crate aux controllers).
		Let("scheduleAppComponents") to obj(
			"components" to anyType,
			"out" to listFor(components, { component -> obj(
					If(field(skipScheduling.with(obj(
						"name" to component["name"],
						"type" to component["type"],
					)), "skip")) to obj(
						spread(component),
					),
					If(not(field(skipScheduling.with(obj(
						"name" to component["name"],
						"type" to component["type"],
					)), "skip"))) to obj(
						spread(obj(
							spread(objForKV(component, { key_, component2 -> onlyIf(and(ne(key_, "traits"), ne(key_, "properties")), obj(
									key(key_) to component2,
								)) })),
							If(component["properties"].isSet()) to obj(
								"properties" to obj(
									spread(objForKV(component["properties"], { key_, property -> onlyIf(ne(key_, "objects"), obj(
											key(key_) to property,
										)) })),
									If(component["properties", "objects"].isSet()) to obj(
										"objects" to listFor(component["properties", "objects"], { object_ -> obj(
												If(and(and(object_["spec"].isSet(), object_["spec", "template"].isSet()), object_["spec", "template", "spec"].isSet())) to obj(
													spread(obj(
														spread(objForKV(object_, { key_, object2 -> onlyIf(ne(key_, "spec"), obj(
																key(key_) to object2,
															)) })),
														"spec" to obj(
															spread(objForKV(object_["spec"], { key_, item -> onlyIf(ne(key_, "template"), obj(
																	key(key_) to item,
																)) })),
															"template" to obj(
																spread(objForKV(object_["spec", "template"], { key_, template2 -> onlyIf(ne(key_, "spec"), obj(
																		key(key_) to template2,
																	)) })),
																"spec" to scheduled.with(obj(
																	spec to object_["spec", "template", "spec"],
																)),
															),
														),
													)),
												),
												If(and(and(and(and(object_["spec"].isSet(), object_["spec", "jobTemplate"].isSet()), object_["spec", "jobTemplate", "spec"].isSet()), object_["spec", "jobTemplate", "spec", "template"].isSet()), object_["spec", "jobTemplate", "spec", "template", "spec"].isSet())) to obj(
													spread(obj(
														spread(objForKV(object_, { key_, object2 -> onlyIf(ne(key_, "spec"), obj(
																key(key_) to object2,
															)) })),
														"spec" to obj(
															spread(objForKV(object_["spec"], { key_, item -> onlyIf(ne(key_, "jobTemplate"), obj(
																	key(key_) to item,
																)) })),
															"jobTemplate" to obj(
																spread(objForKV(object_["spec", "jobTemplate"], { key_, jobTemplate2 -> onlyIf(ne(key_, "spec"), obj(
																		key(key_) to jobTemplate2,
																	)) })),
																"spec" to obj(
																	spread(objForKV(object_["spec", "jobTemplate", "spec"], { key_, item -> onlyIf(ne(key_, "template"), obj(
																			key(key_) to item,
																		)) })),
																	"template" to obj(
																		spread(objForKV(object_["spec", "jobTemplate", "spec", "template"], { key_, template2 -> onlyIf(ne(key_, "spec"), obj(
																				key(key_) to template2,
																			)) })),
																		"spec" to scheduled.with(obj(
																			spec to object_["spec", "jobTemplate", "spec", "template", "spec"],
																		)),
																	),
																),
															),
														),
													)),
												),
												If(and(or(or(object_["spec"].isUnset(), object_["spec", "template"].isUnset()), object_["spec", "template", "spec"].isUnset()), or(or(or(or(object_["spec"].isUnset(), object_["spec", "jobTemplate"].isUnset()), object_["spec", "jobTemplate", "spec"].isUnset()), object_["spec", "jobTemplate", "spec", "template"].isUnset()), object_["spec", "jobTemplate", "spec", "template", "spec"].isUnset()))) to obj(
													spread(object_),
												),
											) }),
									),
								),
							),
							"traits" to list.concat(arr(
								arr(
									onlyIf(component["traits"].isSet(), listFor(component["traits"], { trait2 -> onlyIf(and(ne(trait2["type"], "affinity"), ne(trait2["type"], "scheduling")), trait2) })),
								),
								arr(
									obj(
										"type" to "affinity",
										"properties" to given,
									),
								),
							)),
						)),
					),
				) }),
		),
	),
	description = "Universal pod scheduling trait (nodeSelector, affinity, tolerations, …). Patches workloads with spec.template, helmchart chart resources, and when the component output is an Application (type: addon / type: crate) upserts itself onto that Application's components and overlays auxiliary controller Deployments. Trait fields overlay any values already present.",
	labels = obj(
		"ui-hidden" to "true",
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
			optional("operator") to oneOf("Exists").default("Equal"),
			optional("value") to stringType,
			optional("effect") to enumType("NoSchedule", "PreferNoSchedule", "NoExecute"),
			optional("tolerationSeconds") to marked(intType).usage("Specify the period of time the toleration"),
		))).describe("Standard Kubernetes tolerations; overlays any existing tolerations").optional(),
		"schedulerName" to t.string().describe("Name of the scheduler to use").optional(),
		"priorityClassName" to t.string().describe("PriorityClass name for the pod").optional(),
		"topologySpreadConstraints" to paramOf(listType(obj(
			"maxSkew" to marked(intType.min(1)).comment("Kubernetes rejects maxSkew < 1"),
			"topologyKey" to stringType,
			"whenUnsatisfiable" to oneOf("ScheduleAnyway").default("DoNotSchedule"),
			optional("labelSelector") to labelSelector,
			optional("minDomains") to marked(intType.min(1)).comment("Kubernetes rejects minDomains < 1; only meaningful with DoNotSchedule"),
			optional("matchLabelKeys") to listType(stringType),
			optional("nodeAffinityPolicy") to oneOf("Ignore").default("Honor"),
			optional("nodeTaintsPolicy") to oneOf("Ignore").default("Honor"),
		))).describe("Standard Kubernetes topologySpreadConstraints; overlays any existing constraints").optional(),
	)),
	podDisruptive = true,
	// "*" so helmchart, type: addon, and type: crate (Application primary) can carry the trait.
	appliesTo = arr(
		"*",
	),
	// Trait fields overlay chart values / prior specs (author intent wins).
	patch = marked(obj(
		If(and(ctx["output", "spec"].isSet(), ctx["output", "spec", "template"].isSet())) to obj(
			"spec" to obj(
				"template" to obj(
					"spec" to podSpec,
				),
			),
		),
		If(and(and(and(ctx["output", "spec"].isSet(), ctx["output", "spec", "jobTemplate"].isSet()), ctx["output", "spec", "jobTemplate", "spec"].isSet()), ctx["output", "spec", "jobTemplate", "spec", "template"].isSet())) to obj(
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
		If(and(and(eq(ctx["output", "kind"], "Application"), ctx["output", "spec"].isSet()), ctx["output", "spec", "components"].isSet())) to obj(
			"spec" to obj(
				"components" to field(scheduleAppComponents.with(obj(
					"components" to ctx["output", "spec", "components"],
				)), "out"),
			),
		),
	)).patchStrategy("jsonMergePatch"),
	// Overlay the same fields onto every auxiliary that has a pod template
	// (helmchart chart resources, CronJobs) and onto Application auxiliaries (rare).
	// Named keys must match context.outputs.
	patchOutputs = marked(obj(
		spread(objForKV(ctx["outputs"], { key_, output2 -> obj(
				If(and(output2["spec"].isSet(), output2["spec", "template"].isSet())) to obj(
					key(key_) to obj(
						"spec" to obj(
							"template" to obj(
								"spec" to podSpec,
							),
						),
					),
				),
				If(and(and(and(output2["spec"].isSet(), output2["spec", "jobTemplate"].isSet()), output2["spec", "jobTemplate", "spec"].isSet()), output2["spec", "jobTemplate", "spec", "template"].isSet())) to obj(
					key(key_) to obj(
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
				),
				If(and(and(eq(output2["kind"], "Application"), output2["spec"].isSet()), output2["spec", "components"].isSet())) to obj(
					key(key_) to obj(
						"spec" to obj(
							"components" to field(scheduleAppComponents.with(obj(
								"components" to output2["spec", "components"],
							)), "out"),
						),
					),
				),
			) })),
	)).patchStrategy("jsonMergePatch"),
)
