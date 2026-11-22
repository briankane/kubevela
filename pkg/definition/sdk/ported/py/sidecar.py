"""sidecar, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, def_,
                                     each, eq, int_type, list_type, local, ne, not_, one_of, optional, or_, param_of,
                                     param_refs, patch_key, raw_param, string_type, trait_schema, usage)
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
v = local("v")

print(define_trait(
	"sidecar",
	helpers={
		# A trait patching the pod template of the common pod-owning workloads, which
		# restarts their pods.
		Let("PodTrait"): all_of(trait_schema, {
			"podDisruptive": True,
			"appliesTo": list_type(string_type).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		secretKeyRef: {
			Doc("name"): usage("The name of the secret in the pod's namespace to select from"),
			"name": string_type,
			Doc("key"): usage("The key of the secret to select from. Must be a valid secret key"),
			"key": string_type,
		},
		configMapKeyRef: {
			Doc("name"): usage("The name of the config map in the pod's namespace to select from"),
			"name": string_type,
			Doc("key"): usage("The key of the config map to select from. Must be a valid secret key"),
			"key": string_type,
		},
		# One environment variable; open, so a trait can add sources of its own.
		Let("EnvVar"): {
			Doc("name"): usage("Environment variable name"),
			"name": string_type,
			Doc(optional("value")): usage("The value of the environment variable"),
			optional("value"): string_type,
			Doc(optional("valueFrom")): usage("Specifies a source the value of this var should come from"),
			optional("valueFrom"): {
				Doc(optional("secretKeyRef")): usage("Selects a key of a secret in the pod's namespace"),
				optional("secretKeyRef"): secretKeyRef,
				Doc(optional("configMapKeyRef")): usage("Selects a key of a config map in the pod's namespace"),
				optional("configMapKeyRef"): configMapKeyRef,
			},
		},
		# A trait adding a container of its own to the pod, called a #kind container.
		Let("AddsContainer"): all_of(podTrait, {
			kind: string_type,
			"params": {
				"name": {
					"type": string_type,
					"required": True,
					"description": cue("\"Specify the name of \\(#kind) container\""),
				},
				"image": {
					"type": string_type,
					"required": True,
					"description": cue("\"Specify the image of \\(#kind) container\""),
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
				optional("httpHeaders"): list_type({
					"name": string_type,
					"value": string_type,
				}),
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
	with_=[addsContainer],
	more={
		kind: "sidecar",
		container: {
			If(p.volumes.is_set()): {
				"volumeMounts": [
					each(For("v", p.volumes), {
						"mountPath": v.path,
						"name": v.name,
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
		"cmd": {
			"description": "Specify the commands run in the sidecar",
		},
		"args": {
			"description": "Specify the args in the sidecar",
		},
		"env": param_of(list_type({
	optional("valueFrom"): {
		Doc(optional("fieldRef")): usage("Specify the field reference for env"),
		optional("fieldRef"): {
			Doc("fieldPath"): usage("Specify the field path for env"),
			"fieldPath": string_type,
		},
	},
})).describe("Specify the env in the sidecar").optional(),
		"volumes": param_of(list_type({
	"name": string_type,
	"path": string_type,
})).describe("Specify the shared volume path").optional(),
		"livenessProbe": param_of(healthProbe).describe("Instructions for assessing whether the container is alive.").optional(),
		"readinessProbe": param_of(healthProbe).describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
		"ports": param_of(list_type({
	Doc("containerPort"): usage("The port that the container exposes"),
	"containerPort": int_type.above(0).max(65535),
	Doc("protocol"): usage("The protocol for the port"),
	"protocol": one_of("UDP", "SCTP").default("TCP"),
	Doc(optional("name")): usage("The name for the port"),
	optional("name"): string_type,
	Doc(optional("hostPort")): usage("The host port to map to the container port"),
	optional("hostPort"): int_type.above(0).max(65535),
})).describe("Specify the ports of the sidecar container").optional(),
	}),
	patch={
		Doc("spec"): patch_key("name"),
		"spec": {
			"template": {
				"spec": {
					"containers": [
						container,
					],
				},
			},
		},
	},
))
