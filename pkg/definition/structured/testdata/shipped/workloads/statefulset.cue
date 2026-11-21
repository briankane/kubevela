package workloads

statefulset: _Routed & {
	description: "Describes long-running, scalable, containerized services used to manage stateful application, like database."
	#kind:       "StatefulSet"
	#expose:     "statefulsetsExpose"
	workload: type: "statefulsets.apps"
	params: volumeMounts: type: #VolumeMounts
	status: #ReplicaHealth
}
