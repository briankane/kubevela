"""task, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"component",
	"task",
	{
		"description": "Describes jobs that run code or a script to completion.",
		"params": decl({
			"labels": cue_type(r'''{
	[string]: string
}''').describe("Specify the labels in the workload").optional(),
			"annotations": cue_type(r'''{
	[string]: string
}''').describe("Specify the annotations in the workload").optional(),
			"count": integer().describe("Specify number of tasks to run in parallel").default(1).short("c"),
			"image": string().describe("Which image would you like to use for your service").short("i"),
			"imagePullPolicy": enum("Always", "Never", "IfNotPresent").describe("Specify image pull policy for your service").optional(),
			"imagePullSecrets": list_of(string()).describe("Specify image pull secrets for your service").optional(),
			"restart": string().describe("Define the job restart policy, the value can only be Never or OnFailure. By default, it's Never.").default("Never"),
			"cmd": list_of(string()).describe("Commands to run in the container").optional(),
			"env": cue_type(r'''[...{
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
}]''').describe("Define arguments by using environment variables").optional(),
			"cpu": string().describe("Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)").optional(),
			"memory": string().describe("Specifies the attributes of the memory resource required for the container.").optional(),
			"volumes": cue_type(r'''[...{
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
		items?: [...{
			key:  string
			path: string
			mode: *511 | int
		}]
	}
	if type == "secret" {
		defaultMode: *420 | int
		secretName:  string
		items?: [...{
			key:  string
			path: string
			mode: *511 | int
		}]
	}
	if type == "emptyDir" {
		medium: *"" | "Memory"
	}
}]''').describe("Declare volumes and volumeMounts").optional(),
			"livenessProbe": cue_type("#HealthProbe").describe("Instructions for assessing whether the container is alive.").optional(),
			"readinessProbe": cue_type("#HealthProbe").describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
		}),
		"status": {
			Let("st"): ctx.output.status,
			Let("active"): cue("[if st.active != _|_ {st.active}, 0][0]"),
			Let("failed"): cue("[if st.failed != _|_ {st.failed}, 0][0]"),
			Let("succeeded"): cue("[if st.succeeded != _|_ {st.succeeded}, 0][0]"),
			"healthy": eq(cue("succeeded"), ctx.output.spec.parallelism),
			"message": cue("\"Active/Failed/Succeeded:\\(active)/\\(failed)/\\(succeeded)\""),
		},
		"workload": {
			"definition": {
				"apiVersion": "batch/v1",
				"kind": "Job",
			},
			"type": "jobs.batch",
			"resource": {
				"apiVersion": "batch/v1",
				"kind": "Job",
				"metadata": {
					"name": cue("\"\\(context.appName)-\\(context.name)\""),
				},
				"spec": {
					"parallelism": p.count,
					"completions": p.count,
					"template": {
						"metadata": cue(r'''{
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
}'''),
						"spec": cue(r'''{
	restartPolicy: params.restart.value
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
		if params.cpu.value != _|_ {
			resources: {
				limits: cpu:   params.cpu.value
				requests: cpu: params.cpu.value
			}
		}
		if params.memory.value != _|_ {
			resources: {
				limits: memory:   params.memory.value
				requests: memory: params.memory.value
			}
		}
		if params.livenessProbe.value != _|_ {
			livenessProbe: params.livenessProbe.value
		}
		if params.readinessProbe.value != _|_ {
			readinessProbe: params.readinessProbe.value
		}
		if params.volumes.value != _|_ {
			volumeMounts: [for v in params.volumes.value {
				mountPath: v.mountPath
				name:      v.name
			}]
		}
	}]

	if params.volumes.value != _|_ {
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

	if params.imagePullSecrets.value != _|_ {
		imagePullSecrets: [for v in params.imagePullSecrets.value {
			name: v
		}]
	}
}'''),
					},
				},
			},
		},
	},
	prelude=r'''#HealthProbe: {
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
''',
))
