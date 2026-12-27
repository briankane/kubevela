import (
	"vela/test"
	"vela/kube"
)

tidy: kube.#Delete & {$params: value: {apiVersion: "v1", kind: "Secret", metadata: {name: "creds", namespace: "export2secret-target"}}} @afterEach()

"exports the data to an Opaque Secret in the step's namespace": test.#WorkflowStepExec & {
	definition: "export2secret"
	parameter: {secretName: "creds", data: {user: "admin", password: "s3cret"}}
	expect: {
		phase: "succeeded"
		calls: "vela/kube": "#Apply": [{$params: {
			cluster: ""
			value: {kind: "Secret", metadata: name: "creds", stringData: {user: "admin", password: "s3cret"}, type?: _|_}
		}}]
		resources: [{
			apiVersion: "v1"
			kind:       "Secret"
			metadata: name: "creds"
			type: "Opaque"
			data: {user: "YWRtaW4=", password: "czNjcmV0"} @exact()
		}]
	}
}

"exports into the given namespace": test.#WorkflowStepExec & {
	definition: "export2secret"
	parameter: {secretName: "creds", namespace: "export2secret-target", data: user: "admin"}
	resources: [{apiVersion: "v1", kind: "ConfigMap", metadata: {name: "marker", namespace: "export2secret-target"}}]
	expect: resources: [{apiVersion: "v1", kind: "Secret", metadata: {name: "creds", namespace: "export2secret-target"}, data: user: "YWRtaW4="}]
}

"sets the given type": test.#WorkflowStepExec & {
	definition: "export2secret"
	parameter: {secretName: "creds", type: "kubernetes.io/basic-auth", data: {username: "admin", password: "s3cret"}}
	expect: resources: [{apiVersion: "v1", kind: "Secret", metadata: name: "creds", type: "kubernetes.io/basic-auth"}]
}

_registry: {
	definition: "export2secret"
	parameter: {
		secretName: "pull"
		kind:       "docker-registry"
		data: {}
		dockerRegistry: {username: "bot", password: "s3cret"}
	}
}

"builds a docker config for Docker Hub by default": test.#WorkflowStepExec & _registry & {
	expect: {
		phase: "succeeded"
		calls: "vela/kube": "#Apply": [{$params: value: {
			type: "kubernetes.io/dockerconfigjson"
			stringData: ".dockerconfigjson": "{\"auths\":{\"https://index.docker.io/v1/\":{\"username\":\"bot\",\"password\":\"s3cret\",\"auth\":\"Ym90OnMzY3JldA==\"}}}"
		}}]
		resources: [{apiVersion: "v1", kind: "Secret", metadata: name: "pull", type: "kubernetes.io/dockerconfigjson"}]
	}
}

"builds the docker config for the given registry server": test.#WorkflowStepExec & _registry & {
	parameter: dockerRegistry: server: "registry.example.com"
	expect: {
		phase: "succeeded"
		calls: "vela/kube": "#Apply": [{$params: value: stringData: ".dockerconfigjson": "{\"auths\":{\"registry.example.com\":{\"username\":\"bot\",\"password\":\"s3cret\",\"auth\":\"Ym90OnMzY3JldA==\"}}}"}]
	}
}

"a docker-registry Secret without registry details exports the data as it is": test.#WorkflowStepExec & {
	definition: "export2secret"
	parameter: {
		secretName: "pull"
		kind:       "docker-registry"
		data: ".dockerconfigjson": "{\"auths\":{}}"
	}
	expect: {
		phase: "succeeded"
		resources: [{
			apiVersion: "v1"
			kind:       "Secret"
			metadata: name: "pull"
			type: "kubernetes.io/dockerconfigjson"
			data: ".dockerconfigjson": "eyJhdXRocyI6e319"
		}]
	}
}

"passes the cluster through": test.#WorkflowStepExec & {
	definition: "export2secret"
	parameter: {secretName: "creds", data: user: "admin", cluster: "eu-1"}
	mocks: "vela/kube": "#Apply": $returns: value: {}
	expect: {
		phase: "succeeded"
		calls: "vela/kube": "#Apply": [{$params: cluster: "eu-1"}]
	}
}

"the Secret name is required": test.#WorkflowStepExec & {
	definition: "export2secret"
	parameter: data: user: "admin"
	expect: {
		phase:   "failed"
		message: =~"parameter.secretName"
	}
}

// An environment stands for its namespace, and its cluster where it has one.
_project: context: project: environments: {prod: {namespace: "shop-web-prod", clusters: ["eu", "us"]}, dev: {namespace: "shop-web-dev", clusters: ["eu"]}}

"uses the environment's namespace and only cluster": test.#WorkflowStepExec & _project & {
	definition: "export2secret"
	parameter: {secretName: "x", data: a: "b", environment: "dev"}
	mocks: "vela/kube": "#Apply": $returns: value: {}
	expect: calls: "vela/kube": "#Apply": [{$params: {cluster: "eu", value: metadata: namespace: "shop-web-dev"}}]
}

"cluster picks one of the environment's": test.#WorkflowStepExec & _project & {
	definition: "export2secret"
	parameter: {secretName: "x", data: a: "b", environment: "prod", cluster: "us"}
	mocks: "vela/kube": "#Apply": $returns: value: {}
	expect: calls: "vela/kube": "#Apply": [{$params: {cluster: "us", value: metadata: namespace: "shop-web-prod"}}]
}

"an environment on several clusters needs one named": test.#WorkflowStepExec & _project & {
	definition: "export2secret"
	parameter: {secretName: "x", data: a: "b", environment: "prod"}
	expect: {phase: "failed", message: =~"environment prod is on several clusters: set cluster"}
}

"a cluster the environment is not on is refused": test.#WorkflowStepExec & _project & {
	definition: "export2secret"
	parameter: {secretName: "x", data: a: "b", environment: "dev", cluster: "us"}
	expect: {phase: "failed", message: =~"environment dev is not on cluster us"}
}

"an environment the project does not have is refused": test.#WorkflowStepExec & _project & {
	definition: "export2secret"
	parameter: {secretName: "x", data: a: "b", environment: "qa"}
	expect: {phase: "failed", message: =~"the project has no environment qa"}
}
