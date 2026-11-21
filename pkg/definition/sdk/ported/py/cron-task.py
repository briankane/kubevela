"""cron-task, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"component",
	"cron-task",
	all_of(cue("_Pod"), {
		"workload": {
			"resource": all_of(cue("k8s.#CronJob"), cue(r'''{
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
}''')),
			"type": "autodetects.core.oam.dev",
		},
		"description": "Describes cron jobs that run code or a script to completion.",
		"params": decl({
			"schedule": string().describe("Specify the schedule in Cron format, see https://en.wikipedia.org/wiki/Cron"),
			"startingDeadlineSeconds": integer().describe("Specify deadline in seconds for starting the job if it misses scheduled").optional(),
			"suspend": boolean().describe("suspend subsequent executions").default(False),
			"concurrencyPolicy": enum("Allow", "Forbid", "Replace").describe("Specifies how to treat concurrent executions of a Job").default("Allow"),
			"successfulJobsHistoryLimit": integer().describe("The number of successful finished jobs to retain").default(3),
			"failedJobsHistoryLimit": integer().describe("The number of failed finished jobs to retain").default(1),
			"count": integer().describe("Specify number of tasks to run in parallel").default(1).short("c"),
			"restart": string().describe("Define the job restart policy, the value can only be Never or OnFailure. By default, it's Never.").default("Never"),
			"volumeMounts": cue_type("#VolumeMounts").optional(),
			"hostAliases": cue_type("#HostAliases").describe("An optional list of hosts and IPs that will be injected into the pod's hosts file").optional(),
			"ttlSecondsAfterFinished": integer().describe("Limits the lifetime of a Job that has finished").optional(),
			"activeDeadlineSeconds": integer().describe("The duration in seconds relative to the startTime that the job may be continuously active before the system tries to terminate it").optional(),
			"backoffLimit": integer().describe("The number of retries before marking this job failed").default(6),
			"livenessProbe": cue_type("#HealthProbe").optional(),
			"readinessProbe": cue_type("#HealthProbe").optional(),
		}),
		"_pod": {
			"spec": cue(r'''{
	restartPolicy: params.restart.value
	if params.hostAliases.value != _|_ {
		hostAliases: [for v in params.hostAliases.value {ip: v.ip, hostnames: v.hostnames}]
	}
}'''),
		},
	}),
	imports=["vela/k8s"],
	prelude=r'''// _Pod is a workload whose resource carries _pod, the pod template.
_Pod: definition.#Component & {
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
''',
))
