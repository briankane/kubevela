package workloads

webservice: _Routed & {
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
