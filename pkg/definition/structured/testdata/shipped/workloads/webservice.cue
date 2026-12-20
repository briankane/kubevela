package workloads

import "vela/k8s"

webservice: _Routed & {
	// The resource is a Deployment, checked field by field.
	workload: resource: k8s.#Deployment
	description: "Describes long-running, scalable, containerized services that have a stable network endpoint to receive external network traffic from customers."
	#kind:       "Deployment"
	#expose:     "webserviceExpose"
	workload: type: "deployments.apps"
	params: {
		volumeMounts: type: #VolumeMounts
		limit: type: {
			cpu?:    string
			memory?: string
		}
	}
	status: #ReplicaHealth
}
