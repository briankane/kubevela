import "vela/definition"

// What one RBAC rule allows.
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

"service-account": definition.#Trait & {
	description:   "Specify serviceAccount for your workload which follows the pod spec in path 'spec.template'."
	podDisruptive: false
	appliesTo: ["deployments.apps", "statefulsets.apps", "daemonsets.apps", "jobs.batch"]
	params: {
		name: {type: string, required: true, description: "Specify the name of ServiceAccount"}
		create: {type: bool, default: false, description: "Specify whether to create new ServiceAccount or not"}
		privileges: {type: [...#Privileges], description: "Specify the privileges of the ServiceAccount, if not empty, RoleBindings(ClusterRoleBindings) will be created"}
	}

	// +patchStrategy=retainKeys
	patch: spec: template: spec: serviceAccountName: params.name.value

	let account = params.name.value
	let clusterName = "\(context.namespace):\(account)"
	let granted = *params.privileges.value | []
	let cluster = [for p in granted if p.scope == "cluster" {p}]
	let namespaced = [for p in granted if p.scope == "namespace" {p}]

	// For an Application outside vela-system a Role may not grant escalate, bind or impersonate,
	// nor the * verb on the resources those verbs act on, unless
	// --legacy-service-account-role-verbs lets the rule through.
	let refusedVerbs = ["escalate", "bind", "impersonate"]
	let refusedResources = "^([*]|roles|clusterroles|users|groups|serviceaccounts|uids|userextras/.*)$"
	legacyErrors: "service-account-role-verbs": [
		if context.appNamespace != "vela-system" for p in namespaced for v in p.verbs for r in refusedVerbs if v == r {
			"the \(r) verb may not be granted to a ServiceAccount in namespace \(context.namespace)"
		},
		if context.appNamespace != "vela-system" for p in namespaced if p.resources != _|_ for v in p.verbs if v == "*" for r in p.resources if r =~ refusedResources {
			"the * verb may not be granted on \(r) to a ServiceAccount in namespace \(context.namespace)"
		},
	]
	outputs: {
		"service-account": {
			when: params.create.value
			resource: {
				apiVersion: "v1"
				kind:       "ServiceAccount"
				metadata: name: account
			}
		}
		"cluster-role": {
			when: len(cluster) > 0
			resource: #Role & {#kind: "ClusterRole", #name: clusterName, #privileges: cluster}
		}
		"cluster-role-binding": {
			when: len(cluster) > 0
			resource: #Binding & {#kind: "ClusterRole", #name: clusterName, #account: account}
		}
		role: {
			when: len(namespaced) > 0
			resource: #Role & {#kind: "Role", #name: account, #privileges: namespaced}
		}
		"role-binding": {
			when: len(namespaced) > 0
			resource: #Binding & {#kind: "Role", #name: account, #account: account}
		}
	}
}
