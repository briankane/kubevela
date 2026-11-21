import (
	"list"
	"vela/definition"
)

// A trait patching the pod template of the common pod-owning workloads, which
// restarts their pods.
let PodTrait = definition.#Trait & {
	podDisruptive: true
	appliesTo: *["deployments.apps", "statefulsets.apps", "daemonsets.apps", "jobs.batch"] | [...string]
}

#SecretKeyRef: {
	// +usage=The name of the secret in the pod's namespace to select from
	name: string
	// +usage=The key of the secret to select from. Must be a valid secret key
	key: string
}

#ConfigMapKeyRef: {
	// +usage=The name of the config map in the pod's namespace to select from
	name: string
	// +usage=The key of the config map to select from. Must be a valid secret key
	key: string
}

// One environment variable; open, so a trait can add sources of its own.
let EnvVar = {
	// +usage=Environment variable name
	name: string
	// +usage=The value of the environment variable
	value?: string
	// +usage=Specifies a source the value of this var should come from
	valueFrom?: {
		// +usage=Selects a key of a secret in the pod's namespace
		secretKeyRef?: #SecretKeyRef
		// +usage=Selects a key of a config map in the pod's namespace
		configMapKeyRef?: #ConfigMapKeyRef
	}
}

// A trait adding a container of its own to the pod, called a #kind container.
let AddsContainer = PodTrait & {
	#kind: string
	params: {
		name: {type: string, required: true, description: "Specify the name of \(#kind) container"}
		image: {type: string, required: true, description: "Specify the image of \(#kind) container"}
		cmd: type:  [...string]
		args: type: [...string]
		env: type:  [...EnvVar]
	}
	// #container is the fields of the added container the parameters above set.
	#container: {
		name:  params.name.value
		image: params.image.value
		if params.cmd.value != _|_ {
			command: params.cmd.value
		}
		if params.args.value != _|_ {
			args: params.args.value
		}
		if params.env.value != _|_ {
			env: params.env.value
		}
	}
}

#HealthProbe: {

	// +usage=Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute.
	exec?: {
		// +usage=A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures.
		command: [...string]
	}

	// +usage=Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute.
	httpGet?: {
		// +usage=The endpoint, relative to the port, to which the HTTP GET request should be directed.
		path: string
		// +usage=The TCP socket within the container to which the HTTP GET request should be directed.
		port: int
		httpHeaders?: [...{
			name:  string
			value: string
		}]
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

sidecar: AddsContainer & {
	#kind:       "sidecar"
	description: "Inject a sidecar container to K8s pod for your workload which follows the pod spec in path 'spec.template'."
	params: {
		cmd: description:  "Specify the commands run in the sidecar"
		args: description: "Specify the args in the sidecar"
		env: {
			description: "Specify the env in the sidecar"
			type: [...{
				valueFrom?: {
					// +usage=Specify the field reference for env
					fieldRef?: {
						// +usage=Specify the field path for env
						fieldPath: string
					}
				}
			}]
		}
		volumes: {
			description: "Specify the shared volume path"
			type: [...{
				name: string
				path: string
			}]
		}
		livenessProbe: {type: #HealthProbe, description: "Instructions for assessing whether the container is alive."}
		readinessProbe: {type: #HealthProbe, description: "Instructions for assessing whether the container is in a suitable state to serve traffic."}
		ports: {
			description: "Specify the ports of the sidecar container"
			type: [...{
				// +usage=The port that the container exposes
				containerPort: int & >0 & <=65535
				// +usage=The protocol for the port
				protocol: *"TCP" | "UDP" | "SCTP"
				// +usage=The name for the port
				name?: string
				// +usage=The host port to map to the container port
				hostPort?: int & >0 & <=65535
			}]
		}
	}
	#container: {
		if params.volumes.value != _|_ {
			volumeMounts: [for v in params.volumes.value {
				mountPath: v.path
				name:      v.name
			}]
		}
		if params.livenessProbe.value != _|_ {
			livenessProbe: params.livenessProbe.value
		}
		if params.readinessProbe.value != _|_ {
			readinessProbe: params.readinessProbe.value
		}
		if params.ports.value != _|_ {
			ports: params.ports.value
		}
	}
	patch: {
		// +patchKey=name
		spec: template: spec: containers: [#container]
	}
}

"init-container": AddsContainer & {
	#kind:       "init"
	description: "add an init container and use shared volume with pod"
	params: {
		imagePullPolicy: {type: "IfNotPresent" | "Always" | "Never", default: "IfNotPresent", description: "Specify image pull policy for your service"}
		cmd: description:  "Specify the commands run in the init container"
		args: description: "Specify the args run in the init container"
		env: description:  "Specify the env run in the init container"
		mountName: {type: string, default: "workdir", description: "Specify the mount name of shared volume"}
		appMountPath: {type: string, required: true, description: "Specify the mount path of app container"}
		initMountPath: {type: string, required: true, description: "Specify the mount path of init container"}
		extraVolumeMounts: {
			required:    true
			description: "Specify the extra volume mounts for the init container"
			type: [...{
				// +usage=The name of the volume to be mounted
				name: string
				// +usage=The mountPath for mount in the init container
				mountPath: string
			}]
		}
	}
	// The patcher matches entries on a concrete name and does not resolve
	// defaults, so mountName is interpolated wherever it is a patch key.
	let mount = "\(params.mountName.value)"
	#container: {
		imagePullPolicy: params.imagePullPolicy.value
		// +patchKey=name
		volumeMounts: list.Concat([[{name: mount, mountPath: params.initMountPath.value}], params.extraVolumeMounts.value])
	}
	patch: spec: template: spec: {
		// +patchKey=name
		containers: [{
			name: context.name
			// +patchKey=name
			volumeMounts: [{name: mount, mountPath: params.appMountPath.value}]
		}]
		// +patchKey=name
		initContainers: [#container]
		// +patchKey=name
		volumes: [{name: mount, emptyDir: {}}]
	}
}

#Port: int & >=1 & <=65535

#LifeCycleHandler: {
	exec?: command: [...string]
	httpGet?: {
		path?:  string
		port:   #Port
		host?:  string
		scheme: *"HTTP" | "HTTPS"
		httpHeaders?: [...{
			name:  string
			value: string
		}]
	}
	tcpSocket?: {
		port:  #Port
		host?: string
	}
}

lifecycle: PodTrait & {
	description: "Add lifecycle hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'."
	params: {
		postStart: type: #LifeCycleHandler
		preStop: type:   #LifeCycleHandler
	}
	patch: spec: template: spec: containers: [...{
		lifecycle: {
			if params.postStart.value != _|_ {
				postStart: params.postStart.value
			}
			if params.preStop.value != _|_ {
				preStop: params.preStop.value
			}
		}
	}]
}

#Quantity: =~"^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)$"

resource: PodTrait & {
	description: "Add resource requests and limits on K8s pod for your workload which follows the pod spec in path 'spec.template.'"
	appliesTo: ["deployments.apps", "statefulsets.apps", "daemonsets.apps", "jobs.batch", "cronjobs.batch"]
	// cpu and memory are optional, so their defaults sit in their types: a default
	// would set them, and either one set alone patches only itself.
	params: {
		cpu: {type: *1 | number | string, description: "Specify the amount of cpu for requests and limits; set alone, memory is left as the workload sets it"}
		memory: {type: *"2048Mi" | #Quantity, description: "Specify the amount of memory for requests and limits; set alone, cpu is left as the workload sets it"}
		requests: {
			description: "Specify the resources in requests"
			type: {
				// +usage=Specify the amount of cpu for requests
				cpu: *1 | number | string
				// +usage=Specify the amount of memory for requests
				memory: *"2048Mi" | #Quantity
			}
		}
		limits: {
			description: "Specify the resources in limits"
			type: {
				// +usage=Specify the amount of cpu for limits
				cpu: *1 | number | string
				// +usage=Specify the amount of memory for limits
				memory: *"2048Mi" | #Quantity
			}
		}
	}

	let c = params.cpu.value
	let m = params.memory.value
	let req = params.requests.value
	let lim = params.limits.value
	let both = {
		resources: {
			if c != _|_ && m != _|_ && req == _|_ && lim == _|_ {
				// +patchStrategy=retainKeys
				requests: {cpu: c, memory: m}
				// +patchStrategy=retainKeys
				limits: {cpu: c, memory: m}
			}
			if req != _|_ {
				// +patchStrategy=retainKeys
				requests: {cpu: req.cpu, memory: req.memory}
			}
			if lim != _|_ {
				// +patchStrategy=retainKeys
				limits: {cpu: lim.cpu, memory: lim.memory}
			}
		}
	}

	// cpu or memory alone sets only itself, leaving whatever the workload asks of
	// the other. It is a patch of its own because CUE carries a field's
	// patch-strategy comment from every branch that declares it, taken or not,
	// and retainKeys would drop the other.
	let onlyOne = (c != _|_) != (m != _|_) && req == _|_ && lim == _|_

	// retainKeys on a scalar replaces it in place, where a plain patch would conflict.
	let one = {
		if c != _|_ {
			// +patchStrategy=retainKeys
			cpu: c
		}
		if m != _|_ {
			// +patchStrategy=retainKeys
			memory: m
		}
	}
	let content = [if onlyOne {{resources: {requests: one, limits: one}}}, if !onlyOne {both}][0]

	patch: {
		if context.output.spec != _|_ if context.output.spec.template != _|_ {
			spec: template: spec: {
				// +patchKey=name
				containers: [content]
			}
		}
		if context.output.spec != _|_ if context.output.spec.jobTemplate != _|_ {
			spec: jobTemplate: spec: template: spec: {
				// +patchKey=name
				containers: [content]
			}
		}
	}
}
