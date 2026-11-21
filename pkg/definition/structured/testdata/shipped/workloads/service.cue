package workloads

import (
	"strconv"
	"strings"
)

// _Service and _Routed: long-running workloads published as a Service.

// _Service is a long-running apps/v1 workload of kind #kind, its exposed ports
// published as the Service #expose.
_Service: _Pod & {
	#kind:   string
	#expose: string
	params:  #ServiceParams

	workload: resource: {
		apiVersion: "apps/v1"
		kind:       #kind
		spec: {
			selector: matchLabels: "app.oam.dev/component": context.name
			template: _pod
		}
	}

	_pod: {
		metadata: labels: {
			if params.addRevisionLabel.value {
				"app.oam.dev/revision": context.revision
			}
		}
		spec: {
			containers: [{
				if params.port.value != _|_ if params.ports.value == _|_ {
					ports: [{containerPort: params.port.value}]
				}
				if context.config != _|_ {
					env: context.config
				}
			}]
			if params.hostAliases.value != _|_ {
				// +patchKey=ip
				hostAliases: params.hostAliases.value
			}
		}
	}

	_exposed: [...]
	outputs: (#expose): {
		when: len(_exposed) != 0
		resource: {
			apiVersion: "v1"
			kind:       "Service"
			metadata: name: context.name
			spec: {
				selector: "app.oam.dev/component": context.name
				ports: _exposed
				type:  params.exposeType.value
			}
		}
	}
}

// _Routed is a _Service whose ports may target another container port and pin a node port.
_Routed: _Service & {
	params: {
		ports: type: [...{
			// +usage=Number of port to expose on the pod's IP address
			port: int
			// +usage=Number of container port to connect to, defaults to port
			containerPort?: int
			// +usage=Name of the port
			name?: string
			// +usage=Protocol for port. Must be UDP, TCP, or SCTP
			protocol: *"TCP" | "UDP" | "SCTP"
			// +usage=Specify if the port should be exposed
			expose: *false | bool
			// +usage=exposed node port. Only Valid when exposeType is NodePort
			nodePort?: int
		}]
		exposeType: {
			type:        "ClusterIP" | "NodePort" | "LoadBalancer"
			default:     "ClusterIP"
			hidden:      true
			description: #"Specify what kind of Service you want. options: "ClusterIP", "NodePort", "LoadBalancer""#
		}
		args: {type: [...string], description: "Arguments to the entrypoint"}
	}

	let portList = [if params.ports.value != _|_ for v in params.ports.value {
		let target = [if v.containerPort != _|_ {v.containerPort}, v.port][0]
		let auto = "port-" + strconv.FormatInt(target, 10)
		port:       v.port
		expose:     v.expose
		targetPort: target
		protocol:   v.protocol
		name: [
			if v.name != _|_ {v.name},
			if v.protocol != "TCP" {auto + "-" + strings.ToLower(v.protocol)},
			auto,
		][0]
		if v.nodePort != _|_ if params.exposeType.value == "NodePort" {
			nodePort: v.nodePort
		}
	}]

	_pod: spec: containers: [{
		if params.ports.value != _|_ {
			ports: [for p in portList {containerPort: p.targetPort, protocol: p.protocol, name: p.name}]
		}
		if params.args.value != _|_ {
			args: params.args.value
		}
	}]
	_exposed: [for p in portList if p.expose {
		port:       p.port
		targetPort: p.targetPort
		name:       p.name
		protocol:   p.protocol
		if p.nodePort != _|_ {
			nodePort: p.nodePort
		}
	}]
}
