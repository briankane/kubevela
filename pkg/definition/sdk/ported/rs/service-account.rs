// service-account, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// service_account publishes service-account.
pub fn service_account() -> String {
	let account = local("account");
	let cluster = local("cluster");
	let clusterName = local("clusterName");
	let namespaced = local("namespaced");
	let p_ = local("p");
	TraitDefinition {
		name: "service-account",
		helpers: Some(obj! {
			// What one RBAC rule allows.
			"#Privileges" => obj! {
				Doc("verbs") => usage("Specify the verbs to be allowed for the resource"),
				"verbs" => list_type(string_type()),
				Doc(optional("apiGroups")) => usage("Specify the apiGroups of the resource"),
				optional("apiGroups") => list_type(string_type()),
				Doc(optional("resources")) => usage("Specify the resources to be allowed"),
				optional("resources") => list_type(string_type()),
				Doc(optional("resourceNames")) => usage("Specify the resourceNames to be allowed"),
				optional("resourceNames") => list_type(string_type()),
				Doc(optional("nonResourceURLs")) => usage("Specify the resource url to be allowed"),
				optional("nonResourceURLs") => list_type(string_type()),
				Doc("scope") => usage("Specify the scope of the privileges, default to be namespace scope"),
				"scope" => cue("*\"namespace\" | \"cluster\""),
			},
			// A Role or ClusterRole granting the privileges given.
			"#Role" => obj! {
				"#kind" => enum_type!("Role", "ClusterRole"),
				"#name" => string_type(),
				"#privileges" => cue("[...#Privileges]"),
				"apiVersion" => "rbac.authorization.k8s.io/v1",
				"kind" => cue("#kind"),
				"metadata" => obj! {
					"name" => cue("#name"),
				},
				"rules" => arr![
					each(For("p", cue("#privileges")), obj! {
						"verbs" => p_.get("verbs"),
						If(p_.get("apiGroups").is_set()) => obj! {
							"apiGroups" => p_.get("apiGroups"),
						},
						If(p_.get("resources").is_set()) => obj! {
							"resources" => p_.get("resources"),
						},
						If(p_.get("resourceNames").is_set()) => obj! {
							"resourceNames" => p_.get("resourceNames"),
						},
						If(p_.get("nonResourceURLs").is_set()) => obj! {
							"nonResourceURLs" => p_.get("nonResourceURLs"),
						},
					}),
				],
			},
			// A RoleBinding or ClusterRoleBinding of the role of the same name to the ServiceAccount.
			"#Binding" => obj! {
				"#kind" => enum_type!("Role", "ClusterRole"),
				"#name" => string_type(),
				"#account" => string_type(),
				"apiVersion" => "rbac.authorization.k8s.io/v1",
				"kind" => cue("#kind + \"Binding\""),
				"metadata" => obj! {
					"name" => cue("#name"),
				},
				"roleRef" => obj! {
					"apiGroup" => "rbac.authorization.k8s.io",
					"kind" => cue("#kind"),
					"name" => cue("#name"),
				},
				"subjects" => arr![
					obj! {
						"kind" => "ServiceAccount",
						"name" => cue("#account"),
						If(eq(cue("#kind"), "ClusterRole")) => obj! {
							"namespace" => ctx().get("namespace"),
						},
					},
				],
			},
		}.into_value()),
		more: obj! {
			Doc("patch") => patch_strategy("retainKeys"),
			Let("account") => p("name"),
			Let("clusterName") => cue("\"\\(context.namespace):\\(account)\""),
			Let("granted") => cue("*params.privileges.value | []"),
			Let("cluster") => cue("[for p in granted if p.scope == \"cluster\" {p}]"),
			Let("namespaced") => cue("[for p in granted if p.scope == \"namespace\" {p}]"),
		},
		description: "Specify serviceAccount for your workload which follows the pod spec in path 'spec.template'.".into(),
		pod_disruptive: false.into(),
		applies_to: arr![
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
		].into(),
		params: decl(obj! {
			"name" => t::string().describe("Specify the name of ServiceAccount"),
			"create" => t::bool().describe("Specify whether to create new ServiceAccount or not").default(false),
			"privileges" => t::cue("[...#Privileges]").describe("Specify the privileges of the ServiceAccount, if not empty, RoleBindings(ClusterRoleBindings) will be created").optional(),
		}).into(),
		patch: obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						"serviceAccountName" => p("name"),
					},
				},
			},
		}.into(),
		outputs: obj! {
			"service-account" => obj! {
				"when" => p("create"),
				"resource" => vela_definitions::service_account(obj! {
					"metadata" => obj! {
						"name" => account.clone(),
					},
				}),
			},
			"cluster-role" => obj! {
				"when" => cue("len(cluster) > 0"),
				"resource" => all!(cue("#Role"), obj! {
					"#kind" => "ClusterRole",
					"#name" => clusterName.clone(),
					"#privileges" => cluster.clone(),
				}),
			},
			"cluster-role-binding" => obj! {
				"when" => cue("len(cluster) > 0"),
				"resource" => all!(cue("#Binding"), obj! {
					"#kind" => "ClusterRole",
					"#name" => clusterName.clone(),
					"#account" => account.clone(),
				}),
			},
			"role" => obj! {
				"when" => cue("len(namespaced) > 0"),
				"resource" => all!(cue("#Role"), obj! {
					"#kind" => "Role",
					"#name" => account.clone(),
					"#privileges" => namespaced.clone(),
				}),
			},
			"role-binding" => obj! {
				"when" => cue("len(namespaced) > 0"),
				"resource" => all!(cue("#Binding"), obj! {
					"#kind" => "Role",
					"#name" => account.clone(),
					"#account" => account.clone(),
				}),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
