import (
	"vela/definition"
	"vela/kube"
	"vela/op"
	"encoding/base64"
	"encoding/json"
)

#ExportCluster: definition.#Parameter & {type: string, default: ""}

// The metadata of an exported object: namespace falls back to the step's.
#ExportMetadata: {
	#name:      string
	#namespace: *context.namespace | string
	name:       #name
	namespace:  #namespace
}

"export2config": definition.#WorkflowStep & {
	description: "Export data to specified Kubernetes ConfigMap in your workflow."
	category:    "Resource Management"
	params: {
		configName: {type: string, required: true, description: "Specify the name of the config map"}
		namespace: {type: string, description: "Specify the namespace of the config map"}
		data: {type: {...}, required: true, description: "Specify the data of config map"}
		cluster: #ExportCluster & {description: "Specify the cluster of the config map"}
	}
	run: apply: kube.#Apply & {
		$params: {
			value: {
				apiVersion: "v1"
				kind:       "ConfigMap"
				metadata: #ExportMetadata & {
					#name: params.configName.value
					if params.namespace.value != _|_ {
						#namespace: params.namespace.value
					}
				}
				data: params.data.value
			}
			cluster: params.cluster.value
		}
	}
}

"export2secret": definition.#WorkflowStep & {
	description: "Export data to Kubernetes Secret in your workflow."
	category:    "Resource Management"
	params: {
		secretName: {type: string, required: true, description: "Specify the name of the secret"}
		namespace: {type: string, description: "Specify the namespace of the secret"}
		type: {type: string, description: "Specify the type of the secret"}
		data: {type: {...}, required: true, description: "Specify the data of secret"}
		cluster: #ExportCluster & {description: "Specify the cluster of the secret"}
		kind: {type: "generic" | "docker-registry", default: "generic", description: "Specify the kind of the secret"}
		dockerRegistry: {
			type: {
				// +usage=Specify the username of the docker registry
				username: string
				// +usage=Specify the password of the docker registry
				password: string
				// +usage=Specify the server of the docker registry
				server: *"https://index.docker.io/v1/" | string
			}
			description: "Specify the docker data"
		}
	}
	run: secret: {
		data: *params.data.value | {}
		if params.kind.value == "docker-registry" && params.dockerRegistry.value != _|_ {
			let registry = params.dockerRegistry.value
			registryData: auths: "\(registry.server)": {
				username: registry.username
				password: registry.password
				auth:     base64.Encode(null, "\(registry.username):\(registry.password)")
			}
			data: ".dockerconfigjson": json.Marshal(registryData)
		}
		apply: kube.#Apply & {
			$params: {
				value: {
					apiVersion: "v1"
					kind:       "Secret"
					if params.type.value == _|_ && params.kind.value == "docker-registry" {
						type: "kubernetes.io/dockerconfigjson"
					}
					if params.type.value != _|_ {
						type: params.type.value
					}
					metadata: #ExportMetadata & {
						#name: params.secretName.value
						if params.namespace.value != _|_ {
							#namespace: params.namespace.value
						}
					}
					stringData: data
				}
				cluster: params.cluster.value
			}
		}
	}
}

"export-data": definition.#WorkflowStep & {
	description: "Export data to clusters specified by topology."
	category:    "Application Delivery"
	scope:       "Application"
	params: {
		name: {type: string, description: "Specify the name of the export destination"}
		namespace: {type: string, description: "Specify the namespace of the export destination"}
		kind: {type: "ConfigMap" | "Secret", default: "ConfigMap", description: "Specify the kind of the export destination"}
		data: {type: {...}, required: true, description: "Specify the data to export"}
		topology: {type: string, description: "Specify the topology to export"}
	}
	run: {
		object: {
			apiVersion: "v1"
			kind:       params.kind.value
			metadata: #ExportMetadata & {
				#name: *context.name | string
				if params.name.value != _|_ {
					#name: params.name.value
				}
				if params.namespace.value != _|_ {
					#namespace: params.namespace.value
				}
			}
			if params.kind.value == "ConfigMap" {
				data: params.data.value
			}
			if params.kind.value == "Secret" {
				stringData: params.data.value
			}
		}

		getPlacements: op.#GetPlacementsFromTopologyPolicies & {
			policies: *[] | [...string]
			if params.topology.value != _|_ {
				policies: [params.topology.value]
			}
		}

		apply: {
			for p in getPlacements.placements {
				(p.cluster): kube.#Apply & {
					$params: {
						value:   object
						cluster: p.cluster
					}
				}
			}
		}
	}
}
