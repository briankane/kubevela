"""service-account, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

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
				"resource": cue("#Role \u0026 {#kind: \"ClusterRole\", #name: clusterName, #privileges: cluster}"),
			},
			"cluster-role-binding": {
				"when": cue("len(cluster) \u003e 0"),
				"resource": cue("#Binding \u0026 {#kind: \"ClusterRole\", #name: clusterName, #account: account}"),
			},
			"role": {
				"when": cue("len(namespaced) \u003e 0"),
				"resource": cue("#Role \u0026 {#kind: \"Role\", #name: account, #privileges: namespaced}"),
			},
			"role-binding": {
				"when": cue("len(namespaced) \u003e 0"),
				"resource": cue("#Binding \u0026 {#kind: \"Role\", #name: account, #account: account}"),
			},
		},
	},
	prelude=r'''// What one RBAC rule allows.
#Privileges: {
	// +usage=Specify the verbs to be allowed for the resource
	verbs: [...string]
	// +usage=Specify the apiGroups of the resource
	apiGroups?: [...string]
	// +usage=Specify the resources to be allowed
	resources?: [...string]
	// +usage=Specify the resourceNames to be allowed
	resourceNames?: [...string]
	// +usage=Specify the resource url to be allowed
	nonResourceURLs?: [...string]
	// +usage=Specify the scope of the privileges, default to be namespace scope
	scope: *"namespace" | "cluster"
}

// A Role or ClusterRole granting the privileges given.
#Role: {
	#kind: "Role" | "ClusterRole"
	#name: string
	#privileges: [...#Privileges]
	apiVersion: "rbac.authorization.k8s.io/v1"
	kind:       #kind
	metadata: name: #name
	rules: [for p in #privileges {
		verbs: p.verbs
		if p.apiGroups != _|_ {apiGroups: p.apiGroups}
		if p.resources != _|_ {resources: p.resources}
		if p.resourceNames != _|_ {resourceNames: p.resourceNames}
		if p.nonResourceURLs != _|_ {nonResourceURLs: p.nonResourceURLs}
	}]
}

// A RoleBinding or ClusterRoleBinding of the role of the same name to the ServiceAccount.
#Binding: {
	#kind:      "Role" | "ClusterRole"
	#name:      string
	#account:   string
	apiVersion: "rbac.authorization.k8s.io/v1"
	kind:       #kind + "Binding"
	metadata: name: #name
	roleRef: {
		apiGroup: "rbac.authorization.k8s.io"
		kind:     #kind
		name:     #name
	}
	subjects: [{
		kind: "ServiceAccount"
		name: #account
		if #kind == "ClusterRole" {namespace: context.namespace}
	}]
}
''',
))
