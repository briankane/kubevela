"operation-access": {
	type: "component"
	annotations: {}
	labels: {}
	description: "Who may run Operations of which templates in a namespace, and against which of its Applications, or approve them. For an Application in vela-system."
	attributes: workload: type: "autodetects.core.oam.dev"
}
template: {
	#Templates: {
		// +usage=The namespace the templates are in
		namespace: *"vela-system" | string
		// +usage=The templates' names
		names: [...string]
	}
	parameter: {
		// +usage=The namespace the Applications are in, where the Operations are created
		namespace: string
		// +usage=Who is given this
		subjects: [...{
			kind: "Group" | "User" | "ServiceAccount"
			name: string
			// +usage=The namespace of a ServiceAccount
			namespace?: string
		}]
		// +usage=The OperationTemplates they may run
		templates?: [...#Templates]
		// +usage=The Applications they may run them against. Every one in the namespace if left out
		applications?: [...string]
		// +usage=The clusters they may run them in. Every one if left out
		clusters?: [...string]
		// +usage=Whether they may run a template with a step that can't be undone
		allowIrreversible: *false | bool
		// +usage=The OperationTemplates whose Operations they may approve. Nobody may approve one they started
		approves?: [...#Templates]
	}

	_rbac: "rbac.authorization.k8s.io"
	_core: "core.oam.dev"

	// The namespace's own people would otherwise give themselves any template.
	errs: [
		if context.appNamespace != "vela-system" {
			"access to Operations is granted from vela-system, not from namespace \(context.appNamespace)"
		},
		if parameter.templates == _|_ && parameter.approves == _|_ {
			"templates or approves is needed"
		},
		for s in parameter.subjects if s.kind == "ServiceAccount" && s.namespace == _|_ {
			"subjects: ServiceAccount \(s.name) needs its namespace"
		},
	]

	// A template goes by <namespace>.<name> in the namespace it is run in.
	_runs: [if parameter.templates != _|_ for t in parameter.templates for n in t.names {"\(t.namespace).\(n)"}]
	_approves: [if parameter.approves != _|_ for t in parameter.approves for n in t.names {"\(t.namespace).\(n)"}]

	// Whether any Application, and any cluster, is granted: an empty list is none of them, a missing one every one.
	_anyApplication: [if parameter.applications != _|_ {len(parameter.applications) > 0}, true][0]
	_anyCluster: [if parameter.clusters != _|_ {len(parameter.clusters) > 0}, true][0]

	output: {
		apiVersion: "\(_rbac)/v1"
		kind:       "Role"
		metadata: {
			name:      "operations-\(context.name)"
			namespace: parameter.namespace
		}
		rules: [
			{
				apiGroups: [_core]
				resources: ["operations"]
				verbs: ["get", "list", "watch", if len(_runs) > 0 {"create"}, if len(_runs) > 0 {"delete"}]
			},
			{
				// A person may write only a request here: to restart, resume, suspend, terminate or approve.
				apiGroups: [_core]
				resources: ["operations/status"]
				verbs: ["patch", "update"]
			},
			{
				// What may be run, as vela op list and VelaUX ask it.
				apiGroups: ["vela.oam.dev"]
				resources: ["operationtemplates", "destinations"]
				verbs: ["get", "list"]
			},
			// An empty resourceNames would mean every one.
			if len(_runs) > 0 {
				apiGroups: [_core]
				resources: ["operationtemplates"]
				resourceNames: _runs
				verbs: ["invoke"]
			},
			if len(_runs) > 0 && _anyApplication {
				apiGroups: [_core]
				resources: ["applications"]
				if parameter.applications != _|_ {
					resourceNames: parameter.applications
				}
				verbs: ["get", "operate", if parameter.allowIrreversible {"operate-irreversible"}]
			},
			if len(_runs) > 0 && _anyCluster {
				apiGroups: ["cluster.\(_core)"]
				resources: ["virtualclusters"]
				if parameter.clusters != _|_ {
					resourceNames: parameter.clusters
				}
				verbs: ["operate"]
			},
			if len(_approves) > 0 {
				apiGroups: [_core]
				resources: ["operationtemplates"]
				resourceNames: _approves
				verbs: ["approve"]
			},
		]
	}
	outputs: binding: {
		apiVersion: "\(_rbac)/v1"
		kind:       "RoleBinding"
		metadata: {
			name:      "operations-\(context.name)"
			namespace: parameter.namespace
		}
		roleRef: {
			apiGroup: _rbac
			kind:     "Role"
			name:     "operations-\(context.name)"
		}
		subjects: [for s in parameter.subjects {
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
