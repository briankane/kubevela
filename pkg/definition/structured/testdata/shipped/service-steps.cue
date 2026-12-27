import (
	"vela/definition"
	"vela/builtin"
	"vela/kube"
	"vela/op"
	"vela/query"
	"strconv"
)

"collect-service-endpoints": definition.#WorkflowStep & {
	idempotent: true
	description: "Collect service endpoints for the application."
	category:    "Application Delivery"
	params: {
		// A default read from context is only known at run time: the published
		// schema, made without one, has these required.
		name: {type: string, default: context.name, required: true, description: "Specify the name of the application"}
		namespace: {type: string, default: context.namespace, required: true, description: "Specify the namespace of the application"}
		components: {type: [...string], description: "Filter the component of the endpoints"}
		port: {type: int, description: "Filter the port of the endpoints"}
		portName: {type: string, description: "Filter the port name of the endpoints"}
		outer: {type: bool, description: "Filter the endpoint that are only outer"}
		protocal: {type: "http" | "https", default: "http", description: "The protocal of endpoint url"}
	}
	run: {
		collect: query.#CollectServiceEndpoints & {
			$params: app: {
				name:      params.name.value
				namespace: params.namespace.value
				filter: {
					if params.components.value != _|_ {
						components: params.components.value
					}
				}
			}
		}

		outputs: {
			eps_port_name_filtered: *[] | [...]
			if params.portName.value == _|_ {
				eps_port_name_filtered: collect.$returns.list
			}
			if params.portName.value != _|_ {
				eps_port_name_filtered: [for ep in collect.$returns.list if params.portName.value == ep.endpoint.portName {ep}]
			}

			eps_port_filtered: *[] | [...]
			if params.port.value == _|_ {
				eps_port_filtered: eps_port_name_filtered
			}
			if params.port.value != _|_ {
				eps_port_filtered: [for ep in eps_port_name_filtered if params.port.value == ep.endpoint.port {ep}]
			}
			eps: eps_port_filtered
			endpoints: *[] | [...]
			if params.outer.value != _|_ {
				tmps: [for ep in eps {
					ep
					if ep.endpoint.inner == _|_ {
						outer: true
					}
					if ep.endpoint.inner != _|_ {
						outer: !ep.endpoint.inner
					}
				}]
				endpoints: [for ep in tmps if (!params.outer.value || ep.outer) {ep}]
			}
			if params.outer.value == _|_ {
				endpoints: eps_port_filtered
			}
		}

		wait: builtin.#ConditionalWait & {
			$params: continue: len(outputs.endpoints) > 0
		}

		value: {
			if len(outputs.endpoints) > 0 {
				endpoint: outputs.endpoints[0].endpoint
				_portStr: strconv.FormatInt(endpoint.port, 10)
				url:      "\(params.protocal.value)://\(endpoint.host):\(_portStr)"
			}
		}
	}
}

"export-service": definition.#WorkflowStep & {
	idempotent: true
	description: "Export service to clusters specified by topology."
	category:    "Application Delivery"
	scope:       "Application"
	params: {
		name: {type: string, description: "Specify the name of the export destination"}
		environment: {type: string, description: "The project's environment to export to, on all its clusters, in place of a namespace and topology"}
		namespace: {type: string, description: "Specify the namespace of the export destination"}
		ip: {type: string, required: true, description: "Specify the ip to be export"}
		port: {type: int, required: true, description: "Specify the port to be used in service"}
		targetPort: {type: int, required: true, description: "Specify the port to be export"}
		topology: {type: string, description: "Specify the topology to export"}
	}
	run: {
		meta: {
			name:      *context.name | string
			namespace: *context.namespace | string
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
		objects: [{
			apiVersion: "v1"
			kind:       "Service"
			metadata:   meta
			spec: {
				type: "ClusterIP"
				ports: [{
					protocol:   "TCP"
					port:       params.port.value
					targetPort: params.targetPort.value
				}]
			}
		}, {
			apiVersion: "v1"
			kind:       "Endpoints"
			metadata:   meta
			subsets: [{
				addresses: [{ip: params.ip.value}]
				ports: [{port: params.targetPort.value}]
			}]
		}]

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
	}
}
