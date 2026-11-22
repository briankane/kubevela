"""service-account, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each,
                                     enum_type, eq, list_type, local, ne, not_, optional, or_, param_refs,
                                     patch_strategy, raw_param, string_type, usage)
from vela_definitions.roles import define_trait
from vela_definitions.kinds import service_account

p = param_refs()
ctx = context()
account = local("account")
cluster = local("cluster")
clusterName = local("clusterName")
namespaced = local("namespaced")
p_ = local("p")

print(define_trait(
	"service-account",
	helpers={
		# What one RBAC rule allows.
		"#Privileges": {
			Doc("verbs"): usage("Specify the verbs to be allowed for the resource"),
			"verbs": list_type(string_type),
			Doc(optional("apiGroups")): usage("Specify the apiGroups of the resource"),
			optional("apiGroups"): list_type(string_type),
			Doc(optional("resources")): usage("Specify the resources to be allowed"),
			optional("resources"): list_type(string_type),
			Doc(optional("resourceNames")): usage("Specify the resourceNames to be allowed"),
			optional("resourceNames"): list_type(string_type),
			Doc(optional("nonResourceURLs")): usage("Specify the resource url to be allowed"),
			optional("nonResourceURLs"): list_type(string_type),
			Doc("scope"): usage("Specify the scope of the privileges, default to be namespace scope"),
			"scope": cue("*\"namespace\" | \"cluster\""),
		},
		# A Role or ClusterRole granting the privileges given.
		"#Role": {
			"#kind": enum_type("Role", "ClusterRole"),
			"#name": string_type,
			"#privileges": cue("[...#Privileges]"),
			"apiVersion": "rbac.authorization.k8s.io/v1",
			"kind": cue("#kind"),
			"metadata": {
				"name": cue("#name"),
			},
			"rules": [
				each(For("p", cue("#privileges")), {
					"verbs": p_.verbs,
					If(p_.apiGroups.is_set()): {
						"apiGroups": p_.apiGroups,
					},
					If(p_.resources.is_set()): {
						"resources": p_.resources,
					},
					If(p_.resourceNames.is_set()): {
						"resourceNames": p_.resourceNames,
					},
					If(p_.nonResourceURLs.is_set()): {
						"nonResourceURLs": p_.nonResourceURLs,
					},
				}),
			],
		},
		# A RoleBinding or ClusterRoleBinding of the role of the same name to the ServiceAccount.
		"#Binding": {
			"#kind": enum_type("Role", "ClusterRole"),
			"#name": string_type,
			"#account": string_type,
			"apiVersion": "rbac.authorization.k8s.io/v1",
			"kind": cue("#kind + \"Binding\""),
			"metadata": {
				"name": cue("#name"),
			},
			"roleRef": {
				"apiGroup": "rbac.authorization.k8s.io",
				"kind": cue("#kind"),
				"name": cue("#name"),
			},
			"subjects": [
				{
					"kind": "ServiceAccount",
					"name": cue("#account"),
					If(eq(cue("#kind"), "ClusterRole")): {
						"namespace": ctx.namespace,
					},
				},
			],
		},
	},
	more={
		Doc("patch"): patch_strategy("retainKeys"),
		Let("account"): p.name,
		Let("clusterName"): cue("\"\\(context.namespace):\\(account)\""),
		Let("granted"): cue("*params.privileges.value | []"),
		Let("cluster"): cue("[for p in granted if p.scope == \"cluster\" {p}]"),
		Let("namespaced"): cue("[for p in granted if p.scope == \"namespace\" {p}]"),
	},
	description="Specify serviceAccount for your workload which follows the pod spec in path 'spec.template'.",
	podDisruptive=False,
	appliesTo=[
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	],
	params=decl({
		"name": string().describe("Specify the name of ServiceAccount"),
		"create": boolean().describe("Specify whether to create new ServiceAccount or not").default(False),
		"privileges": cue_type("[...#Privileges]").describe("Specify the privileges of the ServiceAccount, if not empty, RoleBindings(ClusterRoleBindings) will be created").optional(),
	}),
	patch={
		"spec": {
			"template": {
				"spec": {
					"serviceAccountName": p.name,
				},
			},
		},
	},
	outputs={
		"service-account": {
			"when": p.create,
			"resource": service_account({
				"metadata": {
					"name": account,
				},
			}),
		},
		"cluster-role": {
			"when": cue("len(cluster) \u003e 0"),
			"resource": all_of(cue("#Role"), {
				"#kind": "ClusterRole",
				"#name": clusterName,
				"#privileges": cluster,
			}),
		},
		"cluster-role-binding": {
			"when": cue("len(cluster) \u003e 0"),
			"resource": all_of(cue("#Binding"), {
				"#kind": "ClusterRole",
				"#name": clusterName,
				"#account": account,
			}),
		},
		"role": {
			"when": cue("len(namespaced) \u003e 0"),
			"resource": all_of(cue("#Role"), {
				"#kind": "Role",
				"#name": account,
				"#privileges": namespaced,
			}),
		},
		"role-binding": {
			"when": cue("len(namespaced) \u003e 0"),
			"resource": all_of(cue("#Binding"), {
				"#kind": "Role",
				"#name": account,
				"#account": account,
			}),
		},
	},
))
