"""service-account, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"trait",
	"service-account",
	{
		"description": "Specify serviceAccount for your workload which follows the pod spec in path 'spec.template'.",
		"podDisruptive": False,
		"appliesTo": [
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
		],
		"params": decl({
			"name": string().describe("Specify the name of ServiceAccount"),
			"create": boolean().describe("Specify whether to create new ServiceAccount or not").default(False),
			"privileges": cue_type("[...#Privileges]").describe("Specify the privileges of the ServiceAccount, if not empty, RoleBindings(ClusterRoleBindings) will be created").optional(),
		}),
		Doc("patch"): "+patchStrategy=retainKeys",
		"patch": {
			"spec": {
				"template": {
					"spec": {
						"serviceAccountName": p.name,
					},
				},
			},
		},
		Let("account"): p.name,
		Let("clusterName"): cue("\"\\(context.namespace):\\(account)\""),
		Let("granted"): cue("*params.privileges.value | []"),
		Let("cluster"): cue("[for p in granted if p.scope == \"cluster\" {p}]"),
		Let("namespaced"): cue("[for p in granted if p.scope == \"namespace\" {p}]"),
		"outputs": {
			"service-account": {
				"when": p.create,
				"resource": {
					"apiVersion": "v1",
					"kind": "ServiceAccount",
					"metadata": {
						"name": cue("account"),
					},
				},
			},
			"cluster-role": {
				"when": cue("len(cluster) \u003e 0"),
				"resource": all_of(cue("#Role"), {
					"#kind": "ClusterRole",
					"#name": cue("clusterName"),
					"#privileges": cue("cluster"),
				}),
			},
			"cluster-role-binding": {
				"when": cue("len(cluster) \u003e 0"),
				"resource": all_of(cue("#Binding"), {
					"#kind": "ClusterRole",
					"#name": cue("clusterName"),
					"#account": cue("account"),
				}),
			},
			"role": {
				"when": cue("len(namespaced) \u003e 0"),
				"resource": all_of(cue("#Role"), {
					"#kind": "Role",
					"#name": cue("account"),
					"#privileges": cue("namespaced"),
				}),
			},
			"role-binding": {
				"when": cue("len(namespaced) \u003e 0"),
				"resource": all_of(cue("#Binding"), {
					"#kind": "Role",
					"#name": cue("account"),
					"#account": cue("account"),
				}),
			},
		},
	},
	helpers={
		# What one RBAC rule allows.
		"#Privileges": {
			Doc("verbs"): "+usage=Specify the verbs to be allowed for the resource",
			"verbs": cue("[...string]"),
			Doc("apiGroups?"): "+usage=Specify the apiGroups of the resource",
			"apiGroups?": cue("[...string]"),
			Doc("resources?"): "+usage=Specify the resources to be allowed",
			"resources?": cue("[...string]"),
			Doc("resourceNames?"): "+usage=Specify the resourceNames to be allowed",
			"resourceNames?": cue("[...string]"),
			Doc("nonResourceURLs?"): "+usage=Specify the resource url to be allowed",
			"nonResourceURLs?": cue("[...string]"),
			Doc("scope"): "+usage=Specify the scope of the privileges, default to be namespace scope",
			"scope": cue("*\"namespace\" | \"cluster\""),
		},
		# A Role or ClusterRole granting the privileges given.
		"#Role": {
			"#kind": cue("\"Role\" | \"ClusterRole\""),
			"#name": cue("string"),
			"#privileges": cue("[...#Privileges]"),
			"apiVersion": "rbac.authorization.k8s.io/v1",
			"kind": cue("#kind"),
			"metadata": {
				"name": cue("#name"),
			},
			"rules": [
				each(For("p", cue("#privileges")), {
					"verbs": cue("p.verbs"),
					If(cue("p.apiGroups").is_set()): {
						"apiGroups": cue("p.apiGroups"),
					},
					If(cue("p.resources").is_set()): {
						"resources": cue("p.resources"),
					},
					If(cue("p.resourceNames").is_set()): {
						"resourceNames": cue("p.resourceNames"),
					},
					If(cue("p.nonResourceURLs").is_set()): {
						"nonResourceURLs": cue("p.nonResourceURLs"),
					},
				}),
			],
		},
		# A RoleBinding or ClusterRoleBinding of the role of the same name to the ServiceAccount.
		"#Binding": {
			"#kind": cue("\"Role\" | \"ClusterRole\""),
			"#name": cue("string"),
			"#account": cue("string"),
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
))
