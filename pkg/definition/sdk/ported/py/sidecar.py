"""sidecar, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt
from vela_definitions.define import (If, Let, context, decl, def_, int_type, list_for, list_type, local, marked, one_of,
                                     optional, param_of, param_refs, string_type, trait_schema)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()
configMapKeyRef = def_("ConfigMapKeyRef")
healthProbe = def_("HealthProbe")
secretKeyRef = def_("SecretKeyRef")
container = def_("container")
kind = def_("kind")
addsContainer = local("AddsContainer")
envVar = local("EnvVar")
podTrait = local("PodTrait")

print(define_trait(
	"sidecar",
	helpers={
		# A trait patching the pod template of the common pod-owning workloads, which
		# restarts their pods.
		Let("PodTrait"): trait_schema.with_({
			"podDisruptive": True,
			"appliesTo": list_type(string_type).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		secretKeyRef: {
			"name": marked(string_type).usage("The name of the secret in the pod's namespace to select from"),
			"key": marked(string_type).usage("The key of the secret to select from. Must be a valid secret key"),
		},
		configMapKeyRef: {
			"name": marked(string_type).usage("The name of the config map in the pod's namespace to select from"),
			"key": marked(string_type).usage("The key of the config map to select from. Must be a valid secret key"),
		},
		# One environment variable; open, so a trait can add sources of its own.
		Let("EnvVar"): {
			"name": marked(string_type).usage("Environment variable name"),
			optional("value"): marked(string_type).usage("The value of the environment variable"),
			optional("valueFrom"): marked({
				optional("secretKeyRef"): marked(secretKeyRef).usage("Selects a key of a secret in the pod's namespace"),
				optional("configMapKeyRef"): marked(configMapKeyRef).usage("Selects a key of a config map in the pod's namespace"),
			}).usage("Specifies a source the value of this var should come from"),
		},
		# A trait adding a container of its own to the pod, called a #kind container.
		Let("AddsContainer"): podTrait.with_({
			kind: string_type,
			"params": {
				"name": {
					"type": string_type,
					"required": True,
					"description": fmt("Specify the name of {} container", kind),
				},
				"image": {
					"type": string_type,
					"required": True,
					"description": fmt("Specify the image of {} container", kind),
				},
				"cmd": {
					"type": list_type(string_type),
				},
				"args": {
					"type": list_type(string_type),
				},
				"env": {
					"type": list_type(envVar),
				},
			},
			# #container is the fields of the added container the parameters above set.
			container: {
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
		healthProbe: {
			optional("exec"): marked({
				"command": marked(list_type(string_type)).usage("A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures."),
			}).usage("Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute."),
			optional("httpGet"): marked({
				"path": marked(string_type).usage("The endpoint, relative to the port, to which the HTTP GET request should be directed."),
				"port": marked(int_type).usage("The TCP socket within the container to which the HTTP GET request should be directed."),
				optional("httpHeaders"): list_type({
					"name": string_type,
					"value": string_type,
				}),
			}).usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
			optional("tcpSocket"): marked({
				"port": marked(int_type).usage("The TCP socket within the container that should be probed to assess container health."),
			}).usage("Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute."),
			"initialDelaySeconds": marked(int_type.default(0)).usage("Number of seconds after the container is started before the first probe is initiated."),
			"periodSeconds": marked(int_type.default(10)).usage("How often, in seconds, to execute the probe."),
			"timeoutSeconds": marked(int_type.default(1)).usage("Number of seconds after which the probe times out."),
			"successThreshold": marked(int_type.default(1)).usage("Minimum consecutive successes for the probe to be considered successful after having failed."),
			"failureThreshold": marked(int_type.default(3)).usage("Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe)."),
		},
	},
	with_=[addsContainer],
	more={
		kind: "sidecar",
		container: {
			If(p.volumes.is_set()): {
				"volumeMounts": list_for(p.volumes, lambda volume: {
						"mountPath": volume.path,
						"name": volume.name,
					}),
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
		"cmd": {
			"description": "Specify the commands run in the sidecar",
		},
		"args": {
			"description": "Specify the args in the sidecar",
		},
		"env": param_of(list_type({
	optional("valueFrom"): {
		optional("fieldRef"): marked({
			"fieldPath": marked(string_type).usage("Specify the field path for env"),
		}).usage("Specify the field reference for env"),
	},
})).describe("Specify the env in the sidecar").optional(),
		"volumes": param_of(list_type({
	"name": string_type,
	"path": string_type,
})).describe("Specify the shared volume path").optional(),
		"livenessProbe": param_of(healthProbe).describe("Instructions for assessing whether the container is alive.").optional(),
		"readinessProbe": param_of(healthProbe).describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
		"ports": param_of(list_type({
	"containerPort": marked(int_type.above(0).max(65535)).usage("The port that the container exposes"),
	"protocol": marked(one_of("UDP", "SCTP").default("TCP")).usage("The protocol for the port"),
	optional("name"): marked(string_type).usage("The name for the port"),
	optional("hostPort"): marked(int_type.above(0).max(65535)).usage("The host port to map to the container port"),
})).describe("Specify the ports of the sidecar container").optional(),
	}),
	patch={
		"spec": marked({
			"template": {
				"spec": {
					"containers": [
						container,
					],
				},
			},
		}).patch_key("name"),
	},
))
