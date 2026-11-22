// service-account, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// service_account publishes service-account.
pub fn service_account() -> String {
	Def {
		kind: "trait",
		name: "service-account",
		helpers: Some(obj! {
			// What one RBAC rule allows.
			"#Privileges" => obj! {
				Doc("verbs") => "+usage=Specify the verbs to be allowed for the resource",
				"verbs" => cue("[...string]"),
				Doc("apiGroups?") => "+usage=Specify the apiGroups of the resource",
				"apiGroups?" => cue("[...string]"),
				Doc("resources?") => "+usage=Specify the resources to be allowed",
				"resources?" => cue("[...string]"),
				Doc("resourceNames?") => "+usage=Specify the resourceNames to be allowed",
				"resourceNames?" => cue("[...string]"),
				Doc("nonResourceURLs?") => "+usage=Specify the resource url to be allowed",
				"nonResourceURLs?" => cue("[...string]"),
				Doc("scope") => "+usage=Specify the scope of the privileges, default to be namespace scope",
				"scope" => cue("*\"namespace\" | \"cluster\""),
			},
			// A Role or ClusterRole granting the privileges given.
			"#Role" => obj! {
				"#kind" => cue("\"Role\" | \"ClusterRole\""),
				"#name" => cue("string"),
				"#privileges" => cue("[...#Privileges]"),
				"apiVersion" => "rbac.authorization.k8s.io/v1",
				"kind" => cue("#kind"),
				"metadata" => obj! {
					"name" => cue("#name"),
				},
				"rules" => arr![
					each(For("p", cue("#privileges")), obj! {
						"verbs" => cue("p.verbs"),
						If(cue("p.apiGroups").is_set()) => obj! {
							"apiGroups" => cue("p.apiGroups"),
						},
						If(cue("p.resources").is_set()) => obj! {
							"resources" => cue("p.resources"),
						},
						If(cue("p.resourceNames").is_set()) => obj! {
							"resourceNames" => cue("p.resourceNames"),
						},
						If(cue("p.nonResourceURLs").is_set()) => obj! {
							"nonResourceURLs" => cue("p.nonResourceURLs"),
						},
					}),
				],
			},
			// A RoleBinding or ClusterRoleBinding of the role of the same name to the ServiceAccount.
			"#Binding" => obj! {
				"#kind" => cue("\"Role\" | \"ClusterRole\""),
				"#name" => cue("string"),
				"#account" => cue("string"),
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
		}),
		spec: obj! {
			"description" => "Specify serviceAccount for your workload which follows the pod spec in path 'spec.template'.",
			"podDisruptive" => false,
			"appliesTo" => arr![
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			],
			"params" => decl(obj! {
				"name" => t::string().describe("Specify the name of ServiceAccount"),
				"create" => t::bool().describe("Specify whether to create new ServiceAccount or not").default(false),
				"privileges" => t::cue("[...#Privileges]").describe("Specify the privileges of the ServiceAccount, if not empty, RoleBindings(ClusterRoleBindings) will be created").optional(),
			}),
			Doc("patch") => "+patchStrategy=retainKeys",
			"patch" => obj! {
				"spec" => obj! {
					"template" => obj! {
						"spec" => obj! {
							"serviceAccountName" => p("name"),
						},
					},
				},
			},
			Let("account") => p("name"),
			Let("clusterName") => cue("\"\\(context.namespace):\\(account)\""),
			Let("granted") => cue("*params.privileges.value | []"),
			Let("cluster") => cue("[for p in granted if p.scope == \"cluster\" {p}]"),
			Let("namespaced") => cue("[for p in granted if p.scope == \"namespace\" {p}]"),
			"outputs" => obj! {
				"service-account" => obj! {
					"when" => p("create"),
					"resource" => obj! {
						"apiVersion" => "v1",
						"kind" => "ServiceAccount",
						"metadata" => obj! {
							"name" => cue("account"),
						},
					},
				},
				"cluster-role" => obj! {
					"when" => cue("len(cluster) > 0"),
					"resource" => all!(cue("#Role"), obj! {
						"#kind" => "ClusterRole",
						"#name" => cue("clusterName"),
						"#privileges" => cue("cluster"),
					}),
				},
				"cluster-role-binding" => obj! {
					"when" => cue("len(cluster) > 0"),
					"resource" => all!(cue("#Binding"), obj! {
						"#kind" => "ClusterRole",
						"#name" => cue("clusterName"),
						"#account" => cue("account"),
					}),
				},
				"role" => obj! {
					"when" => cue("len(namespaced) > 0"),
					"resource" => all!(cue("#Role"), obj! {
						"#kind" => "Role",
						"#name" => cue("account"),
						"#privileges" => cue("namespaced"),
					}),
				},
				"role-binding" => obj! {
					"when" => cue("len(namespaced) > 0"),
					"resource" => all!(cue("#Binding"), obj! {
						"#kind" => "Role",
						"#name" => cue("account"),
						"#account" => cue("account"),
					}),
				},
			},
		},
		..Default::default()
	}
	.publish()
}
