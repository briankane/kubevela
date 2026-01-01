import "vela/test"

// An object that names no namespace is applied into default, as the kube
// provider defaults it, not into the step's namespace.
"applies the object to the cluster": test.#WorkflowStepExec & {
	definition: "apply-object"
	parameter: value: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "applied", data: tier: "gold"}
	expect: {
		phase: "succeeded"
		calls: "vela/kube": "#Apply": [{$params: {cluster: "", value: metadata: name: "applied"}}]
		resources: [{apiVersion: "v1", kind: "ConfigMap", metadata: {name: "applied", namespace: "default"}, data: tier: "gold"}]
	}
}

"updates an object that already exists": test.#WorkflowStepExec & {
	definition: "apply-object"
	parameter: value: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: "updated", namespace: "shop"}, data: tier: "gold"}
	resources: [{apiVersion: "v1", kind: "ConfigMap", metadata: {name: "updated", namespace: "shop"}, data: {tier: "silver", region: "eu"}}]
	expect: {
		phase: "succeeded"
		resources: [{apiVersion: "v1", kind: "ConfigMap", metadata: {name: "updated", namespace: "shop"}, data: tier: "gold"}]
	}
}

"passes the cluster through": test.#WorkflowStepExec & {
	definition: "apply-object"
	parameter: {value: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "elsewhere"}, cluster: "eu-1"}
	mocks: "vela/kube": "#Apply": $returns: value: {}
	expect: calls: "vela/kube": "#Apply": [{$params: cluster: "eu-1"}]
}

"an object the API server rejects fails the step": test.#WorkflowStepExec & {
	definition: "apply-object"
	parameter: value: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "Not_A_Valid_Name"}
	expect: {
		phase:   "failed"
		message: =~"Not_A_Valid_Name"
	}
}

// An environment stands for its namespace, and its cluster where it has one.
_project: context: project: environments: {prod: {namespace: "shop-web-prod", clusters: ["eu", "us"]}, dev: {namespace: "shop-web-dev", clusters: ["eu"]}}

"uses the environment's namespace and only cluster": test.#WorkflowStepExec & _project & {
	definition: "apply-object"
	parameter: {value: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "x"}, environment: "dev"}
	mocks: "vela/kube": "#Apply": $returns: value: {}
	expect: calls: "vela/kube": "#Apply": [{$params: {cluster: "eu", value: metadata: namespace: "shop-web-dev"}}]
}

"cluster picks one of the environment's": test.#WorkflowStepExec & _project & {
	definition: "apply-object"
	parameter: {value: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "x"}, environment: "prod", cluster: "us"}
	mocks: "vela/kube": "#Apply": $returns: value: {}
	expect: calls: "vela/kube": "#Apply": [{$params: {cluster: "us", value: metadata: namespace: "shop-web-prod"}}]
}

"an environment on several clusters needs one named": test.#WorkflowStepExec & _project & {
	definition: "apply-object"
	parameter: {value: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "x"}, environment: "prod"}
	expect: {phase: "failed", message: =~"environment prod is on several clusters: set cluster"}
}

"a cluster the environment is not on is refused": test.#WorkflowStepExec & _project & {
	definition: "apply-object"
	parameter: {value: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "x"}, environment: "dev", cluster: "us"}
	expect: {phase: "failed", message: =~"environment dev is not on cluster us"}
}

"an environment the project does not have is refused": test.#WorkflowStepExec & _project & {
	definition: "apply-object"
	parameter: {value: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "x"}, environment: "qa"}
	expect: {phase: "failed", message: =~"the project has no environment qa"}
}
