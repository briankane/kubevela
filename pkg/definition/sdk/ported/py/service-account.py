"""service-account, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, fmt, string
from vela_definitions.define import (If, Let, add, context, decl, def_, enum_type, eq, gt, len_, list_for, list_type,
                                     local, marked, matches, ne, one_of, only_if, optional, param_of, param_refs,
                                     string_type, then_for)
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
refusedResources = local("refusedResources")
refusedVerbs = local("refusedVerbs")

print(define_trait(
	"service-account",
	helpers={
		# What one RBAC rule allows.
		privileges: {
			"verbs": marked(list_type(string_type)).usage("Specify the verbs to be allowed for the resource"),
			optional("apiGroups"): marked(list_type(string_type)).usage("Specify the apiGroups of the resource"),
			optional("resources"): marked(list_type(string_type)).usage("Specify the resources to be allowed"),
			optional("resourceNames"): marked(list_type(string_type)).usage("Specify the resourceNames to be allowed"),
			optional("nonResourceURLs"): marked(list_type(string_type)).usage("Specify the resource url to be allowed"),
			"scope": marked(one_of("cluster").default("namespace")).usage("Specify the scope of the privileges, default to be namespace scope"),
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
			"rules": list_for(privileges_, lambda privilege: {
					"verbs": privilege.verbs,
					If(privilege.apiGroups.is_set()): {
						"apiGroups": privilege.apiGroups,
					},
					If(privilege.resources.is_set()): {
						"resources": privilege.resources,
					},
					If(privilege.resourceNames.is_set()): {
						"resourceNames": privilege.resourceNames,
					},
					If(privilege.nonResourceURLs.is_set()): {
						"nonResourceURLs": privilege.nonResourceURLs,
					},
				}),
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
		Let("account"): p.name,
		Let("clusterName"): fmt("{}:{}", ctx.namespace, account_),
		Let("granted"): one_of([]).default(p.privileges),
		Let("cluster"): list_for(granted, lambda granted2: only_if(eq(granted2.scope, "cluster"), granted2)),
		Let("namespaced"): list_for(granted, lambda granted2: only_if(eq(granted2.scope, "namespace"), granted2)),
		# For an Application outside vela-system a Role may not grant escalate, bind or impersonate,
		# nor the * verb on the resources those verbs act on, unless
		# --legacy-service-account-role-verbs lets the rule through.
		Let("refusedVerbs"): [
			"escalate",
			"bind",
			"impersonate",
		],
		Let("refusedResources"): "^([*]|roles|clusterroles|users|groups|serviceaccounts|uids|userextras/.*)$",
	},
	description="Specify serviceAccount for your workload which follows the pod spec in path 'spec.template'.",
	params=decl({
		"name": string().describe("Specify the name of ServiceAccount"),
		"create": boolean().describe("Specify whether to create new ServiceAccount or not").default(False),
		"privileges": param_of(list_type(privileges)).describe("Specify the privileges of the ServiceAccount, if not empty, RoleBindings(ClusterRoleBindings) will be created").optional(),
	}),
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
			"resource": role.with_({
				kind: "ClusterRole",
				name: clusterName,
				privileges_: cluster,
			}),
		},
		"cluster-role-binding": {
			"when": gt(len_(cluster), 0),
			"resource": binding.with_({
				kind: "ClusterRole",
				name: clusterName,
				account: account_,
			}),
		},
		"role": {
			"when": gt(len_(namespaced), 0),
			"resource": role.with_({
				kind: "Role",
				name: account_,
				privileges_: namespaced,
			}),
		},
		"role-binding": {
			"when": gt(len_(namespaced), 0),
			"resource": binding.with_({
				kind: "Role",
				name: account_,
				account: account_,
			}),
		},
	},
	podDisruptive=False,
	appliesTo=[
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	],
	patch=marked({
		"spec": {
			"template": {
				"spec": {
					"serviceAccountName": p.name,
				},
			},
		},
	}).patch_strategy("retainKeys"),
	legacyErrors={
		"service-account-role-verbs": [
			only_if(ne(ctx.appNamespace, "vela-system"), list_for(namespaced, lambda namespaced2: then_for(namespaced2.verbs, lambda verb: then_for(refusedVerbs, lambda refusedVerb: only_if(eq(verb, refusedVerb), fmt("the {} verb may not be granted to a ServiceAccount in namespace {}", refusedVerb, ctx.namespace)))))),
			only_if(ne(ctx.appNamespace, "vela-system"), list_for(namespaced, lambda namespaced2: only_if(namespaced2.resources.is_set(), then_for(namespaced2.verbs, lambda verb: only_if(eq(verb, "*"), then_for(namespaced2.resources, lambda resource: only_if(matches(resource, refusedResources), fmt("the * verb may not be granted on {} to a ServiceAccount in namespace {}", resource, ctx.namespace)))))))),
		],
	},
))
