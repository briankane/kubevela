"""service-account, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, add, all_of, and_, call, clauses, context, cue,
                                     decl, def_, each, enum_type, eq, gt, len_, list_type, local, ne, not_, one_of,
                                     optional, or_, param_of, param_refs, patch_strategy, raw_param, string_type, usage)
from vela_definitions.roles import define_trait
from vela_definitions.kinds import service_account

p = param_refs()
ctx = context()
binding = def_("Binding")
privileges = def_("Privileges")
role = def_("Role")
account = def_("account")
kind = def_("kind")
name = def_("name")
privileges_ = def_("privileges")
account_ = local("account")
cluster = local("cluster")
clusterName = local("clusterName")
granted = local("granted")
namespaced = local("namespaced")
p_ = local("p")

print(define_trait(
	"service-account",
	helpers={
		# What one RBAC rule allows.
		privileges: {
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
			"scope": one_of("cluster").default("namespace"),
		},
		# A Role or ClusterRole granting the privileges given.
		role: {
			kind: enum_type("Role", "ClusterRole"),
			name: string_type,
			privileges_: list_type(privileges),
			"apiVersion": "rbac.authorization.k8s.io/v1",
			"kind": kind,
			"metadata": {
				"name": name,
			},
			"rules": [
				each(For("p", privileges_), {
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
		binding: {
			kind: enum_type("Role", "ClusterRole"),
			name: string_type,
			account: string_type,
			"apiVersion": "rbac.authorization.k8s.io/v1",
			"kind": add(kind, "Binding"),
			"metadata": {
				"name": name,
			},
			"roleRef": {
				"apiGroup": "rbac.authorization.k8s.io",
				"kind": kind,
				"name": name,
			},
			"subjects": [
				{
					"kind": "ServiceAccount",
					"name": account,
					If(eq(kind, "ClusterRole")): {
						"namespace": ctx.namespace,
					},
				},
			],
		},
	},
	more={
		Doc("patch"): patch_strategy("retainKeys"),
		Let("account"): p.name,
		Let("clusterName"): fmt("{}:{}", ctx.namespace, account_),
		Let("granted"): one_of([]).default(p.privileges),
		Let("cluster"): [
			each(clauses(For("p", granted), If(eq(p_.scope, "cluster"))), p_),
		],
		Let("namespaced"): [
			each(clauses(For("p", granted), If(eq(p_.scope, "namespace"))), p_),
		],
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
		"privileges": param_of(list_type(privileges)).describe("Specify the privileges of the ServiceAccount, if not empty, RoleBindings(ClusterRoleBindings) will be created").optional(),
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
					"name": account_,
				},
			}),
		},
		"cluster-role": {
			"when": gt(len_(cluster), 0),
			"resource": all_of(role, {
				kind: "ClusterRole",
				name: clusterName,
				privileges_: cluster,
			}),
		},
		"cluster-role-binding": {
			"when": gt(len_(cluster), 0),
			"resource": all_of(binding, {
				kind: "ClusterRole",
				name: clusterName,
				account: account_,
			}),
		},
		"role": {
			"when": gt(len_(namespaced), 0),
			"resource": all_of(role, {
				kind: "Role",
				name: account_,
				privileges_: namespaced,
			}),
		},
		"role-binding": {
			"when": gt(len_(namespaced), 0),
			"resource": all_of(binding, {
				kind: "Role",
				name: account_,
				account: account_,
			}),
		},
	},
))
