import (
	"vela/test"
	"vela/kube"
)

tidy: kube.#Delete & {$params: value: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: "exported", namespace: "export2config-target"}}} @afterEach()

"exports the data to a ConfigMap in the step's namespace": test.#WorkflowStepExec & {
	definition: "export2config"
	parameter: {configName: "exported", data: {host: "db.local", port: "5432"}}
	expect: {
		phase: "succeeded"
		calls: "vela/kube": "#Apply": [{$params: {cluster: "", value: {kind: "ConfigMap", metadata: name: "exported"}}}]
		resources: [{apiVersion: "v1", kind: "ConfigMap", metadata: name: "exported", data: {host: "db.local", port: "5432"} @exact()}]
	}
}

"exports into the given namespace": test.#WorkflowStepExec & {
	definition: "export2config"
	parameter: {configName: "exported", namespace: "export2config-target", data: tier: "gold"}
	resources: [{apiVersion: "v1", kind: "ConfigMap", metadata: {name: "marker", namespace: "export2config-target"}}]
	expect: {
		phase: "succeeded"
		resources: [{apiVersion: "v1", kind: "ConfigMap", metadata: {name: "exported", namespace: "export2config-target"}, data: tier: "gold"}]
	}
}

"updates a ConfigMap that exists, keeping keys it does not set": test.#WorkflowStepExec & {
	definition: "export2config"
	parameter: {configName: "exported", data: tier: "gold"}
	resources: [{apiVersion: "v1", kind: "ConfigMap", metadata: name: "exported", data: {tier: "silver", keep: "me"}}]
	expect: resources: [{apiVersion: "v1", kind: "ConfigMap", metadata: name: "exported", data: {tier: "gold", keep: "me"} @exact()}]
}

"passes the cluster through": test.#WorkflowStepExec & {
	definition: "export2config"
	parameter: {configName: "exported", data: tier: "gold", cluster: "eu-1"}
	mocks: "vela/kube": "#Apply": $returns: value: {}
	expect: {
		phase: "succeeded"
		calls: "vela/kube": "#Apply": [{$params: cluster: "eu-1"}]
	}
}

"the ConfigMap name is required": test.#WorkflowStepExec & {
	definition: "export2config"
	parameter: data: tier: "gold"
	expect: {
		phase:   "failed"
		message: =~"parameter.configName"
	}
}

// An environment stands for its namespace, and its cluster where it has one.
_project: context: project: environments: {prod: {namespace: "shop-web-prod", clusters: ["eu", "us"]}, dev: {namespace: "shop-web-dev", clusters: ["eu"]}}

"uses the environment's namespace and only cluster": test.#WorkflowStepExec & _project & {
	definition: "export2config"
	parameter: {configName: "x", data: a: "b", environment: "dev"}
	mocks: "vela/kube": "#Apply": $returns: value: {}
	expect: calls: "vela/kube": "#Apply": [{$params: {cluster: "eu", value: metadata: namespace: "shop-web-dev"}}]
}

"cluster picks one of the environment's": test.#WorkflowStepExec & _project & {
	definition: "export2config"
	parameter: {configName: "x", data: a: "b", environment: "prod", cluster: "us"}
	mocks: "vela/kube": "#Apply": $returns: value: {}
	expect: calls: "vela/kube": "#Apply": [{$params: {cluster: "us", value: metadata: namespace: "shop-web-prod"}}]
}

"an environment on several clusters needs one named": test.#WorkflowStepExec & _project & {
	definition: "export2config"
	parameter: {configName: "x", data: a: "b", environment: "prod"}
	expect: {phase: "failed", message: =~"environment prod is on several clusters: set cluster"}
}

"a cluster the environment is not on is refused": test.#WorkflowStepExec & _project & {
	definition: "export2config"
	parameter: {configName: "x", data: a: "b", environment: "dev", cluster: "us"}
	expect: {phase: "failed", message: =~"environment dev is not on cluster us"}
}

"an environment the project does not have is refused": test.#WorkflowStepExec & _project & {
	definition: "export2config"
	parameter: {configName: "x", data: a: "b", environment: "qa"}
	expect: {phase: "failed", message: =~"the project has no environment qa"}
}
