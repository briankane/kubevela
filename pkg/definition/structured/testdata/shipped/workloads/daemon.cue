package workloads

import (
	"vela/k8s"
	"strconv"
)

daemon: _Service & {
	// The resource is a DaemonSet, checked field by field.
	workload: resource: k8s.#DaemonSet
	description: "Describes daemonset services in Kubernetes."
	#kind:       "DaemonSet"
	#expose:     "webserviceExpose"
	workload: type: "daemonsets.apps"
	params: {
		volumeMounts: type: #DaemonVolumeMounts
		ports: type: [...{
			// +usage=Number of port to expose on the pod's IP address
			port: int
			// +usage=Name of the port
			name?: string
			// +usage=Protocol for port. Must be UDP, TCP, or SCTP
			protocol: *"TCP" | "UDP" | "SCTP"
			// +usage=Specify if the port should be exposed
			expose: *false | bool
		}]
		exposeType: {
			type:        "ClusterIP" | "NodePort" | "LoadBalancer" | "ExternalName"
			default:     "ClusterIP"
			hidden:      true
			description: #"Specify what kind of Service you want. options: "ClusterIP", "NodePort", "LoadBalancer", "ExternalName""#
		}
	}

	let portList = [if params.ports.value != _|_ for v in params.ports.value {
		port:     v.port
		expose:   v.expose
		protocol: v.protocol
		name: [if v.name != _|_ {v.name}, "port-" + strconv.FormatInt(v.port, 10)][0]
	}]
	_pod: spec: containers: [{
		if params.ports.value != _|_ {
			ports: [for p in portList {containerPort: p.port, protocol: p.protocol, name: p.name}]
		}
	}]
	_exposed: [for p in portList if p.expose {port: p.port, targetPort: p.port, protocol: p.protocol, name: p.name}]

	status: {
		let out = context.output
		let ready = [if out.status.numberReady != _|_ {out.status.numberReady}, 0][0]
		let desired = [if out.status.desiredNumberScheduled != _|_ {out.status.desiredNumberScheduled}, 0][0]
		let current = [if out.status.currentNumberScheduled != _|_ {out.status.currentNumberScheduled}, 0][0]
		let updated = [if out.status.updatedNumberScheduled != _|_ {out.status.updatedNumberScheduled}, 0][0]
		let observed = [if out.status.observedGeneration != _|_ {out.status.observedGeneration}, 0][0]
		healthy: desired == ready && desired == updated && desired == current && observed >= out.metadata.generation
		message: "Ready:\(ready)/\(desired)"
	}
}
