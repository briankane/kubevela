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
	let name_ = local("name");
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
				"skip" => or(eq(type_.clone(), "raw"), and(eq(type_.clone(), "k8s-objects"), or(strings::has_suffix(name_.clone(), "-ns"), strings::has_suffix(name_.clone(), "-namespace")))),
			},
			// The pod affinity rules in Kubernetes' spelling.
			podAffinity => obj! {
				rules => podAffinityRules.clone(),
				If(rules.get("required").is_set()) => obj! {
					"requiredDuringSchedulingIgnoredDuringExecution" => arr![
						list_for(rules.get("required"), |k| obj! {
								embed() => obj_for(arr![
									"labelSelector",
									"namespace",
									"namespaces",
								], |f| only_if(at(k.clone(), f.clone()).is_set(), obj! {
										key(f.clone()) => at(k.clone(), f.clone()),
									})),
								"topologyKey" => k.get("topologyKey"),
								If(k.get("namespaceSelector").is_set()) => obj! {
									"namespaceSelector" => k.get("namespaceSelector"),
								},
							}),
					],
				},
				If(rules.get("preferred").is_set()) => obj! {
					"preferredDuringSchedulingIgnoredDuringExecution" => arr![
						list_for(rules.get("preferred"), |k| obj! {
								"weight" => k.get("weight"),
								"podAffinityTerm" => k.get("podAffinityTerm"),
							}),
					],
				},
			},
		}.into_value()),
		more: obj! {
			// The parameters the author set, which pass to the pod spec as they are.
			Let("given") => obj! {
				embed() => obj_for_kv(params.clone(), |k, p_| only_if(p_.get("value").is_set(), obj! {
						key(k.clone()) => p_.get("value"),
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
				embed() => obj_for(passed.clone(), |k| only_if(at(given.clone(), k.clone()).is_set(), obj! {
						key(k.clone()) => at(given.clone(), k.clone()),
					})),
				If(not(given.get("affinity").is_set())) => obj! {
					If(given.get("podAffinity").is_set()) => obj! {
						"affinity" => obj! {
							"podAffinity" => all!(podAffinity.clone(), obj! {
								rules => given.get("podAffinity"),
							}),
						},
					},
					If(given.get("podAntiAffinity").is_set()) => obj! {
						"affinity" => obj! {
							"podAntiAffinity" => all!(podAffinity.clone(), obj! {
								rules => given.get("podAntiAffinity"),
							}),
						},
					},
					If(given.get("nodeAffinity").is_set()) => obj! {
						"affinity" => obj! {
							"nodeAffinity" => obj! {
								If(given.get("nodeAffinity").get("required").is_set()) => obj! {
									"requiredDuringSchedulingIgnoredDuringExecution" => obj! {
										"nodeSelectorTerms" => arr![
											list_for(given.get("nodeAffinity").get("required").get("nodeSelectorTerms"), |k| obj! {
													embed() => obj_for(arr![
														"matchExpressions",
														"matchFields",
													], |f| only_if(at(k.clone(), f.clone()).is_set(), obj! {
															key(f.clone()) => at(k.clone(), f.clone()),
														})),
												}),
										],
									},
								},
								If(given.get("nodeAffinity").get("preferred").is_set()) => obj! {
									"preferredDuringSchedulingIgnoredDuringExecution" => arr![
										list_for(given.get("nodeAffinity").get("preferred"), |k| obj! {
												"weight" => k.get("weight"),
												"preference" => k.get("preference"),
											}),
									],
								},
							},
						},
					},
				},
				If(given.get("tolerations").is_set()) => obj! {
					"tolerations" => arr![
						list_for(given.get("tolerations"), |k| obj! {
								embed() => obj_for(arr![
									"key",
									"effect",
									"value",
									"tolerationSeconds",
								], |f| only_if(at(k.clone(), f.clone()).is_set(), obj! {
										key(f.clone()) => at(k.clone(), f.clone()),
									})),
								If(k.get("operator").is_set()) => obj! {
									"operator" => fmt!("{}", k.get("operator")),
								},
								If(not(k.get("operator").is_set())) => obj! {
									"operator" => "equal",
								},
							}),
					],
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
				embed() => obj_for_kv(spec.clone(), |k, v| only_if(not(list::contains(schedKeys.clone(), k.clone())), obj! {
						key(k.clone()) => v.clone(),
					})),
				embed() => podSpec.clone(),
			},
			// For Application outputs (type: addon / type: module):
			// 1) upsert this affinity trait onto each non-skipped component so child
			//    workloads (webservice, helmchart, nested module, …) honor it;
			// 2) overlay PodSpec fields onto any k8s-objects that already embed a
			//    pod template (module aux controllers).
			Let("scheduleAppComponents") => obj! {
				"components" => any_type(),
				"out" => arr![
					list_for(components.clone(), |c| obj! {
							If(field!(all!(skipScheduling.clone(), obj! {
								"name" => c.get("name"),
								"type" => c.get("type"),
							}), "skip")) => obj! {
								embed() => c.clone(),
							},
							If(not(field!(all!(skipScheduling.clone(), obj! {
								"name" => c.get("name"),
								"type" => c.get("type"),
							}), "skip"))) => obj! {
								embed() => obj! {
									embed() => obj_for_kv(c.clone(), |k, v| only_if(and(ne(k.clone(), "traits"), ne(k.clone(), "properties")), obj! {
											key(k.clone()) => v.clone(),
										})),
									If(c.get("properties").is_set()) => obj! {
										"properties" => obj! {
											embed() => obj_for_kv(c.get("properties"), |k, v| only_if(ne(k.clone(), "objects"), obj! {
													key(k.clone()) => v.clone(),
												})),
											If(c.get("properties").get("objects").is_set()) => obj! {
												"objects" => arr![
													list_for(c.get("properties").get("objects"), |o| obj! {
															If(and(and(o.get("spec").is_set(), o.get("spec").get("template").is_set()), o.get("spec").get("template").get("spec").is_set())) => obj! {
																embed() => obj! {
																	embed() => obj_for_kv(o.clone(), |k, v| only_if(ne(k.clone(), "spec"), obj! {
																			key(k.clone()) => v.clone(),
																		})),
																	"spec" => obj! {
																		embed() => obj_for_kv(o.get("spec"), |k, v| only_if(ne(k.clone(), "template"), obj! {
																				key(k.clone()) => v.clone(),
																			})),
																		"template" => obj! {
																			embed() => obj_for_kv(o.get("spec").get("template"), |k, v| only_if(ne(k.clone(), "spec"), obj! {
																					key(k.clone()) => v.clone(),
																				})),
																			"spec" => all!(scheduled.clone(), obj! {
																				spec => o.get("spec").get("template").get("spec"),
																			}),
																		},
																	},
																},
															},
															If(and(and(and(and(o.get("spec").is_set(), o.get("spec").get("jobTemplate").is_set()), o.get("spec").get("jobTemplate").get("spec").is_set()), o.get("spec").get("jobTemplate").get("spec").get("template").is_set()), o.get("spec").get("jobTemplate").get("spec").get("template").get("spec").is_set())) => obj! {
																embed() => obj! {
																	embed() => obj_for_kv(o.clone(), |k, v| only_if(ne(k.clone(), "spec"), obj! {
																			key(k.clone()) => v.clone(),
																		})),
																	"spec" => obj! {
																		embed() => obj_for_kv(o.get("spec"), |k, v| only_if(ne(k.clone(), "jobTemplate"), obj! {
																				key(k.clone()) => v.clone(),
																			})),
																		"jobTemplate" => obj! {
																			embed() => obj_for_kv(o.get("spec").get("jobTemplate"), |k, v| only_if(ne(k.clone(), "spec"), obj! {
																					key(k.clone()) => v.clone(),
																				})),
																			"spec" => obj! {
																				embed() => obj_for_kv(o.get("spec").get("jobTemplate").get("spec"), |k, v| only_if(ne(k.clone(), "template"), obj! {
																						key(k.clone()) => v.clone(),
																					})),
																				"template" => obj! {
																					embed() => obj_for_kv(o.get("spec").get("jobTemplate").get("spec").get("template"), |k, v| only_if(ne(k.clone(), "spec"), obj! {
																							key(k.clone()) => v.clone(),
																						})),
																					"spec" => all!(scheduled.clone(), obj! {
																						spec => o.get("spec").get("jobTemplate").get("spec").get("template").get("spec"),
																					}),
																				},
																			},
																		},
																	},
																},
															},
															If(and(or(or(not(o.get("spec").is_set()), not(o.get("spec").get("template").is_set())), not(o.get("spec").get("template").get("spec").is_set())), or(or(or(or(not(o.get("spec").is_set()), not(o.get("spec").get("jobTemplate").is_set())), not(o.get("spec").get("jobTemplate").get("spec").is_set())), not(o.get("spec").get("jobTemplate").get("spec").get("template").is_set())), not(o.get("spec").get("jobTemplate").get("spec").get("template").get("spec").is_set())))) => obj! {
																embed() => o.clone(),
															},
														}),
												],
											},
										},
									},
									"traits" => list::concat(arr![
										arr![
											only_if(c.get("traits").is_set(), list_for(c.get("traits"), |t_| only_if(and(ne(t_.get("type"), "affinity"), ne(t_.get("type"), "scheduling")), t_.clone()))),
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
				],
			},
			Doc("patch") => patch_strategy("jsonMergePatch"),
			Doc("patchOutputs") => patch_strategy("jsonMergePatch"),
		},
		description: "Universal pod scheduling trait (nodeSelector, affinity, tolerations, …). Patches workloads with spec.template, helmchart chart resources, and when the component output is an Application (type: addon / type: module) upserts itself onto that Application's components and overlays auxiliary controller Deployments. Trait fields overlay any values already present.".into(),
		labels: obj! {
			"ui-hidden" => "true",
		}.into(),
		pod_disruptive: true.into(),
		// "*" so helmchart, type: addon, and type: module (Application primary) can carry the trait.
		applies_to: arr![
			"*",
		].into(),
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
			optional("operator") => one_of!("Exists").default("equal"),
			optional("value") => string_type(),
			optional("effect") => enum_type!("NoSchedule", "PreferNoSchedule", "NoExecute"),
			Doc(optional("tolerationSeconds")) => usage("Specify the period of time the toleration"),
			optional("tolerationSeconds") => int_type(),
		})).describe("Standard Kubernetes tolerations; overlays any existing tolerations").optional(),
			"schedulerName" => t::string().describe("Name of the scheduler to use").optional(),
			"priorityClassName" => t::string().describe("PriorityClass name for the pod").optional(),
			"topologySpreadConstraints" => param_of(list_type(obj! {
			Doc("maxSkew") => "Kubernetes rejects maxSkew < 1",
			"maxSkew" => int_type().min(1),
			"topologyKey" => string_type(),
			"whenUnsatisfiable" => one_of!("ScheduleAnyway").default("DoNotSchedule"),
			optional("labelSelector") => labelSelector.clone(),
			Doc(optional("minDomains")) => "Kubernetes rejects minDomains < 1; only meaningful with DoNotSchedule",
			optional("minDomains") => int_type().min(1),
			optional("matchLabelKeys") => list_type(string_type()),
			optional("nodeAffinityPolicy") => one_of!("Ignore").default("Honor"),
			optional("nodeTaintsPolicy") => one_of!("Ignore").default("Honor"),
		})).describe("Standard Kubernetes topologySpreadConstraints; overlays any existing constraints").optional(),
		}).into(),
		// Trait fields overlay chart values / prior specs (author intent wins).
		patch: obj! {
			If(and(ctx().get("output").get("spec").is_set(), ctx().get("output").get("spec").get("template").is_set())) => obj! {
				"spec" => obj! {
					"template" => obj! {
						"spec" => podSpec.clone(),
					},
				},
			},
			If(and(and(and(ctx().get("output").get("spec").is_set(), ctx().get("output").get("spec").get("jobTemplate").is_set()), ctx().get("output").get("spec").get("jobTemplate").get("spec").is_set()), ctx().get("output").get("spec").get("jobTemplate").get("spec").get("template").is_set())) => obj! {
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
			If(and(and(eq(ctx().get("output").get("kind"), "Application"), ctx().get("output").get("spec").is_set()), ctx().get("output").get("spec").get("components").is_set())) => obj! {
				"spec" => obj! {
					"components" => field!(all!(scheduleAppComponents.clone(), obj! {
						"components" => ctx().get("output").get("spec").get("components"),
					}), "out"),
				},
			},
		}.into(),
		// Overlay the same fields onto every auxiliary that has a pod template
		// (helmchart chart resources, CronJobs) and onto Application auxiliaries (rare).
		// Named keys must match context.outputs.
		patch_outputs: obj! {
			embed() => obj_for_kv(ctx().get("outputs"), |name, o| obj! {
					If(and(o.get("spec").is_set(), o.get("spec").get("template").is_set())) => obj! {
						key(name.clone()) => obj! {
							"spec" => obj! {
								"template" => obj! {
									"spec" => podSpec.clone(),
								},
							},
						},
					},
					If(and(and(and(o.get("spec").is_set(), o.get("spec").get("jobTemplate").is_set()), o.get("spec").get("jobTemplate").get("spec").is_set()), o.get("spec").get("jobTemplate").get("spec").get("template").is_set())) => obj! {
						key(name.clone()) => obj! {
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
					If(and(and(eq(o.get("kind"), "Application"), o.get("spec").is_set()), o.get("spec").get("components").is_set())) => obj! {
						key(name.clone()) => obj! {
							"spec" => obj! {
								"components" => field!(all!(scheduleAppComponents.clone(), obj! {
									"components" => o.get("spec").get("components"),
								}), "out"),
							},
						},
					},
				}),
		}.into(),
		..Default::default()
	}
	.publish()
}
