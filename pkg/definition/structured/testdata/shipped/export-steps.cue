import (
	"list"
	"vela/definition"
	"vela/kube"
	"vela/op"
	"encoding/base64"
	"encoding/json"
)

#ExportCluster: definition.#Parameter & {type: string, default: ""}

"export2config": definition.#WorkflowStep & {
	idempotent: true
	description: "Export data to specified Kubernetes ConfigMap in your workflow."
	category:    "Resource Management"
	params: {
		configName: {type: string, required: true, description: "Specify the name of the config map"}
		environment: {type: string, description: "The project's environment to use, in place of a namespace"}
		namespace: {type: string, description: "Specify the namespace of the config map"}
		data: {type: {}, required: true, description: "Specify the data of config map"}
		cluster: #ExportCluster & {description: "Specify the cluster of the config map"}
	}
	run: {
		// The environment's namespace and cluster, or those given.
		_place: {
			if params.environment.value == _|_ {
				namespace: [if params.namespace.value != _|_ {params.namespace.value}, context.namespace][0]
				cluster: params.cluster.value
			}
			if params.environment.value != _|_ {
				let at = [
					if context.project.environments[params.environment.value] != _|_ {context.project.environments[params.environment.value]},
					error("the project has no environment \(params.environment.value)"),
				][0]
				namespace: at.namespace
				cluster: [
					if params.cluster.value == "" && len(at.clusters) == 1 {at.clusters[0]},
					if params.cluster.value == "" {error("environment \(params.environment.value) is on several clusters: set cluster")},
					if list.Contains(at.clusters, params.cluster.value) {params.cluster.value},
					error("environment \(params.environment.value) is not on cluster \(params.cluster.value)"),
				][0]
			}
		}

		apply: kube.#Apply & {
			$params: {
				value: {
					apiVersion: "v1"
					kind:       "ConfigMap"
					metadata: {
						name:      params.configName.value
						namespace: _place.namespace
					}
					data: params.data.value
				}
				cluster: _place.cluster
			}
		}
	}
}

"export2secret": definition.#WorkflowStep & {
	idempotent: true
	description: "Export data to Kubernetes Secret in your workflow."
	category:    "Resource Management"
	params: {
		secretName: {type: string, required: true, description: "Specify the name of the secret"}
		environment: {type: string, description: "The project's environment to use, in place of a namespace"}
		namespace: {type: string, description: "Specify the namespace of the secret"}
		type: {type: string, description: "Specify the type of the secret"}
		data: {type: {}, required: true, description: "Specify the data of secret"}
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
	run: {
		// The environment's namespace and cluster, or those given.
		_place: {
			if params.environment.value == _|_ {
				namespace: [if params.namespace.value != _|_ {params.namespace.value}, context.namespace][0]
				cluster: params.cluster.value
			}
			if params.environment.value != _|_ {
				let at = [
					if context.project.environments[params.environment.value] != _|_ {context.project.environments[params.environment.value]},
					error("the project has no environment \(params.environment.value)"),
				][0]
				namespace: at.namespace
				cluster: [
					if params.cluster.value == "" && len(at.clusters) == 1 {at.clusters[0]},
					if params.cluster.value == "" {error("environment \(params.environment.value) is on several clusters: set cluster")},
					if list.Contains(at.clusters, params.cluster.value) {params.cluster.value},
					error("environment \(params.environment.value) is not on cluster \(params.cluster.value)"),
				][0]
			}
		}

		secret: {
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
						metadata: {
							name:      params.secretName.value
							namespace: _place.namespace
						}
						stringData: data
					}
					cluster: _place.cluster
				}
			}
		}
	}
}

"export-data": definition.#WorkflowStep & {
	idempotent: true
	description: "Export data to clusters specified by topology."
	category:    "Application Delivery"
	scope:       "Application"
	params: {
		name: {type: string, description: "Specify the name of the export destination"}
		environment: {type: string, description: "The project's environment to export to, on all its clusters, in place of a namespace and topology"}
		namespace: {type: string, description: "Specify the namespace of the export destination"}
		kind: {type: "ConfigMap" | "Secret", default: "ConfigMap", description: "Specify the kind of the export destination"}
		data: {type: {}, required: true, description: "Specify the data to export"}
		topology: {type: string, description: "Specify the topology to export"}
	}
	run: {
		object: {
			apiVersion: "v1"
			kind:       params.kind.value
			metadata: {
				namespace: *context.namespace | string
				name:      *context.name | string
				if params.name.value != _|_ {
					name: params.name.value
				}
				if params.namespace.value != _|_ {
					namespace: params.namespace.value
				}
				if params.environment.value != _|_ {
					namespace: _environment.namespace
				}
			}
			if params.kind.value == "ConfigMap" {
				data: params.data.value
			}
			if params.kind.value == "Secret" {
				stringData: params.data.value
			}
		}

		_environment: [
			if params.environment.value == _|_ {namespace: "", clusters: []},
			if context.project.environments[params.environment.value] != _|_ {context.project.environments[params.environment.value]},
			error("the project has no environment \(params.environment.value)"),
		][0]

		getPlacements: op.#GetPlacementsFromTopologyPolicies & {
			policies: *[] | [...string]
			if params.topology.value != _|_ {
				policies: [params.topology.value]
			}
		}

		// Every cluster of the environment, or those of the topology.
		_clusters: [
			if params.environment.value != _|_ {_environment.clusters},
			[for p in getPlacements.placements {p.cluster}],
		][0]

		apply: {
			for c in _clusters {
				(c): kube.#Apply & {
					$params: {
						value:   object
						cluster: c
					}
				}
			}
		}
	}
}
