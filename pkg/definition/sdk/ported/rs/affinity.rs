// affinity, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// affinity publishes affinity.
pub fn affinity() -> String {
	let affinityRules = def("AffinityRules");
	let labelSelector = def("LabelSelector");
	let nodeSelectorReq = def("NodeSelectorReq");
	let nodeSelectorTerm = def("NodeSelectorTerm");
	let podAffinity = def("PodAffinity");
	let podAffinityRules = def("PodAffinityRules");
	let podAffinityTerm = def("PodAffinityTerm");
	let skipScheduling = def("SkipScheduling");
	let rules = def("rules");
	let spec = def("spec");
	let components = local("components");
	let given = local("given");
	let name = local("name");
	let params = local("params");
	let passed = local("passed");
	let podSpec = local("podSpec");
	let schedKeys = local("schedKeys");
	let scheduleAppComponents = local("scheduleAppComponents");
	let scheduled = local("scheduled");
	let type_ = local("type");
	TraitDefinition {
		name: "affinity",
		helpers: Some(obj! {
			labelSelector => obj! {
				optional("matchLabels") => map_type(string_type()),
				optional("matchExpressions") => list_type(obj! {
					"key" => string_type(),
					"operator" => one_of!("NotIn", "Exists", "DoesNotExist").default("In"),
					optional("values") => list_type(string_type()),
				}),
			},
			podAffinityTerm => obj! {
				optional("labelSelector") => labelSelector.clone(),
				optional("namespace") => string_type(),
				optional("namespaces") => list_type(string_type()),
				"topologyKey" => string_type(),
				optional("namespaceSelector") => labelSelector.clone(),
			},
			// Pod affinity or anti-affinity rules, as the trait takes them.
			podAffinityRules => obj! {
				optional("required") => list_type(podAffinityTerm.clone()),
				optional("preferred") => list_type(obj! {
					"weight" => int_type().min(1).max(100),
					"podAffinityTerm" => podAffinityTerm.clone(),
				}),
			},
			nodeSelectorReq => obj! {
				"key" => string_type(),
				"operator" => one_of!("NotIn", "Exists", "DoesNotExist", "Gt", "Lt").default("In"),
				optional("values") => list_type(string_type()),
			},
			nodeSelectorTerm => obj! {
				optional("matchExpressions") => list_type(nodeSelectorReq.clone()),
				optional("matchFields") => list_type(nodeSelectorReq.clone()),
			},
			// Named type so SDK gen-api emits AffinityRules, not Affinity (which would clash with the Affinity() constructor).
			affinityRules => obj! {
				optional("nodeAffinity") => object_type(),
				optional("podAffinity") => object_type(),
				optional("podAntiAffinity") => object_type(),
			},
			// Namespace helpers are k8s-objects named *-ns / *-namespace (addon
			// convention). A webservice named backend-ns is not skipped. raw is skipped.
			skipScheduling => obj! {
				"name" => string_type(),
				"type" => string_type(),
				"skip" => or(eq(type_.clone(), "raw"), and(eq(type_.clone(), "k8s-objects"), or(strings::has_suffix(name.clone(), "-ns"), strings::has_suffix(name.clone(), "-namespace")))),
			},
			// The pod affinity rules in Kubernetes' spelling.
			podAffinity => obj! {
				rules => podAffinityRules.clone(),
				If(rules.get("required").is_set()) => obj! {
					"requiredDuringSchedulingIgnoredDuringExecution" => list_for(rules.get("required"), |required2| obj! {
							..obj_for(arr![
								"labelSelector",
								"namespace",
								"namespaces",
							], |item| only_if(at(required2.clone(), item.clone()).is_set(), obj! {
									key(item.clone()) => at(required2.clone(), item.clone()),
								})),
							"topologyKey" => required2.get("topologyKey"),
							If(required2.get("namespaceSelector").is_set()) => obj! {
								"namespaceSelector" => required2.get("namespaceSelector"),
							},
						}),
				},
				If(rules.get("preferred").is_set()) => obj! {
					"preferredDuringSchedulingIgnoredDuringExecution" => list_for(rules.get("preferred"), |preferred2| obj! {
							"weight" => preferred2.get("weight"),
							"podAffinityTerm" => preferred2.get("podAffinityTerm"),
						}),
				},
			},
		}.into_value()),
		more: obj! {
			// The parameters the author set, which pass to the pod spec as they are.
			Let("given") => obj! {
				..obj_for_kv(params.clone(), |key_, param| only_if(param.get("value").is_set(), obj! {
						key(key_.clone()) => param.get("value"),
					})),
			},
			Let("passed") => arr![
				"nodeSelector",
				"affinity",
				"schedulerName",
				"priorityClassName",
				"topologySpreadConstraints",
			],
			// Shared PodSpec scheduling fields. Applied to the primary workload via patch
			// and to every auxiliary with a pod template via patchOutputs (helmchart
			// helm-resource-N, etc.). Trait fields overlay chart values / prior specs.
			Let("podSpec") => obj! {
				..obj_for(passed.clone(), |passed2| only_if(at(given.clone(), passed2.clone()).is_set(), obj! {
						key(passed2.clone()) => at(given.clone(), passed2.clone()),
					})),
				If(given.get("affinity").is_unset()) => obj! {
					If(given.get("podAffinity").is_set()) => obj! {
						"affinity" => obj! {
							"podAffinity" => podAffinity.clone().with(obj! {
								rules => given.get("podAffinity"),
							}),
						},
					},
					If(given.get("podAntiAffinity").is_set()) => obj! {
						"affinity" => obj! {
							"podAntiAffinity" => podAffinity.clone().with(obj! {
								rules => given.get("podAntiAffinity"),
							}),
						},
					},
					If(given.get("nodeAffinity").is_set()) => obj! {
						"affinity" => obj! {
							"nodeAffinity" => obj! {
								If(given.get(["nodeAffinity", "required"]).is_set()) => obj! {
									"requiredDuringSchedulingIgnoredDuringExecution" => obj! {
										"nodeSelectorTerms" => list_for(given.get(["nodeAffinity", "required", "nodeSelectorTerms"]), |nodeSelectorTerm2| obj! {
												..obj_for(arr![
													"matchExpressions",
													"matchFields",
												], |item| only_if(at(nodeSelectorTerm2.clone(), item.clone()).is_set(), obj! {
														key(item.clone()) => at(nodeSelectorTerm2.clone(), item.clone()),
													})),
											}),
									},
								},
								If(given.get(["nodeAffinity", "preferred"]).is_set()) => obj! {
									"preferredDuringSchedulingIgnoredDuringExecution" => list_for(given.get(["nodeAffinity", "preferred"]), |preferred2| obj! {
											"weight" => preferred2.get("weight"),
											"preference" => preferred2.get("preference"),
										}),
								},
							},
						},
					},
				},
				If(given.get("tolerations").is_set()) => obj! {
					"tolerations" => list_for(given.get("tolerations"), |toleration| obj! {
							..obj_for(arr![
								"key",
								"effect",
								"value",
								"tolerationSeconds",
							], |item| only_if(at(toleration.clone(), item.clone()).is_set(), obj! {
									key(item.clone()) => at(toleration.clone(), item.clone()),
								})),
							If(toleration.get("operator").is_set()) => obj! {
								"operator" => fmt!("{}", toleration.get("operator")),
							},
							If(toleration.get("operator").is_unset()) => obj! {
								"operator" => "Equal",
							},
						}),
				},
			},
			// PodSpec scheduling keys the trait may overlay; dropped from an embedded
			// object before podSpec is applied so CUE does not conflict with prior values.
			Let("schedKeys") => arr![
				"nodeSelector",
				"affinity",
				"tolerations",
				"schedulerName",
				"priorityClassName",
				"topologySpreadConstraints",
			],
			// A pod spec with the scheduling keys replaced by the trait's.
			Let("scheduled") => obj! {
				spec => object_type(),
				..obj_for_kv(spec.clone(), |key_, item| only_if(not(list::contains(schedKeys.clone(), key_.clone())), obj! {
						key(key_.clone()) => item.clone(),
					})),
				..podSpec.clone(),
			},
			// For Application outputs (type: addon / type: crate):
			// 1) upsert this affinity trait onto each non-skipped component so child
			//    workloads (webservice, helmchart, nested crate, …) honor it;
			// 2) overlay PodSpec fields onto any k8s-objects that already embed a
			//    pod template (crate aux controllers).
			Let("scheduleAppComponents") => obj! {
				"components" => any_type(),
				"out" => list_for(components.clone(), |component| obj! {
						If(field!(skipScheduling.clone().with(obj! {
							"name" => component.get("name"),
							"type" => component.get("type"),
						}), "skip")) => obj! {
							..component.clone(),
						},
						If(not(field!(skipScheduling.clone().with(obj! {
							"name" => component.get("name"),
							"type" => component.get("type"),
						}), "skip"))) => obj! {
							..obj! {
								..obj_for_kv(component.clone(), |key_, component2| only_if(and(ne(key_.clone(), "traits"), ne(key_.clone(), "properties")), obj! {
										key(key_.clone()) => component2.clone(),
									})),
								If(component.get("properties").is_set()) => obj! {
									"properties" => obj! {
										..obj_for_kv(component.get("properties"), |key_, property| only_if(ne(key_.clone(), "objects"), obj! {
												key(key_.clone()) => property.clone(),
											})),
										If(component.get(["properties", "objects"]).is_set()) => obj! {
											"objects" => list_for(component.get(["properties", "objects"]), |object| obj! {
													If(and(and(object.get("spec").is_set(), object.get(["spec", "template"]).is_set()), object.get(["spec", "template", "spec"]).is_set())) => obj! {
														..obj! {
															..obj_for_kv(object.clone(), |key_, object2| only_if(ne(key_.clone(), "spec"), obj! {
																	key(key_.clone()) => object2.clone(),
																})),
															"spec" => obj! {
																..obj_for_kv(object.get("spec"), |key_, item| only_if(ne(key_.clone(), "template"), obj! {
																		key(key_.clone()) => item.clone(),
																	})),
																"template" => obj! {
																	..obj_for_kv(object.get(["spec", "template"]), |key_, template2| only_if(ne(key_.clone(), "spec"), obj! {
																			key(key_.clone()) => template2.clone(),
																		})),
																	"spec" => scheduled.clone().with(obj! {
																		spec => object.get(["spec", "template", "spec"]),
																	}),
																},
															},
														},
													},
													If(and(and(and(and(object.get("spec").is_set(), object.get(["spec", "jobTemplate"]).is_set()), object.get(["spec", "jobTemplate", "spec"]).is_set()), object.get(["spec", "jobTemplate", "spec", "template"]).is_set()), object.get(["spec", "jobTemplate", "spec", "template", "spec"]).is_set())) => obj! {
														..obj! {
															..obj_for_kv(object.clone(), |key_, object2| only_if(ne(key_.clone(), "spec"), obj! {
																	key(key_.clone()) => object2.clone(),
																})),
															"spec" => obj! {
																..obj_for_kv(object.get("spec"), |key_, item| only_if(ne(key_.clone(), "jobTemplate"), obj! {
																		key(key_.clone()) => item.clone(),
																	})),
																"jobTemplate" => obj! {
																	..obj_for_kv(object.get(["spec", "jobTemplate"]), |key_, jobTemplate2| only_if(ne(key_.clone(), "spec"), obj! {
																			key(key_.clone()) => jobTemplate2.clone(),
																		})),
																	"spec" => obj! {
																		..obj_for_kv(object.get(["spec", "jobTemplate", "spec"]), |key_, item| only_if(ne(key_.clone(), "template"), obj! {
																				key(key_.clone()) => item.clone(),
																			})),
																		"template" => obj! {
																			..obj_for_kv(object.get(["spec", "jobTemplate", "spec", "template"]), |key_, template2| only_if(ne(key_.clone(), "spec"), obj! {
																					key(key_.clone()) => template2.clone(),
																				})),
																			"spec" => scheduled.clone().with(obj! {
																				spec => object.get(["spec", "jobTemplate", "spec", "template", "spec"]),
																			}),
																		},
																	},
																},
															},
														},
													},
													If(and(or(or(object.get("spec").is_unset(), object.get(["spec", "template"]).is_unset()), object.get(["spec", "template", "spec"]).is_unset()), or(or(or(or(object.get("spec").is_unset(), object.get(["spec", "jobTemplate"]).is_unset()), object.get(["spec", "jobTemplate", "spec"]).is_unset()), object.get(["spec", "jobTemplate", "spec", "template"]).is_unset()), object.get(["spec", "jobTemplate", "spec", "template", "spec"]).is_unset()))) => obj! {
														..object.clone(),
													},
												}),
										},
									},
								},
								"traits" => list::concat(arr![
									arr![
										only_if(component.get("traits").is_set(), list_for(component.get("traits"), |trait2| only_if(and(ne(trait2.get("type"), "affinity"), ne(trait2.get("type"), "scheduling")), trait2.clone()))),
									],
									arr![
										obj! {
											"type" => "affinity",
											"properties" => given.clone(),
										},
									],
								]),
							},
						},
					}),
			},
		},
		description: "Universal pod scheduling trait (nodeSelector, affinity, tolerations, …). Patches workloads with spec.template, helmchart chart resources, and when the component output is an Application (type: addon / type: crate) upserts itself onto that Application's components and overlays auxiliary controller Deployments. Trait fields overlay any values already present.".into(),
		labels: obj! {
			"ui-hidden" => "true",
		}.into(),
		params: decl(obj! {
			"nodeSelector" => param_of(map_type(string_type())).describe("Standard Kubernetes nodeSelector; overlays any existing nodeSelector (e.g. from Helm values)").optional(),
			"affinity" => param_of(affinityRules.clone()).describe("Raw Kubernetes affinity object. When set, used as-is and takes precedence over the wrapped podAffinity/podAntiAffinity/nodeAffinity fields below.").optional(),
			"podAffinity" => param_of(podAffinityRules.clone()).describe("Specify the pod affinity scheduling rules (ignored when affinity is set)").optional(),
			"podAntiAffinity" => param_of(podAffinityRules.clone()).describe("Specify the pod anti-affinity scheduling rules (ignored when affinity is set)").optional(),
			"nodeAffinity" => param_of(obj! {
			optional("required") => obj! {
				"nodeSelectorTerms" => list_type(nodeSelectorTerm.clone()),
			},
			optional("preferred") => list_type(obj! {
				"weight" => int_type().min(1).max(100),
				"preference" => nodeSelectorTerm.clone(),
			}),
		}).describe("Specify the node affinity scheduling rules (ignored when affinity is set)").optional(),
			"tolerations" => param_of(list_type(obj! {
			optional("key") => string_type(),
			optional("operator") => one_of!("Exists").default("Equal"),
			optional("value") => string_type(),
			optional("effect") => enum_type!("NoSchedule", "PreferNoSchedule", "NoExecute"),
			optional("tolerationSeconds") => marked(int_type()).usage("Specify the period of time the toleration"),
		})).describe("Standard Kubernetes tolerations; overlays any existing tolerations").optional(),
			"schedulerName" => t::string().describe("Name of the scheduler to use").optional(),
			"priorityClassName" => t::string().describe("PriorityClass name for the pod").optional(),
			"topologySpreadConstraints" => param_of(list_type(obj! {
			"maxSkew" => marked(int_type().min(1)).comment("Kubernetes rejects maxSkew < 1"),
			"topologyKey" => string_type(),
			"whenUnsatisfiable" => one_of!("ScheduleAnyway").default("DoNotSchedule"),
			optional("labelSelector") => labelSelector.clone(),
			optional("minDomains") => marked(int_type().min(1)).comment("Kubernetes rejects minDomains < 1; only meaningful with DoNotSchedule"),
			optional("matchLabelKeys") => list_type(string_type()),
			optional("nodeAffinityPolicy") => one_of!("Ignore").default("Honor"),
			optional("nodeTaintsPolicy") => one_of!("Ignore").default("Honor"),
		})).describe("Standard Kubernetes topologySpreadConstraints; overlays any existing constraints").optional(),
		}).into(),
		pod_disruptive: true.into(),
		// "*" so helmchart, type: addon, and type: crate (Application primary) can carry the trait.
		applies_to: arr![
			"*",
		].into(),
		// Trait fields overlay chart values / prior specs (author intent wins).
		patch: marked(obj! {
			If(and(ctx().get(["output", "spec"]).is_set(), ctx().get(["output", "spec", "template"]).is_set())) => obj! {
				"spec" => obj! {
					"template" => obj! {
						"spec" => podSpec.clone(),
					},
				},
			},
			If(and(and(and(ctx().get(["output", "spec"]).is_set(), ctx().get(["output", "spec", "jobTemplate"]).is_set()), ctx().get(["output", "spec", "jobTemplate", "spec"]).is_set()), ctx().get(["output", "spec", "jobTemplate", "spec", "template"]).is_set())) => obj! {
				"spec" => obj! {
					"jobTemplate" => obj! {
						"spec" => obj! {
							"template" => obj! {
								"spec" => podSpec.clone(),
							},
						},
					},
				},
			},
			If(and(and(eq(ctx().get(["output", "kind"]), "Application"), ctx().get(["output", "spec"]).is_set()), ctx().get(["output", "spec", "components"]).is_set())) => obj! {
				"spec" => obj! {
					"components" => field!(scheduleAppComponents.clone().with(obj! {
						"components" => ctx().get(["output", "spec", "components"]),
					}), "out"),
				},
			},
		}).patch_strategy("jsonMergePatch").into(),
		// Overlay the same fields onto every auxiliary that has a pod template
		// (helmchart chart resources, CronJobs) and onto Application auxiliaries (rare).
		// Named keys must match context.outputs.
		patch_outputs: marked(obj! {
			..obj_for_kv(ctx().get("outputs"), |key_, output2| obj! {
					If(and(output2.get("spec").is_set(), output2.get(["spec", "template"]).is_set())) => obj! {
						key(key_.clone()) => obj! {
							"spec" => obj! {
								"template" => obj! {
									"spec" => podSpec.clone(),
								},
							},
						},
					},
					If(and(and(and(output2.get("spec").is_set(), output2.get(["spec", "jobTemplate"]).is_set()), output2.get(["spec", "jobTemplate", "spec"]).is_set()), output2.get(["spec", "jobTemplate", "spec", "template"]).is_set())) => obj! {
						key(key_.clone()) => obj! {
							"spec" => obj! {
								"jobTemplate" => obj! {
									"spec" => obj! {
										"template" => obj! {
											"spec" => podSpec.clone(),
										},
									},
								},
							},
						},
					},
					If(and(and(eq(output2.get("kind"), "Application"), output2.get("spec").is_set()), output2.get(["spec", "components"]).is_set())) => obj! {
						key(key_.clone()) => obj! {
							"spec" => obj! {
								"components" => field!(scheduleAppComponents.clone().with(obj! {
									"components" => output2.get(["spec", "components"]),
								}), "out"),
							},
						},
					},
				}),
		}).patch_strategy("jsonMergePatch").into(),
		..Default::default()
	}
	.publish()
}
