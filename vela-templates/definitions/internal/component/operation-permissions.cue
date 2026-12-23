"operation-permissions": {
	type: "component"
	annotations: {}
	labels: {}
	description: "The ServiceAccount an OperationTemplate runs as, what it may do in each namespace, and who may write templates that name it."
	attributes: workload: type: "autodetects.core.oam.dev"
}
template: {
	#Subject: {
		kind: "Group" | "User" | "ServiceAccount"
		name: string
		// +usage=The namespace of a ServiceAccount
		namespace?: string
	}
	parameter: {
		// +usage=The account's name, as an OperationTemplate in this namespace writes it in runAs. Defaults to the component's name
		serviceAccountName?: string
		// +usage=The namespaces whose Operations it may do this in
		namespaces: [...string]
		// +usage=What it may do there, written as the template's runAs.requires is
		rules: [...{
			// +usage=The API groups of the resources. An empty one is the core group
			apiGroups: [...string]
			resources: [...string]
			verbs: [...string]
			// +ui:advanced
			resourceNames?: [...string]
		}]
		// +usage=Who may write an OperationTemplate that names the account
		templateAuthors?: [...#Subject]
	}

	_account: [if parameter.serviceAccountName != _|_ {parameter.serviceAccountName}, context.name][0]
	_rbac: "rbac.authorization.k8s.io"

	// Only an Application in vela-system may give the account anything in a namespace other than its own.
	_refusedVerbs: ["escalate", "bind", "impersonate"]
	_refusedResources: "^([*]|roles|clusterroles|users|groups|serviceaccounts|uids|userextras/.*)$"
	errs: [
		if context.appNamespace != "vela-system" for ns in parameter.namespaces if ns != context.namespace {
			"an Application in \(context.appNamespace) may not grant access in namespace \(ns)"
		},
		if context.appNamespace != "vela-system" for r in parameter.rules for v in r.verbs for no in _refusedVerbs if v == no {
			"the \(v) verb may not be granted from namespace \(context.appNamespace)"
		},
		if context.appNamespace != "vela-system" for r in parameter.rules for v in r.verbs if v == "*" for of in r.resources if of =~ _refusedResources {
			"the * verb may not be granted on \(of) from namespace \(context.appNamespace)"
		},
		if parameter.templateAuthors != _|_ for s in parameter.templateAuthors if s.kind == "ServiceAccount" && s.namespace == _|_ {
			"templateAuthors: ServiceAccount \(s.name) needs its namespace"
		},
	]

	output: {
		apiVersion: "v1"
		kind:       "ServiceAccount"
		metadata: name: _account
	}
	outputs: {
		for ns in parameter.namespaces {
			"role-\(ns)": {
				apiVersion: "\(_rbac)/v1"
				kind:       "Role"
				metadata: {
					name:      "operation-\(_account)"
					namespace: ns
				}
				rules: parameter.rules
			}
			"role-binding-\(ns)": {
				apiVersion: "\(_rbac)/v1"
				kind:       "RoleBinding"
				metadata: {
					name:      "operation-\(_account)"
					namespace: ns
				}
				roleRef: {
					apiGroup: _rbac
					kind:     "Role"
					name:     "operation-\(_account)"
				}
				subjects: [{
					kind:      "ServiceAccount"
					name:      _account
					namespace: context.namespace
				}]
			}
		}
		if parameter.templateAuthors != _|_ {
			// The use verb is KubeVela's own: it lets nobody do anything with the account but name it.
			"use-role": {
				apiVersion: "\(_rbac)/v1"
				kind:       "Role"
				metadata: name: "use-\(_account)"
				rules: [{
					apiGroups: [""]
					resources: ["serviceaccounts"]
					resourceNames: [_account]
					verbs: ["use"]
				}]
			}
			"use-role-binding": {
				apiVersion: "\(_rbac)/v1"
				kind:       "RoleBinding"
				metadata: name: "use-\(_account)"
				roleRef: {
					apiGroup: _rbac
					kind:     "Role"
					name:     "use-\(_account)"
				}
				subjects: [for s in parameter.templateAuthors {
					kind: s.kind
					name: s.name
					if s.kind == "ServiceAccount" && s.namespace != _|_ {
						namespace: s.namespace
					}
					if s.kind != "ServiceAccount" {
						apiGroup: _rbac
					}
				}]
			}
		}
	}
}
