"""worker, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"component",
	"worker",
	{
		"description": "Describes long-running, scalable, containerized services that running at backend. They do NOT have network endpoint to receive external network traffic.",
		"labels": {
			"ui-hidden": "true",
		},
		"params": decl({
			"image": string().describe("Which image would you like to use for your service").short("i"),
			"imagePullPolicy": string().describe("Specify image pull policy for your service").optional(),
			"imagePullSecrets": list_of(string()).describe("Specify image pull secrets for your service").optional(),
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
			"volumeMounts": cue_type(r'''{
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
		items?: [...{
			key:  string
			path: string
			mode: *511 | int
		}]
	}]
	// +usage=Mount Secret type volume
	secret?: [...{
		name:        string
		mountPath:   string
		defaultMode: *420 | int
		secretName:  string
		items?: [...{
			key:  string
			path: string
			mode: *511 | int
		}]
	}]
	// +usage=Mount EmptyDir type volume
	emptyDir?: [...{
		name:      string
		mountPath: string
		medium:    *"" | "Memory"
	}]
	// +usage=Mount HostPath type volume
	hostPath?: [...{
		name:      string
		mountPath: string
		path:      string
	}]
}''').optional(),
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
}]''').describe("Deprecated field, use volumeMounts instead.").optional(),
			"livenessProbe": cue_type("#HealthProbe").describe("Instructions for assessing whether the container is alive.").optional(),
			"readinessProbe": cue_type("#HealthProbe").describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
		}),
		"status": {
			Let("out"): ctx.output,
			Let("ready"): cue("[if out.status.readyReplicas != _|_ {out.status.readyReplicas}, 0][0]"),
			Let("updated"): cue("[if out.status.updatedReplicas != _|_ {out.status.updatedReplicas}, 0][0]"),
			Let("replicas"): cue("[if out.status.replicas != _|_ {out.status.replicas}, 0][0]"),
			Let("observed"): cue("[if out.status.observedGeneration != _|_ {out.status.observedGeneration}, 0][0]"),
			"healthy": and_(and_(and_(eq(cue("out.spec.replicas"), cue("ready")), eq(cue("out.spec.replicas"), cue("updated"))), eq(cue("out.spec.replicas"), cue("replicas"))), cue("(observed \u003e= out.metadata.generation)")),
			"message": cue("\"Ready:\\(ready)/\\(out.spec.replicas)\""),
		},
		Let("mountsArray"): cue(r'''[
	if params.volumeMounts.value != _|_ && params.volumeMounts.value.pvc != _|_ for v in params.volumeMounts.value.pvc {
		{
			mountPath: v.mountPath
			if v.subPath != _|_ {
				subPath: v.subPath
			}
			name: v.name
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.configMap != _|_ for v in params.volumeMounts.value.configMap {
		{
			mountPath: v.mountPath
			if v.subPath != _|_ {
				subPath: v.subPath
			}
			name: v.name
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.secret != _|_ for v in params.volumeMounts.value.secret {
		{
			mountPath: v.mountPath
			if v.subPath != _|_ {
				subPath: v.subPath
			}
			name: v.name
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.emptyDir != _|_ for v in params.volumeMounts.value.emptyDir {
		{
			mountPath: v.mountPath
			if v.subPath != _|_ {
				subPath: v.subPath
			}
			name: v.name
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.hostPath != _|_ for v in params.volumeMounts.value.hostPath {
		{
			mountPath: v.mountPath
			if v.subPath != _|_ {
				subPath: v.subPath
			}
			name: v.name
		}
	},
]'''),
		Let("volumesList"): cue(r'''[
	if params.volumeMounts.value != _|_ && params.volumeMounts.value.pvc != _|_ for v in params.volumeMounts.value.pvc {
		{
			name: v.name
			persistentVolumeClaim: claimName: v.claimName
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.configMap != _|_ for v in params.volumeMounts.value.configMap {
		{
			name: v.name
			configMap: {
				defaultMode: v.defaultMode
				name:        v.cmName
				if v.items != _|_ {
					items: v.items
				}
			}
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.secret != _|_ for v in params.volumeMounts.value.secret {
		{
			name: v.name
			secret: {
				defaultMode: v.defaultMode
				secretName:  v.secretName
				if v.items != _|_ {
					items: v.items
				}
			}
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.emptyDir != _|_ for v in params.volumeMounts.value.emptyDir {
		{
			name: v.name
			emptyDir: medium: v.medium
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.hostPath != _|_ for v in params.volumeMounts.value.hostPath {
		{
			name: v.name
			hostPath: {
				path: v.path
			}
		}
	},
]'''),
		Let("deDupVolumesArray"): cue(r'''[
	for val in [
		for i, vi in volumesList {
			for j, vj in volumesList if j < i && vi.name == vj.name {
				_ignore: true
			}
			vi
		},
	] if val._ignore == _|_ {
		val
	},
]'''),
		"workload": {
			"type": "deployments.apps",
			"resource": {
				"apiVersion": "apps/v1",
				"kind": "Deployment",
				"spec": {
					"selector": {
						"matchLabels": {
							"app.oam.dev/component": ctx.name,
						},
					},
					"template": {
						"metadata": {
							"labels": {
								"app.oam.dev/name": ctx.appName,
								"app.oam.dev/component": ctx.name,
							},
						},
						"spec": {
							"containers": [
								{
									"name": ctx.name,
									"image": p.image,
									If(p.imagePullPolicy.is_set()): {
										"imagePullPolicy": p.imagePullPolicy,
									},
									If(p.cmd.is_set()): {
										"command": p.cmd,
									},
									If(p.env.is_set()): {
										"env": p.env,
									},
									If(p.cpu.is_set()): {
										"resources": {
											"limits": {
												"cpu": p.cpu,
											},
											"requests": {
												"cpu": p.cpu,
											},
										},
									},
									If(p.memory.is_set()): {
										"resources": {
											"limits": {
												"memory": p.memory,
											},
											"requests": {
												"memory": p.memory,
											},
										},
									},
									If(and_(p.volumes.is_set(), not_(p.volumeMounts.is_set()))): {
										"volumeMounts": cue(r'''[for v in params.volumes.value {
	{
		mountPath: v.mountPath
		name:      v.name
	}}]'''),
									},
									If(p.volumeMounts.is_set()): {
										"volumeMounts": cue("mountsArray"),
									},
									If(p.livenessProbe.is_set()): {
										"livenessProbe": p.livenessProbe,
									},
									If(p.readinessProbe.is_set()): {
										"readinessProbe": p.readinessProbe,
									},
								},
							],
							If(p.imagePullSecrets.is_set()): {
								"imagePullSecrets": [
									each(For("v", p.imagePullSecrets), {
										"name": cue("v"),
									}),
								],
							},
							If(and_(p.volumes.is_set(), not_(p.volumeMounts.is_set()))): {
								"volumes": cue(r'''[for v in params.volumes.value {
	{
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
	}
}]'''),
							},
							If(p.volumeMounts.is_set()): {
								"volumes": cue("deDupVolumesArray"),
							},
						},
					},
				},
			},
		},
	},
	helpers={
		"#HealthProbe": {
			Doc("exec?"): "+usage=Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute.",
			"exec?": {
				Doc("command"): "+usage=A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures.",
				"command": cue("[...string]"),
			},
			Doc("httpGet?"): "+usage=Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute.",
			"httpGet?": {
				Doc("path"): "+usage=The endpoint, relative to the port, to which the HTTP GET request should be directed.",
				"path": cue("string"),
				Doc("port"): "+usage=The TCP socket within the container to which the HTTP GET request should be directed.",
				"port": cue("int"),
				"httpHeaders?": cue(r'''[...{
	name:  string
	value: string
}]'''),
			},
			Doc("tcpSocket?"): "+usage=Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute.",
			"tcpSocket?": {
				Doc("port"): "+usage=The TCP socket within the container that should be probed to assess container health.",
				"port": cue("int"),
			},
			Doc("initialDelaySeconds"): "+usage=Number of seconds after the container is started before the first probe is initiated.",
			"initialDelaySeconds": cue("*0 | int"),
			Doc("periodSeconds"): "+usage=How often, in seconds, to execute the probe.",
			"periodSeconds": cue("*10 | int"),
			Doc("timeoutSeconds"): "+usage=Number of seconds after which the probe times out.",
			"timeoutSeconds": cue("*1 | int"),
			Doc("successThreshold"): "+usage=Minimum consecutive successes for the probe to be considered successful after having failed.",
			"successThreshold": cue("*1 | int"),
			Doc("failureThreshold"): "+usage=Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe).",
			"failureThreshold": cue("*3 | int"),
		},
	},
))
