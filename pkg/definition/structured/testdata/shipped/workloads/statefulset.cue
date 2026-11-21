package workloads

import "vela/k8s"

statefulset: _Routed & {
	// The resource is a StatefulSet, checked field by field.
	workload: resource: k8s.#StatefulSet
	description: "Describes long-running, scalable, containerized services used to manage stateful application, like database."
	#kind:       "StatefulSet"
	#expose:     "statefulsetsExpose"
	workload: type: "statefulsets.apps"
	params: volumeMounts: type: #VolumeMounts
	status: #ReplicaHealth
}
