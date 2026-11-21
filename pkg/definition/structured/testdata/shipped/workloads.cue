import (
	"strconv"
	"strings"
	"vela/definition"
)

// The workload components: one pod template, wrapped in a Deployment,
// StatefulSet, DaemonSet or CronJob.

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
		subPath?:  string
		// +usage=The name of the PVC
		claimName: string
	}]
	// +usage=Mount ConfigMap type volume
	configMap?: [...{
		name:        string
		mountPath:   string
		subPath?:    string
		defaultMode: *420 | int
		cmName:      string
		items?:      #Items
	}]
	// +usage=Mount Secret type volume
	secret?: [...{
		name:        string
		mountPath:   string
		subPath?:    string
		defaultMode: *420 | int
		secretName:  string
		items?:      #Items
	}]
	// +usage=Mount EmptyDir type volume
	emptyDir?: [...{
		name:      string
		mountPath: string
		subPath?:  string
		medium:    *"" | "Memory"
	}]
	// +usage=Mount HostPath type volume
	hostPath?: [...{
		name:      string
		mountPath: string
		subPath?:  string
		path:      string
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
		name:        string
		mountPath:   string
		defaultMode: *420 | int
		cmName:      string
		items?:      #Items
	}]
	// +usage=Mount Secret type volume
	secret?: [...{
		name:        string
		mountPath:   string
		defaultMode: *420 | int
		secretName:  string
		items?:      #Items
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
	livenessProbe: description: "Instructions for assessing whether the container is alive."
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

// Pod is a workload whose resource carries _pod, the pod template.
let Pod = definition.#Component & {
	params: #PodParams

	let vm = params.volumeMounts.value
	let mounts = [
		for kind in ["pvc", "configMap", "secret", "emptyDir", "hostPath"] if vm != _|_ if vm[kind] != _|_ for v in vm[kind] {
			mountPath: v.mountPath
			if v.subPath != _|_ {
				subPath: v.subPath
			}
			if v.readOnly != _|_ {
				readOnly: v.readOnly
			}
			if v.mountPropagation != _|_ {
				mountPropagation: v.mountPropagation
			}
			name: v.name
		},
	]
	let volumesList = [
		if vm != _|_ if vm.pvc != _|_ for v in vm.pvc {
			name: v.name
			persistentVolumeClaim: claimName: v.claimName
		},
		if vm != _|_ if vm.configMap != _|_ for v in vm.configMap {
			name: v.name
			configMap: {
				defaultMode: v.defaultMode
				name:        v.cmName
				if v.items != _|_ {
					items: v.items
				}
			}
		},
		if vm != _|_ if vm.secret != _|_ for v in vm.secret {
			name: v.name
			secret: {
				defaultMode: v.defaultMode
				secretName:  v.secretName
				if v.items != _|_ {
					items: v.items
				}
			}
		},
		if vm != _|_ if vm.emptyDir != _|_ for v in vm.emptyDir {
			name: v.name
			emptyDir: medium: v.medium
		},
		if vm != _|_ if vm.hostPath != _|_ for v in vm.hostPath {
			name: v.name
			hostPath: path: v.path
		},
	]
	// The first volume of each name wins.
	let podVolumes = [
		for i, vi in volumesList if len([for j, vj in volumesList if j < i && vj.name == vi.name {vj}]) == 0 {vi},
	]
	let legacy = params.volumes.value != _|_ && params.volumeMounts.value == _|_

	_pod: {
		metadata: {
			labels: {
				if params.labels.value != _|_ {
					params.labels.value
				}
				"app.oam.dev/name":      context.appName
				"app.oam.dev/component": context.name
			}
			if params.annotations.value != _|_ {
				annotations: params.annotations.value
			}
		}
		spec: {
			containers: [{
				name:  context.name
				image: params.image.value
				if params.imagePullPolicy.value != _|_ {
					imagePullPolicy: params.imagePullPolicy.value
				}
				if params.cmd.value != _|_ {
					command: params.cmd.value
				}
				if params.env.value != _|_ {
					env: params.env.value
				}
				// limit, where a workload declares it, raises the limit above the request.
				if params.cpu.value != _|_ {
					resources: {
						requests: cpu: params.cpu.value
						limits: cpu: [if params.limit.value.cpu != _|_ {params.limit.value.cpu}, params.cpu.value][0]
					}
				}
				if params.memory.value != _|_ {
					resources: {
						requests: memory: params.memory.value
						limits: memory: [if params.limit.value.memory != _|_ {params.limit.value.memory}, params.memory.value][0]
					}
				}
				if legacy {
					volumeMounts: [for v in params.volumes.value {mountPath: v.mountPath, name: v.name}]
				}
				if params.volumeMounts.value != _|_ {
					volumeMounts: mounts
				}
				if params.livenessProbe.value != _|_ {
					livenessProbe: params.livenessProbe.value
				}
				if params.readinessProbe.value != _|_ {
					readinessProbe: params.readinessProbe.value
				}
			}]
			if params.imagePullSecrets.value != _|_ {
				imagePullSecrets: [for v in params.imagePullSecrets.value {name: v}]
			}
			if legacy {
				volumes: [for v in params.volumes.value {
					name: v.name
					if v.type == "pvc" {
						persistentVolumeClaim: claimName: v.claimName
					}
					if v.type == "configMap" {
						configMap: {
							defaultMode: v.defaultMode
							name:        v.cmName
							if v.items != _|_ {
								items: v.items
							}
						}
					}
					if v.type == "secret" {
						secret: {
							defaultMode: v.defaultMode
							secretName:  v.secretName
							if v.items != _|_ {
								items: v.items
							}
						}
					}
					if v.type == "emptyDir" {
						emptyDir: medium: v.medium
					}
				}]
			}
			if params.volumeMounts.value != _|_ {
				volumes: podVolumes
			}
		}
	}
}

// Service is a long-running apps/v1 workload of kind #kind, its exposed ports
// published as the Service #expose.
let Service = Pod & {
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

// Routed is a Service whose ports may target another container port and pin a node port.
let Routed = Service & {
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

webservice: Routed & {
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

statefulset: Routed & {
	description: "Describes long-running, scalable, containerized services used to manage stateful application, like database."
	#kind:       "StatefulSet"
	#expose:     "statefulsetsExpose"
	workload: type: "statefulsets.apps"
	params: volumeMounts: type: #VolumeMounts
	status: #ReplicaHealth
}

daemon: Service & {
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

"cron-task": Pod & {
	description: "Describes cron jobs that run code or a script to completion."
	workload: type: "autodetects.core.oam.dev"

	params: {
		schedule: {type: string, required: true, description: "Specify the schedule in Cron format, see https://en.wikipedia.org/wiki/Cron"}
		startingDeadlineSeconds: {type: int, description: "Specify deadline in seconds for starting the job if it misses scheduled"}
		suspend: {type: bool, default: false, description: "suspend subsequent executions"}
		concurrencyPolicy: {type: "Allow" | "Forbid" | "Replace", default: "Allow", description: "Specifies how to treat concurrent executions of a Job"}
		successfulJobsHistoryLimit: {type: int, default: 3, description: "The number of successful finished jobs to retain"}
		failedJobsHistoryLimit: {type: int, default: 1, description: "The number of failed finished jobs to retain"}
		count: {type: int, default: 1, short: "c", description: "Specify number of tasks to run in parallel"}
		restart: {type: string, default: "Never", description: "Define the job restart policy, the value can only be Never or OnFailure. By default, it's Never."}
		volumeMounts: type: #VolumeMounts
		hostAliases: {type: #HostAliases, description: "An optional list of hosts and IPs that will be injected into the pod's hosts file"}
		ttlSecondsAfterFinished: {type: int, description: "Limits the lifetime of a Job that has finished"}
		activeDeadlineSeconds: {type: int, description: "The duration in seconds relative to the startTime that the job may be continuously active before the system tries to terminate it"}
		backoffLimit: {type: int, default: 6, description: "The number of retries before marking this job failed"}
		livenessProbe: type:  #HealthProbe
		readinessProbe: type: #HealthProbe
	}

	_pod: spec: {
		restartPolicy: params.restart.value
		if params.hostAliases.value != _|_ {
			hostAliases: [for v in params.hostAliases.value {ip: v.ip, hostnames: v.hostnames}]
		}
	}

	workload: resource: {
		if context.clusterVersion.minor < 25 {
			apiVersion: "batch/v1beta1"
		}
		if context.clusterVersion.minor >= 25 {
			apiVersion: "batch/v1"
		}
		kind: "CronJob"
		spec: {
			schedule:                   params.schedule.value
			concurrencyPolicy:          params.concurrencyPolicy.value
			suspend:                    params.suspend.value
			successfulJobsHistoryLimit: params.successfulJobsHistoryLimit.value
			failedJobsHistoryLimit:     params.failedJobsHistoryLimit.value
			if params.startingDeadlineSeconds.value != _|_ {
				startingDeadlineSeconds: params.startingDeadlineSeconds.value
			}
			jobTemplate: {
				metadata: _pod.metadata
				spec: {
					parallelism: params.count.value
					completions: params.count.value
					if params.ttlSecondsAfterFinished.value != _|_ {
						ttlSecondsAfterFinished: params.ttlSecondsAfterFinished.value
					}
					if params.activeDeadlineSeconds.value != _|_ {
						activeDeadlineSeconds: params.activeDeadlineSeconds.value
					}
					backoffLimit: params.backoffLimit.value
					template:     _pod
				}
			}
		}
	}
}
