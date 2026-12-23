import (
	"vela/op"
	"vela/kube"
)

"export-service": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Application Delivery"
	}
	labels: {
		"scope": "Application"
	}
	description: "Export service to clusters specified by topology."
}
template: {
	meta: {
		name:      *context.name | string
		namespace: *context.namespace | string
		if parameter.name != _|_ {
			name: parameter.name
		}
		if parameter.namespace != _|_ {
			namespace: parameter.namespace
		}
		if parameter.environment != _|_ {
			namespace: _environment.namespace
		}
	}
	objects: [{
		apiVersion: "v1"
		kind:       "Service"
		metadata:   meta
		spec: {
			type: "ClusterIP"
			ports: [{
				protocol:   "TCP"
				port:       parameter.port
				targetPort: parameter.targetPort
			}]
		}
	}, {
		apiVersion: "v1"
		kind:       "Endpoints"
		metadata:   meta
		subsets: [{
			addresses: [{ip: parameter.ip}]
			ports: [{port: parameter.targetPort}]
		}]
	}]

	_environment: [
		if parameter.environment == _|_ {namespace: "", clusters: []},
		if context.project.environments[parameter.environment] != _|_ {context.project.environments[parameter.environment]},
		error("the project has no environment \(parameter.environment)"),
	][0]

	getPlacements: op.#GetPlacementsFromTopologyPolicies & {
		policies: *[] | [...string]
		if parameter.topology != _|_ {
			policies: [parameter.topology]
		}
	}

	// Every cluster of the environment, or those of the topology.
	_clusters: [
		if parameter.environment != _|_ {_environment.clusters},
		[for p in getPlacements.placements {p.cluster}],
	][0]

	apply: {
		for c in _clusters {
			for o in objects {
				"\(c)-\(o.kind)": kube.#Apply & {
					$params: {
						value:   o
						cluster: c
					}
				}
			}
		}
	}

	parameter: {
		// +usage=Specify the name of the export destination
		// +ui:advanced
		name?: string
		// +usage=The project's environment to export to, on all its clusters, in place of a namespace and topology
		environment?: string
		// +usage=Specify the namespace of the export destination
		// +ui:advanced
		namespace?: string
		// +usage=Specify the ip to be export
		ip: string
		// +usage=Specify the port to be used in service
		port: int
		// +usage=Specify the port to be export
		targetPort: int
		// +usage=Specify the topology to export
		topology?: string
	}
}
