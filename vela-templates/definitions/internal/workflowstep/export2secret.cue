import (
	"list"
	"vela/kube"
	"encoding/base64"
	"encoding/json"
)

"export2secret": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Resource Management"
	}
	description: "Export data to Kubernetes Secret in your workflow."
}
template: {
	// The environment's namespace and cluster, or those given.
	_place: {
		if parameter.environment == _|_ {
			namespace: [if parameter.namespace != _|_ {parameter.namespace}, context.namespace][0]
			cluster: parameter.cluster
		}
		if parameter.environment != _|_ {
			let at = [
				if context.project.environments[parameter.environment] != _|_ {context.project.environments[parameter.environment]},
				error("the project has no environment \(parameter.environment)"),
			][0]
			namespace: at.namespace
			cluster: [
				if parameter.cluster == "" && len(at.clusters) == 1 {at.clusters[0]},
				if parameter.cluster == "" {error("environment \(parameter.environment) is on several clusters: set cluster")},
				if list.Contains(at.clusters, parameter.cluster) {parameter.cluster},
				error("environment \(parameter.environment) is not on cluster \(parameter.cluster)"),
			][0]
		}
	}

	secret: {
		data: *parameter.data | {}
		if parameter.kind == "docker-registry" && parameter.dockerRegistry != _|_ {
			registryData: {
				auths: {
					"\(parameter.dockerRegistry.server)": {
						username: parameter.dockerRegistry.username
						password: parameter.dockerRegistry.password
						auth:     base64.Encode(null, "\(parameter.dockerRegistry.username):\(parameter.dockerRegistry.password)")
					}
				}
			}
			data: {
				".dockerconfigjson": json.Marshal(registryData)
			}
		}
		apply: kube.#Apply & {
			$params: {
				value: {
					apiVersion: "v1"
					kind:       "Secret"
					if parameter.type == _|_ && parameter.kind == "docker-registry" {
						type: "kubernetes.io/dockerconfigjson"
					}
					if parameter.type != _|_ {
						type: parameter.type
					}
					metadata: {
						name:      parameter.secretName
						namespace: _place.namespace
					}
					stringData: data
				}
				cluster: _place.cluster
			}
		}
	}
	parameter: {
		// +usage=Specify the name of the secret
		secretName: string
		// +usage=The project's environment to use, in place of a namespace
		environment?: string
		// +usage=Specify the namespace of the secret
		namespace?: string
		// +usage=Specify the type of the secret
		// +ui:advanced
		type?: string
		// +usage=Specify the data of secret
		data: {}
		// +usage=Specify the cluster of the secret
		// +ui:advanced
		cluster: *"" | string
		// +usage=Specify the kind of the secret
		kind: *"generic" | "docker-registry"
		// +usage=Specify the docker data
		dockerRegistry?: {
			// +usage=Specify the username of the docker registry
			username: string
			// +usage=Specify the password of the docker registry
			password: string
			// +usage=Specify the server of the docker registry
			server: *"https://index.docker.io/v1/" | string
		}
	}
}
