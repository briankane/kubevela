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
private val name_ = local("name")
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
			"skip" to or(eq(type, "raw"), and(eq(type, "k8s-objects"), or(strings.hasSuffix(name_, "-ns"), strings.hasSuffix(name_, "-namespace")))),
		),
		// The pod affinity rules in Kubernetes' spelling.
		podAffinity to obj(
			rules to podAffinityRules,
			If(rules["required"].isSet()) to obj(
				"requiredDuringSchedulingIgnoredDuringExecution" to arr(
					listFor(rules["required"], { k -> obj(
							embed() to objFor(arr(
								"labelSelector",
								"namespace",
								"namespaces",
							), { f -> onlyIf(at(k, f).isSet(), obj(
									key(f) to at(k, f),
								)) }),
							"topologyKey" to k["topologyKey"],
							If(k["namespaceSelector"].isSet()) to obj(
								"namespaceSelector" to k["namespaceSelector"],
							),
						) }),
				),
			),
			If(rules["preferred"].isSet()) to obj(
				"preferredDuringSchedulingIgnoredDuringExecution" to arr(
					listFor(rules["preferred"], { k -> obj(
							"weight" to k["weight"],
							"podAffinityTerm" to k["podAffinityTerm"],
						) }),
				),
			),
		),
	),
	more = obj(
		// The parameters the author set, which pass to the pod spec as they are.
		Let("given") to obj(
			embed() to objForKV(params, { k, p_ -> onlyIf(p_["value"].isSet(), obj(
					key(k) to p_["value"],
				)) }),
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
			embed() to objFor(passed, { k -> onlyIf(at(given, k).isSet(), obj(
					key(k) to at(given, k),
				)) }),
			If(not(given["affinity"].isSet())) to obj(
				If(given["podAffinity"].isSet()) to obj(
					"affinity" to obj(
						"podAffinity" to all(podAffinity, obj(
							rules to given["podAffinity"],
						)),
					),
				),
				If(given["podAntiAffinity"].isSet()) to obj(
					"affinity" to obj(
						"podAntiAffinity" to all(podAffinity, obj(
							rules to given["podAntiAffinity"],
						)),
					),
				),
				If(given["nodeAffinity"].isSet()) to obj(
					"affinity" to obj(
						"nodeAffinity" to obj(
							If(given["nodeAffinity"]["required"].isSet()) to obj(
								"requiredDuringSchedulingIgnoredDuringExecution" to obj(
									"nodeSelectorTerms" to arr(
										listFor(given["nodeAffinity"]["required"]["nodeSelectorTerms"], { k -> obj(
												embed() to objFor(arr(
													"matchExpressions",
													"matchFields",
												), { f -> onlyIf(at(k, f).isSet(), obj(
														key(f) to at(k, f),
													)) }),
											) }),
									),
								),
							),
							If(given["nodeAffinity"]["preferred"].isSet()) to obj(
								"preferredDuringSchedulingIgnoredDuringExecution" to arr(
									listFor(given["nodeAffinity"]["preferred"], { k -> obj(
											"weight" to k["weight"],
											"preference" to k["preference"],
										) }),
								),
							),
						),
					),
				),
			),
			If(given["tolerations"].isSet()) to obj(
				"tolerations" to arr(
					listFor(given["tolerations"], { k -> obj(
							embed() to objFor(arr(
								"key",
								"effect",
								"value",
								"tolerationSeconds",
							), { f -> onlyIf(at(k, f).isSet(), obj(
									key(f) to at(k, f),
								)) }),
							If(k["operator"].isSet()) to obj(
								"operator" to fmt("{}", k["operator"]),
							),
							If(not(k["operator"].isSet())) to obj(
								"operator" to "equal",
							),
						) }),
				),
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
			embed() to objForKV(spec, { k, v_ -> onlyIf(not(list.contains(schedKeys, k)), obj(
					key(k) to v_,
				)) }),
			embed() to podSpec,
		),
		// For Application outputs (type: addon / type: module):
		// 1) upsert this affinity trait onto each non-skipped component so child
		//    workloads (webservice, helmchart, nested module, …) honor it;
		// 2) overlay PodSpec fields onto any k8s-objects that already embed a
		//    pod template (module aux controllers).
		Let("scheduleAppComponents") to obj(
			"components" to anyType,
			"out" to arr(
				listFor(components, { c -> obj(
						If(field(all(skipScheduling, obj(
							"name" to c["name"],
							"type" to c["type"],
						)), "skip")) to obj(
							embed() to c,
						),
						If(not(field(all(skipScheduling, obj(
							"name" to c["name"],
							"type" to c["type"],
						)), "skip"))) to obj(
							embed() to obj(
								embed() to objForKV(c, { k, v_ -> onlyIf(and(ne(k, "traits"), ne(k, "properties")), obj(
										key(k) to v_,
									)) }),
								If(c["properties"].isSet()) to obj(
									"properties" to obj(
										embed() to objForKV(c["properties"], { k, v_ -> onlyIf(ne(k, "objects"), obj(
												key(k) to v_,
											)) }),
										If(c["properties"]["objects"].isSet()) to obj(
											"objects" to arr(
												listFor(c["properties"]["objects"], { o -> obj(
														If(and(and(o["spec"].isSet(), o["spec"]["template"].isSet()), o["spec"]["template"]["spec"].isSet())) to obj(
															embed() to obj(
																embed() to objForKV(o, { k, v_ -> onlyIf(ne(k, "spec"), obj(
																		key(k) to v_,
																	)) }),
																"spec" to obj(
																	embed() to objForKV(o["spec"], { k, v_ -> onlyIf(ne(k, "template"), obj(
																			key(k) to v_,
																		)) }),
																	"template" to obj(
																		embed() to objForKV(o["spec"]["template"], { k, v_ -> onlyIf(ne(k, "spec"), obj(
																				key(k) to v_,
																			)) }),
																		"spec" to all(scheduled, obj(
																			spec to o["spec"]["template"]["spec"],
																		)),
																	),
																),
															),
														),
														If(and(and(and(and(o["spec"].isSet(), o["spec"]["jobTemplate"].isSet()), o["spec"]["jobTemplate"]["spec"].isSet()), o["spec"]["jobTemplate"]["spec"]["template"].isSet()), o["spec"]["jobTemplate"]["spec"]["template"]["spec"].isSet())) to obj(
															embed() to obj(
																embed() to objForKV(o, { k, v_ -> onlyIf(ne(k, "spec"), obj(
																		key(k) to v_,
																	)) }),
																"spec" to obj(
																	embed() to objForKV(o["spec"], { k, v_ -> onlyIf(ne(k, "jobTemplate"), obj(
																			key(k) to v_,
																		)) }),
																	"jobTemplate" to obj(
																		embed() to objForKV(o["spec"]["jobTemplate"], { k, v_ -> onlyIf(ne(k, "spec"), obj(
																				key(k) to v_,
																			)) }),
																		"spec" to obj(
																			embed() to objForKV(o["spec"]["jobTemplate"]["spec"], { k, v_ -> onlyIf(ne(k, "template"), obj(
																					key(k) to v_,
																				)) }),
																			"template" to obj(
																				embed() to objForKV(o["spec"]["jobTemplate"]["spec"]["template"], { k, v_ -> onlyIf(ne(k, "spec"), obj(
																						key(k) to v_,
																					)) }),
																				"spec" to all(scheduled, obj(
																					spec to o["spec"]["jobTemplate"]["spec"]["template"]["spec"],
																				)),
																			),
																		),
																	),
																),
															),
														),
														If(and(or(or(not(o["spec"].isSet()), not(o["spec"]["template"].isSet())), not(o["spec"]["template"]["spec"].isSet())), or(or(or(or(not(o["spec"].isSet()), not(o["spec"]["jobTemplate"].isSet())), not(o["spec"]["jobTemplate"]["spec"].isSet())), not(o["spec"]["jobTemplate"]["spec"]["template"].isSet())), not(o["spec"]["jobTemplate"]["spec"]["template"]["spec"].isSet())))) to obj(
															embed() to o,
														),
													) }),
											),
										),
									),
								),
								"traits" to list.concat(arr(
									arr(
										onlyIf(c["traits"].isSet(), listFor(c["traits"], { t_ -> onlyIf(and(ne(t_["type"], "affinity"), ne(t_["type"], "scheduling")), t_) })),
									),
									arr(
										obj(
											"type" to "affinity",
											"properties" to given,
										),
									),
								)),
							),
						),
					) }),
			),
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
				"components" to field(all(scheduleAppComponents, obj(
					"components" to ctx["output"]["spec"]["components"],
				)), "out"),
			),
		),
	),
	// Overlay the same fields onto every auxiliary that has a pod template
	// (helmchart chart resources, CronJobs) and onto Application auxiliaries (rare).
	// Named keys must match context.outputs.
	patchOutputs = obj(
		embed() to objForKV(ctx["outputs"], { name, o -> obj(
				If(and(o["spec"].isSet(), o["spec"]["template"].isSet())) to obj(
					key(name) to obj(
						"spec" to obj(
							"template" to obj(
								"spec" to podSpec,
							),
						),
					),
				),
				If(and(and(and(o["spec"].isSet(), o["spec"]["jobTemplate"].isSet()), o["spec"]["jobTemplate"]["spec"].isSet()), o["spec"]["jobTemplate"]["spec"]["template"].isSet())) to obj(
					key(name) to obj(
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
				If(and(and(eq(o["kind"], "Application"), o["spec"].isSet()), o["spec"]["components"].isSet())) to obj(
					key(name) to obj(
						"spec" to obj(
							"components" to field(all(scheduleAppComponents, obj(
								"components" to o["spec"]["components"],
							)), "out"),
						),
					),
				),
			) }),
	),
)
