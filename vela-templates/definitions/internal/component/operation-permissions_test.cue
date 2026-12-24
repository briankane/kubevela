import "vela/test"

_of: {
	definition: "operation-permissions"
	context: {name: "op-backup", namespace: string | *"vela-system"}
	parameter: {...}
}
_jobs: {apiGroups: ["batch"], resources: ["jobs"], verbs: ["create", "get"]}
_role: {apiVersion: "rbac.authorization.k8s.io/v1", kind: "Role"}
_binding: {apiVersion: "rbac.authorization.k8s.io/v1", kind: "RoleBinding"}

"the account gets a Role in each namespace it serves": test.#ComponentRender & _of & {
	parameter: {namespaces: ["payments", "orders"], rules: [_jobs]}
	expect: {
		output: {apiVersion: "v1", kind: "ServiceAccount", metadata: name: "op-backup"}
		outputs: {
			"role-payments": _role & {metadata: {name: "operation-op-backup", namespace: "payments"}, rules: [_jobs]}
			"role-binding-payments": _binding & {
				metadata: {name: "operation-op-backup", namespace: "payments"}
				roleRef: {apiGroup: "rbac.authorization.k8s.io", kind: "Role", name: "operation-op-backup"}
				subjects: [{kind: "ServiceAccount", name: "op-backup", namespace: "vela-system"}]
			}
			"role-orders": _role & {metadata: namespace: "orders"}
			"role-binding-orders": _binding & {metadata: namespace: "orders"}
		} @exact()
	}
}

"to some objects only, if they are named": test.#ComponentRender & _of & {
	_secret: {apiGroups: [""], resources: ["secrets"], verbs: ["get"], resourceNames: ["db-creds"]}
	parameter: {namespaces: ["payments"], rules: [_secret]}
	expect: outputs: "role-payments": rules: [_secret]
}

"the account can have a name of its own, and people who may use it": test.#ComponentRender & _of & {
	parameter: {
		serviceAccountName: "backups"
		namespaces: []
		rules: []
		templateAuthors: [{kind: "Group", name: "platform"}, {kind: "ServiceAccount", name: "ci", namespace: "build"}]
	}
	expect: {
		output: metadata: name: "backups"
		outputs: {
			"use-role": _role & {
				metadata: name: "use-backups"
				rules: [{apiGroups: [""], resources: ["serviceaccounts"], resourceNames: ["backups"], verbs: ["use"]}]
			}
			"use-role-binding": _binding & {
				metadata: name: "use-backups"
				roleRef: {apiGroup: "rbac.authorization.k8s.io", kind: "Role", name: "use-backups"}
				subjects: [
					{kind: "Group", name: "platform", apiGroup: "rbac.authorization.k8s.io", namespace?: _|_},
					{kind: "ServiceAccount", name: "ci", namespace: "build", apiGroup?: _|_},
				]
			}
		} @exact()
	}
}

"a namespace may give an account access to itself": test.#ComponentRender & _of & {
	context: {name: "op-backup", namespace: "payments"}
	parameter: {namespaces: ["payments"], rules: [_jobs]}
	expect: outputs: "role-payments": rules: [_jobs]
}

"but not to another": test.#ComponentRender & _of & {
	context: {name: "op-backup", namespace: "payments"}
	parameter: {namespaces: ["payments", "orders"], rules: [_jobs]}
	expect: error: user: [=~"an Application in payments may not grant access in namespace orders"]
}

"nor the means to more": test.#ComponentRender & _of & {
	context: {name: "op-backup", namespace: "payments"}
	parameter: {namespaces: ["payments"], rules: [{apiGroups: ["rbac.authorization.k8s.io"], resources: ["roles"], verbs: ["bind"]}]}
	expect: error: user: [=~"the bind verb may not be granted from namespace payments"]
}

"nor every verb on what gives it": test.#ComponentRender & _of & {
	context: {name: "op-backup", namespace: "payments"}
	parameter: {namespaces: ["payments"], rules: [{apiGroups: [""], resources: ["pods", "serviceaccounts"], verbs: ["*"]}]}
	expect: error: user: [=~"the [*] verb may not be granted on serviceaccounts from namespace payments"]
}

"a ServiceAccount that may use it needs its namespace": test.#ComponentRender & _of & {
	parameter: {namespaces: [], rules: [], templateAuthors: [{kind: "ServiceAccount", name: "ci"}]}
	expect: error: user: [=~"templateAuthors: ServiceAccount ci needs its namespace"]
}
