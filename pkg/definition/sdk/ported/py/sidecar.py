"""sidecar, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, each, eq,
                                     ne, not_, or_, param_refs, raw_param)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

print(define_trait(
	"sidecar",
	helpers={
		# A trait patching the pod template of the common pod-owning workloads, which
		# restarts their pods.
		Let("PodTrait"): all_of(cue("definition.#Trait"), {
			"podDisruptive": True,
			"appliesTo": cue("*[\"deployments.apps\", \"statefulsets.apps\", \"daemonsets.apps\", \"jobs.batch\"] | [...string]"),
		}),
		"#SecretKeyRef": {
			Doc("name"): "+usage=The name of the secret in the pod's namespace to select from",
			"name": cue("string"),
			Doc("key"): "+usage=The key of the secret to select from. Must be a valid secret key",
			"key": cue("string"),
		},
		"#ConfigMapKeyRef": {
			Doc("name"): "+usage=The name of the config map in the pod's namespace to select from",
			"name": cue("string"),
			Doc("key"): "+usage=The key of the config map to select from. Must be a valid secret key",
			"key": cue("string"),
		},
		# One environment variable; open, so a trait can add sources of its own.
		Let("EnvVar"): {
			Doc("name"): "+usage=Environment variable name",
			"name": cue("string"),
			Doc("value?"): "+usage=The value of the environment variable",
			"value?": cue("string"),
			Doc("valueFrom?"): "+usage=Specifies a source the value of this var should come from",
			"valueFrom?": {
				Doc("secretKeyRef?"): "+usage=Selects a key of a secret in the pod's namespace",
				"secretKeyRef?": cue("#SecretKeyRef"),
				Doc("configMapKeyRef?"): "+usage=Selects a key of a config map in the pod's namespace",
				"configMapKeyRef?": cue("#ConfigMapKeyRef"),
			},
		},
		# A trait adding a container of its own to the pod, called a #kind container.
		Let("AddsContainer"): all_of(cue("PodTrait"), {
			"#kind": cue("string"),
			"params": {
				"name": {
					"type": cue("string"),
					"required": True,
					"description": cue("\"Specify the name of \\(#kind) container\""),
				},
				"image": {
					"type": cue("string"),
					"required": True,
					"description": cue("\"Specify the image of \\(#kind) container\""),
				},
				"cmd": {
					"type": cue("[...string]"),
				},
				"args": {
					"type": cue("[...string]"),
				},
				"env": {
					"type": cue("[...EnvVar]"),
				},
			},
			# #container is the fields of the added container the parameters above set.
			"#container": {
				"name": p.name,
				"image": p.image,
				If(p.cmd.is_set()): {
					"command": p.cmd,
				},
				If(p.args.is_set()): {
					"args": p.args,
				},
				If(p.env.is_set()): {
					"env": p.env,
				},
			},
		}),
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
	with_=[cue("AddsContainer")],
	more={
		"#kind": "sidecar",
		"#container": {
			If(p.volumes.is_set()): {
				"volumeMounts": [
					each(For("v", p.volumes), {
						"mountPath": cue("v.path"),
						"name": cue("v.name"),
					}),
				],
			},
			If(p.livenessProbe.is_set()): {
				"livenessProbe": p.livenessProbe,
			},
			If(p.readinessProbe.is_set()): {
				"readinessProbe": p.readinessProbe,
			},
			If(p.ports.is_set()): {
				"ports": p.ports,
			},
		},
	},
	description="Inject a sidecar container to K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params=decl({
		"cmd": raw_param(r'''{
	description: "Specify the commands run in the sidecar"
}'''),
		"args": raw_param(r'''{
	description: "Specify the args in the sidecar"
}'''),
		"env": cue_type(r'''[...{
	valueFrom?: {
		// +usage=Specify the field reference for env
		fieldRef?: {
			// +usage=Specify the field path for env
			fieldPath: string
		}
	}
}]''').describe("Specify the env in the sidecar").optional(),
		"volumes": cue_type(r'''[...{
	name: string
	path: string
}]''').describe("Specify the shared volume path").optional(),
		"livenessProbe": cue_type("#HealthProbe").describe("Instructions for assessing whether the container is alive.").optional(),
		"readinessProbe": cue_type("#HealthProbe").describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
		"ports": cue_type(r'''[...{
	// +usage=The port that the container exposes
	containerPort: int & >0 & <=65535
	// +usage=The protocol for the port
	protocol: *"TCP" | "UDP" | "SCTP"
	// +usage=The name for the port
	name?: string
	// +usage=The host port to map to the container port
	hostPort?: int & >0 & <=65535
}]''').describe("Specify the ports of the sidecar container").optional(),
	}),
	patch={
		Doc("spec"): "+patchKey=name",
		"spec": {
			"template": {
				"spec": {
					"containers": [
						cue("#container"),
					],
				},
			},
		},
	},
))
