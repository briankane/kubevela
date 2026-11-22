// service-account, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val account = local("account")
private val cluster = local("cluster")
private val clusterName = local("clusterName")
private val namespaced = local("namespaced")
private val p_ = local("p")

/** serviceAccount publishes service-account. */
fun serviceAccount(): String = defineTrait(
	name = "service-account",
	helpers = obj(
		// What one RBAC rule allows.
		"#Privileges" to obj(
			Doc("verbs") to usage("Specify the verbs to be allowed for the resource"),
			"verbs" to listType(stringType),
			Doc(optional("apiGroups")) to usage("Specify the apiGroups of the resource"),
			optional("apiGroups") to listType(stringType),
			Doc(optional("resources")) to usage("Specify the resources to be allowed"),
			optional("resources") to listType(stringType),
			Doc(optional("resourceNames")) to usage("Specify the resourceNames to be allowed"),
			optional("resourceNames") to listType(stringType),
			Doc(optional("nonResourceURLs")) to usage("Specify the resource url to be allowed"),
			optional("nonResourceURLs") to listType(stringType),
			Doc("scope") to usage("Specify the scope of the privileges, default to be namespace scope"),
			"scope" to cue("*\"namespace\" | \"cluster\""),
		),
		// A Role or ClusterRole granting the privileges given.
		"#Role" to obj(
			"#kind" to enumType("Role", "ClusterRole"),
			"#name" to stringType,
			"#privileges" to cue("[...#Privileges]"),
			"apiVersion" to "rbac.authorization.k8s.io/v1",
			"kind" to cue("#kind"),
			"metadata" to obj(
				"name" to cue("#name"),
			),
			"rules" to arr(
				each(For("p", cue("#privileges")), obj(
					"verbs" to p_["verbs"],
					If(p_["apiGroups"].isSet()) to obj(
						"apiGroups" to p_["apiGroups"],
					),
					If(p_["resources"].isSet()) to obj(
						"resources" to p_["resources"],
					),
					If(p_["resourceNames"].isSet()) to obj(
						"resourceNames" to p_["resourceNames"],
					),
					If(p_["nonResourceURLs"].isSet()) to obj(
						"nonResourceURLs" to p_["nonResourceURLs"],
					),
				)),
			),
		),
		// A RoleBinding or ClusterRoleBinding of the role of the same name to the ServiceAccount.
		"#Binding" to obj(
			"#kind" to enumType("Role", "ClusterRole"),
			"#name" to stringType,
			"#account" to stringType,
			"apiVersion" to "rbac.authorization.k8s.io/v1",
			"kind" to cue("#kind + \"Binding\""),
			"metadata" to obj(
				"name" to cue("#name"),
			),
			"roleRef" to obj(
				"apiGroup" to "rbac.authorization.k8s.io",
				"kind" to cue("#kind"),
				"name" to cue("#name"),
			),
			"subjects" to arr(
				obj(
					"kind" to "ServiceAccount",
					"name" to cue("#account"),
					If(eq(cue("#kind"), "ClusterRole")) to obj(
						"namespace" to ctx["namespace"],
					),
				),
			),
		),
	),
	more = obj(
		Doc("patch") to patchStrategy("retainKeys"),
		Let("account") to p("name"),
		Let("clusterName") to cue("\"\\(context.namespace):\\(account)\""),
		Let("granted") to cue("*params.privileges.value | []"),
		Let("cluster") to cue("[for p in granted if p.scope == \"cluster\" {p}]"),
		Let("namespaced") to cue("[for p in granted if p.scope == \"namespace\" {p}]"),
	),
	description = "Specify serviceAccount for your workload which follows the pod spec in path 'spec.template'.",
	podDisruptive = false,
	appliesTo = arr(
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	),
	params = decl(obj(
		"name" to t.string().describe("Specify the name of ServiceAccount"),
		"create" to t.bool().describe("Specify whether to create new ServiceAccount or not").default(false),
		"privileges" to t.cue("[...#Privileges]").describe("Specify the privileges of the ServiceAccount, if not empty, RoleBindings(ClusterRoleBindings) will be created").optional(),
	)),
	patch = obj(
		"spec" to obj(
			"template" to obj(
				"spec" to obj(
					"serviceAccountName" to p("name"),
				),
			),
		),
	),
	outputs = obj(
		"service-account" to obj(
			"when" to p("create"),
			"resource" to serviceAccount(obj(
				"metadata" to obj(
					"name" to account,
				),
			)),
		),
		"cluster-role" to obj(
			"when" to cue("len(cluster) > 0"),
			"resource" to all(cue("#Role"), obj(
				"#kind" to "ClusterRole",
				"#name" to clusterName,
				"#privileges" to cluster,
			)),
		),
		"cluster-role-binding" to obj(
			"when" to cue("len(cluster) > 0"),
			"resource" to all(cue("#Binding"), obj(
				"#kind" to "ClusterRole",
				"#name" to clusterName,
				"#account" to account,
			)),
		),
		"role" to obj(
			"when" to cue("len(namespaced) > 0"),
			"resource" to all(cue("#Role"), obj(
				"#kind" to "Role",
				"#name" to account,
				"#privileges" to namespaced,
			)),
		),
		"role-binding" to obj(
			"when" to cue("len(namespaced) > 0"),
			"resource" to all(cue("#Binding"), obj(
				"#kind" to "Role",
				"#name" to account,
				"#account" to account,
			)),
		),
	),
)
