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
private val refusedResources = local("refusedResources")
private val refusedVerbs = local("refusedVerbs")

/** serviceAccount publishes service-account. */
fun serviceAccount(): String = defineTrait(
	name = "service-account",
	helpers = obj(
		// What one RBAC rule allows.
		privileges to obj(
			"verbs" to marked(listType(stringType)).usage("Specify the verbs to be allowed for the resource"),
			optional("apiGroups") to marked(listType(stringType)).usage("Specify the apiGroups of the resource"),
			optional("resources") to marked(listType(stringType)).usage("Specify the resources to be allowed"),
			optional("resourceNames") to marked(listType(stringType)).usage("Specify the resourceNames to be allowed"),
			optional("nonResourceURLs") to marked(listType(stringType)).usage("Specify the resource url to be allowed"),
			"scope" to marked(oneOf("cluster").default("namespace")).usage("Specify the scope of the privileges, default to be namespace scope"),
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
			"rules" to listFor(privileges_, { privilege -> obj(
					"verbs" to privilege["verbs"],
					If(privilege["apiGroups"].isSet()) to obj(
						"apiGroups" to privilege["apiGroups"],
					),
					If(privilege["resources"].isSet()) to obj(
						"resources" to privilege["resources"],
					),
					If(privilege["resourceNames"].isSet()) to obj(
						"resourceNames" to privilege["resourceNames"],
					),
					If(privilege["nonResourceURLs"].isSet()) to obj(
						"nonResourceURLs" to privilege["nonResourceURLs"],
					),
				) }),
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
		Let("account") to p("name"),
		Let("clusterName") to fmt("{}:{}", ctx["namespace"], account_),
		Let("granted") to oneOf(arr()).default(p("privileges")),
		Let("cluster") to listFor(granted, { granted2 -> onlyIf(eq(granted2["scope"], "cluster"), granted2) }),
		Let("namespaced") to listFor(granted, { granted2 -> onlyIf(eq(granted2["scope"], "namespace"), granted2) }),
		// For an Application outside vela-system a Role may not grant escalate, bind or impersonate,
		// nor the * verb on the resources those verbs act on, unless
		// --legacy-service-account-role-verbs lets the rule through.
		Let("refusedVerbs") to arr(
			"escalate",
			"bind",
			"impersonate",
		),
		Let("refusedResources") to "^([*]|roles|clusterroles|users|groups|serviceaccounts|uids|userextras/.*)\$",
	),
	description = "Specify serviceAccount for your workload which follows the pod spec in path 'spec.template'.",
	params = decl(obj(
		"name" to t.string().describe("Specify the name of ServiceAccount"),
		"create" to t.bool().describe("Specify whether to create new ServiceAccount or not").default(false),
		"privileges" to paramOf(listType(privileges)).describe("Specify the privileges of the ServiceAccount, if not empty, RoleBindings(ClusterRoleBindings) will be created").optional(),
	)),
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
			"resource" to role.with(obj(
				kind to "ClusterRole",
				name to clusterName,
				privileges_ to cluster,
			)),
		),
		"cluster-role-binding" to obj(
			"when" to gt(len(cluster), 0),
			"resource" to binding.with(obj(
				kind to "ClusterRole",
				name to clusterName,
				account to account_,
			)),
		),
		"role" to obj(
			"when" to gt(len(namespaced), 0),
			"resource" to role.with(obj(
				kind to "Role",
				name to account_,
				privileges_ to namespaced,
			)),
		),
		"role-binding" to obj(
			"when" to gt(len(namespaced), 0),
			"resource" to binding.with(obj(
				kind to "Role",
				name to account_,
				account to account_,
			)),
		),
	),
	podDisruptive = false,
	appliesTo = arr(
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	),
	patch = marked(obj(
		"spec" to obj(
			"template" to obj(
				"spec" to obj(
					"serviceAccountName" to p("name"),
				),
			),
		),
	)).patchStrategy("retainKeys"),
	legacyErrors = obj(
		"service-account-role-verbs" to arr(
			onlyIf(ne(ctx["appNamespace"], "vela-system"), listFor(namespaced, { namespaced2 -> thenFor(namespaced2["verbs"], { verb -> thenFor(refusedVerbs, { refusedVerb -> onlyIf(eq(verb, refusedVerb), fmt("the {} verb may not be granted to a ServiceAccount in namespace {}", refusedVerb, ctx["namespace"])) }) }) })),
			onlyIf(ne(ctx["appNamespace"], "vela-system"), listFor(namespaced, { namespaced2 -> onlyIf(namespaced2["resources"].isSet(), thenFor(namespaced2["verbs"], { verb -> onlyIf(eq(verb, "*"), thenFor(namespaced2["resources"], { resource -> onlyIf(matches(resource, refusedResources), fmt("the * verb may not be granted on {} to a ServiceAccount in namespace {}", resource, ctx["namespace"])) })) })) })),
		),
	),
)
