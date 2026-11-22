"""worker, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, LABEL_APP_COMPONENT, LABEL_APP_NAME, Let, NULL, all_of, and_,
                                     call, context, cue, decl, def_, each, eq, int_type, list_type, local, ne, not_,
                                     optional, or_, or_else, param_refs, raw_param, string_type, usage)
from vela_definitions.roles import define_component
from vela_definitions.kinds import deployment

p = param_refs()
ctx = context()
healthProbe = def_("HealthProbe")
deDupVolumesArray = local("deDupVolumesArray")
mountsArray = local("mountsArray")
out = local("out")
ready = local("ready")
replicas = local("replicas")
updated = local("updated")
v = local("v")

print(define_component(
	"worker",
	helpers={
		healthProbe: {
			Doc(optional("exec")): usage("Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute."),
			optional("exec"): {
				Doc("command"): usage("A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures."),
				"command": list_type(string_type),
			},
			Doc(optional("httpGet")): usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
			optional("httpGet"): {
				Doc("path"): usage("The endpoint, relative to the port, to which the HTTP GET request should be directed."),
				"path": string_type,
				Doc("port"): usage("The TCP socket within the container to which the HTTP GET request should be directed."),
				"port": int_type,
				optional("httpHeaders"): cue(r'''[...{
	name:  string
	value: string
}]'''),
			},
			Doc(optional("tcpSocket")): usage("Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute."),
			optional("tcpSocket"): {
				Doc("port"): usage("The TCP socket within the container that should be probed to assess container health."),
				"port": int_type,
			},
			Doc("initialDelaySeconds"): usage("Number of seconds after the container is started before the first probe is initiated."),
			"initialDelaySeconds": int_type.default(0),
			Doc("periodSeconds"): usage("How often, in seconds, to execute the probe."),
			"periodSeconds": int_type.default(10),
			Doc("timeoutSeconds"): usage("Number of seconds after which the probe times out."),
			"timeoutSeconds": int_type.default(1),
			Doc("successThreshold"): usage("Minimum consecutive successes for the probe to be considered successful after having failed."),
			"successThreshold": int_type.default(1),
			Doc("failureThreshold"): usage("Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe)."),
			"failureThreshold": int_type.default(3),
		},
	},
	more={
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
	},
	description="Describes long-running, scalable, containerized services that running at backend. They do NOT have network endpoint to receive external network traffic.",
	labels={
		"ui-hidden": "true",
	},
	params=decl({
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
	status={
		Let("out"): ctx.output,
		Let("ready"): or_else(out.status.readyReplicas, 0),
		Let("updated"): or_else(out.status.updatedReplicas, 0),
		Let("replicas"): or_else(out.status.replicas, 0),
		Let("observed"): or_else(out.status.observedGeneration, 0),
		"healthy": and_(and_(and_(eq(out.spec.replicas, ready), eq(out.spec.replicas, updated)), eq(out.spec.replicas, replicas)), cue("(observed \u003e= out.metadata.generation)")),
		"message": cue("\"Ready:\\(ready)/\\(out.spec.replicas)\""),
	},
	workload={
		"type": "deployments.apps",
		"resource": deployment({
			"spec": {
				"selector": {
					"matchLabels": {
						LABEL_APP_COMPONENT: ctx.name,
					},
				},
				"template": {
					"metadata": {
						"labels": {
							LABEL_APP_NAME: ctx.appName,
							LABEL_APP_COMPONENT: ctx.name,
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
									"volumeMounts": mountsArray,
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
									"name": v,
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
							"volumes": deDupVolumesArray,
						},
					},
				},
			},
		}),
	},
))
