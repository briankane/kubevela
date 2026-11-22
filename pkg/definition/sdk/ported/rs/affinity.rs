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
	let k = local("k");
	let podSpec = local("podSpec");
	let type_ = local("type");
	TraitDefinition {
		name: "affinity",
		imports: vec!["list", "strings"],
		helpers: Some(obj! {
			labelSelector => obj! {
				optional("matchLabels") => cue(r#"{
	[string]: string
}"#),
				optional("matchExpressions") => cue(r#"[...{
	key:      string
	operator: *"In" | "NotIn" | "Exists" | "DoesNotExist"
	values?: [...string]
}]"#),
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
				optional("required") => cue("[...#PodAffinityTerm]"),
				optional("preferred") => cue(r#"[...{
	weight:          int & >=1 & <=100
	podAffinityTerm: #PodAffinityTerm
}]"#),
			},
			nodeSelectorReq => obj! {
				"key" => string_type(),
				"operator" => cue("*\"In\" | \"NotIn\" | \"Exists\" | \"DoesNotExist\" | \"Gt\" | \"Lt\""),
				optional("values") => list_type(string_type()),
			},
			nodeSelectorTerm => obj! {
				optional("matchExpressions") => cue("[...#NodeSelectorReq]"),
				optional("matchFields") => cue("[...#NodeSelectorReq]"),
			},
			// Named type so SDK gen-api emits AffinityRules, not Affinity (which would clash with the Affinity() constructor).
			affinityRules => obj! {
				optional("nodeAffinity") => cue("{...}"),
				optional("podAffinity") => cue("{...}"),
				optional("podAntiAffinity") => cue("{...}"),
			},
			// Namespace helpers are k8s-objects named *-ns / *-namespace (addon
			// convention). A webservice named backend-ns is not skipped. raw is skipped.
			skipScheduling => obj! {
				"name" => string_type(),
				"type" => string_type(),
				"skip" => or(eq(type_.clone(), "raw"), and(eq(type_.clone(), "k8s-objects"), or(cue("strings.HasSuffix(name, \"-ns\")"), cue("strings.HasSuffix(name, \"-namespace\")")))),
			},
			// The pod affinity rules in Kubernetes' spelling.
			podAffinity => obj! {
				rules => podAffinityRules.clone(),
				If(rules.get("required").is_set()) => obj! {
					"requiredDuringSchedulingIgnoredDuringExecution" => cue(r#"[for k in #rules.required {
	for f in ["labelSelector", "namespace", "namespaces"] if k[f] != _|_ {(f): k[f]}
	topologyKey: k.topologyKey
	if k.namespaceSelector != _|_ {
		namespaceSelector: k.namespaceSelector
	}
}]"#),
				},
				If(rules.get("preferred").is_set()) => obj! {
					"preferredDuringSchedulingIgnoredDuringExecution" => arr![
						each(For("k", rules.get("preferred")), obj! {
							"weight" => k.get("weight"),
							"podAffinityTerm" => k.get("podAffinityTerm"),
						}),
					],
				},
			},
		}.into_value()),
		more: obj! {
			// The parameters the author set, which pass to the pod spec as they are.
			Let("given") => cue("{for k, p in params if p.value != _|_ {(k): p.value}}"),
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
			Let("podSpec") => cue(r#"{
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
}"#),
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
			Let("scheduled") => cue(r#"{
	#spec: {...}
	for k, v in #spec if !list.Contains(schedKeys, k) {(k): v}
	podSpec
}"#),
			// For Application outputs (type: addon / type: module):
			// 1) upsert this affinity trait onto each non-skipped component so child
			//    workloads (webservice, helmchart, nested module, …) honor it;
			// 2) overlay PodSpec fields onto any k8s-objects that already embed a
			//    pod template (module aux controllers).
			Let("scheduleAppComponents") => obj! {
				"components" => cue("_"),
				"out" => cue(r#"[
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
]"#),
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
			"nodeSelector" => t::cue(r#"{
	[string]: string
}"#).describe("Standard Kubernetes nodeSelector; overlays any existing nodeSelector (e.g. from Helm values)").optional(),
			"affinity" => t::cue("#AffinityRules").describe("Raw Kubernetes affinity object. When set, used as-is and takes precedence over the wrapped podAffinity/podAntiAffinity/nodeAffinity fields below.").optional(),
			"podAffinity" => t::cue("#PodAffinityRules").describe("Specify the pod affinity scheduling rules (ignored when affinity is set)").optional(),
			"podAntiAffinity" => t::cue("#PodAffinityRules").describe("Specify the pod anti-affinity scheduling rules (ignored when affinity is set)").optional(),
			"nodeAffinity" => t::cue(r#"{
	required?: {
		nodeSelectorTerms: [...#NodeSelectorTerm]
	}
	preferred?: [...{
		weight:     int & >=1 & <=100
		preference: #NodeSelectorTerm
	}]
}"#).describe("Specify the node affinity scheduling rules (ignored when affinity is set)").optional(),
			"tolerations" => t::cue(r#"[...{
	key?:      string
	operator?: *"equal" | "Exists"
	value?:    string
	effect?:   "NoSchedule" | "PreferNoSchedule" | "NoExecute"
	// +usage=Specify the period of time the toleration
	tolerationSeconds?: int
}]"#).describe("Standard Kubernetes tolerations; overlays any existing tolerations").optional(),
			"schedulerName" => t::string().describe("Name of the scheduler to use").optional(),
			"priorityClassName" => t::string().describe("PriorityClass name for the pod").optional(),
			"topologySpreadConstraints" => t::cue(r#"[...{
	// Kubernetes rejects maxSkew < 1
	maxSkew:           int & >=1
	topologyKey:       string
	whenUnsatisfiable: *"DoNotSchedule" | "ScheduleAnyway"
	labelSelector?:    #LabelSelector
	// Kubernetes rejects minDomains < 1; only meaningful with DoNotSchedule
	minDomains?: int & >=1
	matchLabelKeys?: [...string]
	nodeAffinityPolicy?: *"Honor" | "Ignore"
	nodeTaintsPolicy?:   *"Honor" | "Ignore"
}]"#).describe("Standard Kubernetes topologySpreadConstraints; overlays any existing constraints").optional(),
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
					"components" => cue("(scheduleAppComponents & {components: context.output.spec.components}).out"),
				},
			},
		}.into(),
		// Overlay the same fields onto every auxiliary that has a pod template
		// (helmchart chart resources, CronJobs) and onto Application auxiliaries (rare).
		// Named keys must match context.outputs.
		patch_outputs: cue(r#"{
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
}"#).into(),
		..Default::default()
	}
	.publish()
}
