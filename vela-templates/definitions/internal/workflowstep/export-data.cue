import (
	"vela/op"
	"vela/kube"
)

"export-data": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Application Delivery"
	}
	labels: {
		"scope": "Application"
	}
	description: "Export data to clusters specified by topology."
}
template: {
	object: {
		apiVersion: "v1"
		kind:       parameter.kind
		metadata: {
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
		if parameter.kind == "ConfigMap" {
			data: parameter.data
		}
		if parameter.kind == "Secret" {
			stringData: parameter.data
		}
	}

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
			(c): kube.#Apply & {
				$params: {
					value:   object
					cluster: c
				}
			}
		}
	}

	parameter: {
		// +usage=Specify the name of the export destination
		name?: string
		// +usage=The project's environment to export to, on all its clusters, in place of a namespace and topology
		environment?: string
		// +usage=Specify the namespace of the export destination
		namespace?: string
		// +usage=Specify the kind of the export destination
		kind: *"ConfigMap" | "Secret"
		// +usage=Specify the data to export
		data: {}
		// +usage=Specify the topology to export
		topology?: string
	}
}
