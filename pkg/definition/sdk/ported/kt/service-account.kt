// service-account, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val binding = def("Binding")
private val privileges = def("Privileges")
private val role = def("Role")
private val account = def("account")
private val kind = def("kind")
private val name = def("name")
private val privileges_ = def("privileges")
private val account_ = local("account")
private val cluster = local("cluster")
private val clusterName = local("clusterName")
private val granted = local("granted")
private val namespaced = local("namespaced")
private val p_ = local("p")

/** serviceAccount publishes service-account. */
fun serviceAccount(): String = defineTrait(
	name = "service-account",
	helpers = obj(
		// What one RBAC rule allows.
		privileges to obj(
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
			"scope" to oneOf("cluster").default("namespace"),
		),
		// A Role or ClusterRole granting the privileges given.
		role to obj(
			kind to enumType("Role", "ClusterRole"),
			name to stringType,
			privileges_ to listType(privileges),
			"apiVersion" to "rbac.authorization.k8s.io/v1",
			"kind" to kind,
			"metadata" to obj(
				"name" to name,
			),
			"rules" to arr(
				each(For("p", privileges_), obj(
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
		binding to obj(
			kind to enumType("Role", "ClusterRole"),
			name to stringType,
			account to stringType,
			"apiVersion" to "rbac.authorization.k8s.io/v1",
			"kind" to add(kind, "Binding"),
			"metadata" to obj(
				"name" to name,
			),
			"roleRef" to obj(
				"apiGroup" to "rbac.authorization.k8s.io",
				"kind" to kind,
				"name" to name,
			),
			"subjects" to arr(
				obj(
					"kind" to "ServiceAccount",
					"name" to account,
					If(eq(kind, "ClusterRole")) to obj(
						"namespace" to ctx["namespace"],
					),
				),
			),
		),
	),
	more = obj(
		Doc("patch") to patchStrategy("retainKeys"),
		Let("account") to p("name"),
		Let("clusterName") to fmt("{}:{}", ctx["namespace"], account_),
		Let("granted") to oneOf(arr()).default(p("privileges")),
		Let("cluster") to arr(
			each(clauses(For("p", granted), If(eq(p_["scope"], "cluster"))), p_),
		),
		Let("namespaced") to arr(
			each(clauses(For("p", granted), If(eq(p_["scope"], "namespace"))), p_),
		),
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
		"privileges" to paramOf(listType(privileges)).describe("Specify the privileges of the ServiceAccount, if not empty, RoleBindings(ClusterRoleBindings) will be created").optional(),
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
					"name" to account_,
				),
			)),
		),
		"cluster-role" to obj(
			"when" to gt(len(cluster), 0),
			"resource" to all(role, obj(
				kind to "ClusterRole",
				name to clusterName,
				privileges_ to cluster,
			)),
		),
		"cluster-role-binding" to obj(
			"when" to gt(len(cluster), 0),
			"resource" to all(binding, obj(
				kind to "ClusterRole",
				name to clusterName,
				account to account_,
			)),
		),
		"role" to obj(
			"when" to gt(len(namespaced), 0),
			"resource" to all(role, obj(
				kind to "Role",
				name to account_,
				privileges_ to namespaced,
			)),
		),
		"role-binding" to obj(
			"when" to gt(len(namespaced), 0),
			"resource" to all(binding, obj(
				kind to "Role",
				name to account_,
				account to account_,
			)),
		),
	),
)
