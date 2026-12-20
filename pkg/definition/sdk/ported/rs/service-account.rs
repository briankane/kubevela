// service-account, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// service_account publishes service-account.
pub fn service_account() -> String {
	let binding = def("Binding");
	let privileges = def("Privileges");
	let role = def("Role");
	let account = def("account");
	let kind = def("kind");
	let name = def("name");
	let privileges_ = def("privileges");
	let account_ = local("account");
	let cluster = local("cluster");
	let clusterName = local("clusterName");
	let granted = local("granted");
	let namespaced = local("namespaced");
	let refusedResources = local("refusedResources");
	let refusedVerbs = local("refusedVerbs");
	TraitDefinition {
		name: "service-account",
		helpers: Some(obj! {
			// What one RBAC rule allows.
			privileges => obj! {
				"verbs" => marked(list_type(string_type())).usage("Specify the verbs to be allowed for the resource"),
				optional("apiGroups") => marked(list_type(string_type())).usage("Specify the apiGroups of the resource"),
				optional("resources") => marked(list_type(string_type())).usage("Specify the resources to be allowed"),
				optional("resourceNames") => marked(list_type(string_type())).usage("Specify the resourceNames to be allowed"),
				optional("nonResourceURLs") => marked(list_type(string_type())).usage("Specify the resource url to be allowed"),
				"scope" => marked(one_of!("cluster").default("namespace")).usage("Specify the scope of the privileges, default to be namespace scope"),
			},
			// A Role or ClusterRole granting the privileges given.
			role => obj! {
				kind => enum_type!("Role", "ClusterRole"),
				name => string_type(),
				privileges_ => list_type(privileges.clone()),
				"apiVersion" => "rbac.authorization.k8s.io/v1",
				"kind" => kind.clone(),
				"metadata" => obj! {
					"name" => name.clone(),
				},
				"rules" => list_for(privileges_.clone(), |privilege| obj! {
						"verbs" => privilege.get("verbs"),
						If(privilege.get("apiGroups").is_set()) => obj! {
							"apiGroups" => privilege.get("apiGroups"),
						},
						If(privilege.get("resources").is_set()) => obj! {
							"resources" => privilege.get("resources"),
						},
						If(privilege.get("resourceNames").is_set()) => obj! {
							"resourceNames" => privilege.get("resourceNames"),
						},
						If(privilege.get("nonResourceURLs").is_set()) => obj! {
							"nonResourceURLs" => privilege.get("nonResourceURLs"),
						},
					}),
			},
			// A RoleBinding or ClusterRoleBinding of the role of the same name to the ServiceAccount.
			binding => obj! {
				kind => enum_type!("Role", "ClusterRole"),
				name => string_type(),
				account => string_type(),
				"apiVersion" => "rbac.authorization.k8s.io/v1",
				"kind" => add(kind.clone(), "Binding"),
				"metadata" => obj! {
					"name" => name.clone(),
				},
				"roleRef" => obj! {
					"apiGroup" => "rbac.authorization.k8s.io",
					"kind" => kind.clone(),
					"name" => name.clone(),
				},
				"subjects" => arr![
					obj! {
						"kind" => "ServiceAccount",
						"name" => account.clone(),
						If(eq(kind.clone(), "ClusterRole")) => obj! {
							"namespace" => ctx().get("namespace"),
						},
					},
				],
			},
		}.into_value()),
		more: obj! {
			Let("account") => p("name"),
			Let("clusterName") => fmt!("{}:{}", ctx().get("namespace"), account_.clone()),
			Let("granted") => one_of!(arr![]).default(p("privileges")),
			Let("cluster") => list_for(granted.clone(), |granted2| only_if(eq(granted2.get("scope"), "cluster"), granted2.clone())),
			Let("namespaced") => list_for(granted.clone(), |granted2| only_if(eq(granted2.get("scope"), "namespace"), granted2.clone())),
			// For an Application outside vela-system a Role may not grant escalate, bind or impersonate,
			// nor the * verb on the resources those verbs act on, unless
			// --legacy-service-account-role-verbs lets the rule through.
			Let("refusedVerbs") => arr![
				"escalate",
				"bind",
				"impersonate",
			],
			Let("refusedResources") => "^([*]|roles|clusterroles|users|groups|serviceaccounts|uids|userextras/.*)$",
		},
		description: "Specify serviceAccount for your workload which follows the pod spec in path 'spec.template'.".into(),
		params: decl(obj! {
			"name" => t::string().describe("Specify the name of ServiceAccount"),
			"create" => t::bool().describe("Specify whether to create new ServiceAccount or not").default(false),
			"privileges" => param_of(list_type(privileges.clone())).describe("Specify the privileges of the ServiceAccount, if not empty, RoleBindings(ClusterRoleBindings) will be created").optional(),
		}).into(),
		outputs: obj! {
			"service-account" => obj! {
				"when" => p("create"),
				"resource" => vela_definitions::service_account(obj! {
					"metadata" => obj! {
						"name" => account_.clone(),
					},
				}),
			},
			"cluster-role" => obj! {
				"when" => gt(len(cluster.clone()), 0),
				"resource" => role.clone().with(obj! {
					kind => "ClusterRole",
					name => clusterName.clone(),
					privileges_ => cluster.clone(),
				}),
			},
			"cluster-role-binding" => obj! {
				"when" => gt(len(cluster.clone()), 0),
				"resource" => binding.clone().with(obj! {
					kind => "ClusterRole",
					name => clusterName.clone(),
					account => account_.clone(),
				}),
			},
			"role" => obj! {
				"when" => gt(len(namespaced.clone()), 0),
				"resource" => role.clone().with(obj! {
					kind => "Role",
					name => account_.clone(),
					privileges_ => namespaced.clone(),
				}),
			},
			"role-binding" => obj! {
				"when" => gt(len(namespaced.clone()), 0),
				"resource" => binding.clone().with(obj! {
					kind => "Role",
					name => account_.clone(),
					account => account_.clone(),
				}),
			},
		}.into(),
		pod_disruptive: false.into(),
		applies_to: arr![
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
		].into(),
		patch: marked(obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						"serviceAccountName" => p("name"),
					},
				},
			},
		}).patch_strategy("retainKeys").into(),
		legacy_errors: obj! {
			"service-account-role-verbs" => arr![
				only_if(ne(ctx().get("appNamespace"), "vela-system"), list_for(namespaced.clone(), |namespaced2| then_for(namespaced2.get("verbs"), |verb| then_for(refusedVerbs.clone(), |refusedVerb| only_if(eq(verb.clone(), refusedVerb.clone()), fmt!("the {} verb may not be granted to a ServiceAccount in namespace {}", refusedVerb.clone(), ctx().get("namespace"))))))),
				only_if(ne(ctx().get("appNamespace"), "vela-system"), list_for(namespaced.clone(), |namespaced2| only_if(namespaced2.get("resources").is_set(), then_for(namespaced2.get("verbs"), |verb| only_if(eq(verb.clone(), "*"), then_for(namespaced2.get("resources"), |resource| only_if(matches(resource.clone(), refusedResources.clone()), fmt!("the * verb may not be granted on {} to a ServiceAccount in namespace {}", resource.clone(), ctx().get("namespace"))))))))),
			],
		}.into(),
		..Default::default()
	}
	.publish()
}
