// service-account, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** serviceAccount publishes service-account. */
fun serviceAccount(): String = define(
	kind = "trait",
	name = "service-account",
	helpers = obj(
		// What one RBAC rule allows.
		"#Privileges" to obj(
			Doc("verbs") to "+usage=Specify the verbs to be allowed for the resource",
			"verbs" to cue("[...string]"),
			Doc("apiGroups?") to "+usage=Specify the apiGroups of the resource",
			"apiGroups?" to cue("[...string]"),
			Doc("resources?") to "+usage=Specify the resources to be allowed",
			"resources?" to cue("[...string]"),
			Doc("resourceNames?") to "+usage=Specify the resourceNames to be allowed",
			"resourceNames?" to cue("[...string]"),
			Doc("nonResourceURLs?") to "+usage=Specify the resource url to be allowed",
			"nonResourceURLs?" to cue("[...string]"),
			Doc("scope") to "+usage=Specify the scope of the privileges, default to be namespace scope",
			"scope" to cue("*\"namespace\" | \"cluster\""),
		),
		// A Role or ClusterRole granting the privileges given.
		"#Role" to obj(
			"#kind" to cue("\"Role\" | \"ClusterRole\""),
			"#name" to cue("string"),
			"#privileges" to cue("[...#Privileges]"),
			"apiVersion" to "rbac.authorization.k8s.io/v1",
			"kind" to cue("#kind"),
			"metadata" to obj(
				"name" to cue("#name"),
			),
			"rules" to arr(
				each(For("p", cue("#privileges")), obj(
					"verbs" to cue("p.verbs"),
					If(cue("p.apiGroups").isSet()) to obj(
						"apiGroups" to cue("p.apiGroups"),
					),
					If(cue("p.resources").isSet()) to obj(
						"resources" to cue("p.resources"),
					),
					If(cue("p.resourceNames").isSet()) to obj(
						"resourceNames" to cue("p.resourceNames"),
					),
					If(cue("p.nonResourceURLs").isSet()) to obj(
						"nonResourceURLs" to cue("p.nonResourceURLs"),
					),
				)),
			),
		),
		// A RoleBinding or ClusterRoleBinding of the role of the same name to the ServiceAccount.
		"#Binding" to obj(
			"#kind" to cue("\"Role\" | \"ClusterRole\""),
			"#name" to cue("string"),
			"#account" to cue("string"),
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
	spec = obj(
		"description" to "Specify serviceAccount for your workload which follows the pod spec in path 'spec.template'.",
		"podDisruptive" to false,
		"appliesTo" to arr(
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
		),
		"params" to decl(obj(
			"name" to t.string().describe("Specify the name of ServiceAccount"),
			"create" to t.bool().describe("Specify whether to create new ServiceAccount or not").default(false),
			"privileges" to t.cue("[...#Privileges]").describe("Specify the privileges of the ServiceAccount, if not empty, RoleBindings(ClusterRoleBindings) will be created").optional(),
		)),
		Doc("patch") to "+patchStrategy=retainKeys",
		"patch" to obj(
			"spec" to obj(
				"template" to obj(
					"spec" to obj(
						"serviceAccountName" to p("name"),
					),
				),
			),
		),
		Let("account") to p("name"),
		Let("clusterName") to cue("\"\\(context.namespace):\\(account)\""),
		Let("granted") to cue("*params.privileges.value | []"),
		Let("cluster") to cue("[for p in granted if p.scope == \"cluster\" {p}]"),
		Let("namespaced") to cue("[for p in granted if p.scope == \"namespace\" {p}]"),
		"outputs" to obj(
			"service-account" to obj(
				"when" to p("create"),
				"resource" to obj(
					"apiVersion" to "v1",
					"kind" to "ServiceAccount",
					"metadata" to obj(
						"name" to cue("account"),
					),
				),
			),
			"cluster-role" to obj(
				"when" to cue("len(cluster) > 0"),
				"resource" to all(cue("#Role"), obj(
					"#kind" to "ClusterRole",
					"#name" to cue("clusterName"),
					"#privileges" to cue("cluster"),
				)),
			),
			"cluster-role-binding" to obj(
				"when" to cue("len(cluster) > 0"),
				"resource" to all(cue("#Binding"), obj(
					"#kind" to "ClusterRole",
					"#name" to cue("clusterName"),
					"#account" to cue("account"),
				)),
			),
			"role" to obj(
				"when" to cue("len(namespaced) > 0"),
				"resource" to all(cue("#Role"), obj(
					"#kind" to "Role",
					"#name" to cue("account"),
					"#privileges" to cue("namespaced"),
				)),
			),
			"role-binding" to obj(
				"when" to cue("len(namespaced) > 0"),
				"resource" to all(cue("#Binding"), obj(
					"#kind" to "Role",
					"#name" to cue("account"),
					"#account" to cue("account"),
				)),
			),
		),
	),
)
