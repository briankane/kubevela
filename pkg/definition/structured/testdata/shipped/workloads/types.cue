package workloads

import (
	"vela/definition"
)

// Types and parameter sets every workload shares.

#ProbeBase: {
	// +usage=Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute.
	exec?: {
		// +usage=A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures.
		command: [...string]
	}

	// +usage=Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute.
	tcpSocket?: {
		// +usage=The TCP socket within the container that should be probed to assess container health.
		port: int
	}

	// +usage=Number of seconds after the container is started before the first probe is initiated.
	initialDelaySeconds: *0 | int

	// +usage=How often, in seconds, to execute the probe.
	periodSeconds: *10 | int

	// +usage=Number of seconds after which the probe times out.
	timeoutSeconds: *1 | int

	// +usage=Minimum consecutive successes for the probe to be considered successful after having failed.
	successThreshold: *1 | int

	// +usage=Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe).
	failureThreshold: *3 | int
}

#HTTPGet: {
	// +usage=The endpoint, relative to the port, to which the HTTP GET request should be directed.
	path: string
	// +usage=The TCP socket within the container to which the HTTP GET request should be directed.
	port: int
	httpHeaders?: [...{
		name:  string
		value: string
	}]
}

// #HealthProbe is the probe of a job's container.
#HealthProbe: {
	#ProbeBase

	// +usage=Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute.
	httpGet?: #HTTPGet
}

// #ServiceProbe is the probe of a long-running container, which may name the host and scheme.
#ServiceProbe: {
	#ProbeBase

	// +usage=Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute.
	httpGet?: {
		#HTTPGet
		host?:   string
		scheme?: *"HTTP" | string
	}
}

#Env: [...{
	// +usage=Environment variable name
	name: string
	// +usage=The value of the environment variable
	value?: string
	// +usage=Specifies a source the value of this var should come from
	valueFrom?: {
		// +usage=Selects a key of a secret in the pod's namespace
		secretKeyRef?: {
			// +usage=The name of the secret in the pod's namespace to select from
			name: string
			// +usage=The key of the secret to select from. Must be a valid secret key
			key: string
		}
		// +usage=Selects a key of a config map in the pod's namespace
		configMapKeyRef?: {
			// +usage=The name of the config map in the pod's namespace to select from
			name: string
			// +usage=The key of the config map to select from. Must be a valid secret key
			key: string
		}
	}
}]

#Items: [...{
	key:  string
	path: string
	mode: *511 | int
}]

#VolumeMounts: {
	// +usage=Mount PVC type volume
	pvc?: [...{
		name:      string
		mountPath: string
		// +ui:advanced
		subPath?: string
		// +usage=The name of the PVC
		claimName: string
	}]
	// +usage=Mount ConfigMap type volume
	configMap?: [...{
		name:      string
		mountPath: string
		// +ui:advanced
		subPath?: string
		// +ui:advanced
		defaultMode: *420 | int
		cmName:      string
		// +ui:advanced
		items?: #Items
	}]
	// +usage=Mount Secret type volume
	secret?: [...{
		name:      string
		mountPath: string
		// +ui:advanced
		subPath?: string
		// +ui:advanced
		defaultMode: *420 | int
		secretName:  string
		// +ui:advanced
		items?: #Items
	}]
	// +usage=Mount EmptyDir type volume
	emptyDir?: [...{
		name:      string
		mountPath: string
		// +ui:advanced
		subPath?: string
		medium:   *"" | "Memory"
	}]
	// +usage=Mount HostPath type volume
	hostPath?: [...{
		name:      string
		mountPath: string
		// +ui:advanced
		subPath?: string
		path:     string
	}]
}

// #DaemonVolumeMounts has no subPath, and a hostPath mount may be read-only or propagate.
#DaemonVolumeMounts: {
	// +usage=Mount PVC type volume
	pvc?: [...{
		name:      string
		mountPath: string
		// +usage=The name of the PVC
		claimName: string
	}]
	// +usage=Mount ConfigMap type volume
	configMap?: [...{
		name:      string
		mountPath: string
		// +ui:advanced
		defaultMode: *420 | int
		cmName:      string
		// +ui:advanced
		items?: #Items
	}]
	// +usage=Mount Secret type volume
	secret?: [...{
		name:      string
		mountPath: string
		// +ui:advanced
		defaultMode: *420 | int
		secretName:  string
		// +ui:advanced
		items?: #Items
	}]
	// +usage=Mount EmptyDir type volume
	emptyDir?: [...{
		name:      string
		mountPath: string
		medium:    *"" | "Memory"
	}]
	// +usage=Mount HostPath type volume
	hostPath?: [...{
		name:              string
		mountPath:         string
		mountPropagation?: "None" | "HostToContainer" | "Bidirectional"
		path:              string
		readOnly?:         bool
	}]
}

#LegacyVolumes: [...{
	name:      string
	mountPath: string
	// +usage=Specify volume type, options: "pvc","configMap","secret","emptyDir", default to emptyDir
	type: *"emptyDir" | "pvc" | "configMap" | "secret"
	if type == "pvc" {
		claimName: string
	}
	if type == "configMap" {
		defaultMode: *420 | int
		cmName:      string
		items?:      #Items
	}
	if type == "secret" {
		defaultMode: *420 | int
		secretName:  string
		items?:      #Items
	}
	if type == "emptyDir" {
		medium: *"" | "Memory"
	}
}]

#HostAliases: [...{
	ip: string
	hostnames: [...string]
}]

// #PodParams are the parameters every workload component shares; the probe and
// volumeMounts types differ, so each mixin sets them.
#PodParams: definition.#Params & {
	labels: {type: [string]: string, description: "Specify the labels in the workload"}
	annotations: {type: [string]: string, description: "Specify the annotations in the workload"}
	image: {type: string, required: true, short: "i", description: "Which image would you like to use for your service"}
	imagePullPolicy: {type: "Always" | "Never" | "IfNotPresent", description: "Specify image pull policy for your service"}
	imagePullSecrets: {type: [...string], description: "Specify image pull secrets for your service"}
	cmd: {type: [...string], description: "Commands to run in the container"}
	env: {type: #Env, description: "Define arguments by using environment variables"}
	cpu: {type: string, description: "Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)"}
	memory: {type: string, description: "Specifies the attributes of the memory resource required for the container."}
	volumes: {type: #LegacyVolumes, description: "Deprecated field, use volumeMounts instead."}
	livenessProbe: description:  "Instructions for assessing whether the container is alive."
	readinessProbe: description: "Instructions for assessing whether the container is in a suitable state to serve traffic."
}

// #ServiceParams are what the long-running workloads add.
#ServiceParams: definition.#Params & {
	port: {type: int, hidden: true, short: "p", description: "Deprecated field, please use ports instead"}
	ports: description: "Which ports do you want customer traffic sent to, defaults to 80"
	addRevisionLabel: {type: bool, default: false, hidden: true, description: "If addRevisionLabel is true, the revision label will be added to the underlying pods"}
	hostAliases: {type: #HostAliases, description: "Specify the hostAliases to add"}
	livenessProbe: type:  #ServiceProbe
	readinessProbe: type: #ServiceProbe
}

// #ReplicaHealth is the health of a Deployment or StatefulSet.
#ReplicaHealth: definition.#Status & {
	let out = context.output
	let ready = [if out.status.readyReplicas != _|_ {out.status.readyReplicas}, 0][0]
	let updated = [if out.status.updatedReplicas != _|_ {out.status.updatedReplicas}, 0][0]
	let replicas = [if out.status.replicas != _|_ {out.status.replicas}, 0][0]
	let observed = [if out.status.observedGeneration != _|_ {out.status.observedGeneration}, 0][0]
	let disabled = out.metadata.annotations["app.oam.dev/disable-health-check"] != _|_
	if disabled {
		healthy: true
	}
	if !disabled {
		healthy: out.spec.replicas == ready && out.spec.replicas == updated && out.spec.replicas == replicas && observed >= out.metadata.generation
	}
	message: "Ready:\(ready)/\(out.spec.replicas)"
}
