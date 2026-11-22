"""worker, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, LABEL_APP_COMPONENT, LABEL_APP_NAME, Let, NULL, all_of, and_,
                                     call, clauses, context, cue, decl, def_, each, embed, eq, ge, hidden, int_type,
                                     list_type, local, lt, ne, not_, one_of, optional, or_, or_else, param_of,
                                     param_refs, raw_param, string_type, usage)
from vela_definitions.roles import define_component
from vela_definitions.kinds import deployment

p = param_refs()
ctx = context()
healthProbe = def_("HealthProbe")
ignore = hidden("ignore")
deDupVolumesArray = local("deDupVolumesArray")
i = local("i")
j = local("j")
mountsArray = local("mountsArray")
observed = local("observed")
out = local("out")
ready = local("ready")
replicas = local("replicas")
type = local("type")
updated = local("updated")
v = local("v")
val = local("val")
vi = local("vi")
vj = local("vj")
volumesList = local("volumesList")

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
	more={
		Let("mountsArray"): [
			each(clauses(If(and_(p.volumeMounts.is_set(), p.volumeMounts.pvc.is_set())), For("v", p.volumeMounts.pvc)), {
				"mountPath": v.mountPath,
				If(v.subPath.is_set()): {
					"subPath": v.subPath,
				},
				"name": v.name,
			}),
			each(clauses(If(and_(p.volumeMounts.is_set(), p.volumeMounts.configMap.is_set())), For("v", p.volumeMounts.configMap)), {
				"mountPath": v.mountPath,
				If(v.subPath.is_set()): {
					"subPath": v.subPath,
				},
				"name": v.name,
			}),
			each(clauses(If(and_(p.volumeMounts.is_set(), p.volumeMounts.secret.is_set())), For("v", p.volumeMounts.secret)), {
				"mountPath": v.mountPath,
				If(v.subPath.is_set()): {
					"subPath": v.subPath,
				},
				"name": v.name,
			}),
			each(clauses(If(and_(p.volumeMounts.is_set(), p.volumeMounts.emptyDir.is_set())), For("v", p.volumeMounts.emptyDir)), {
				"mountPath": v.mountPath,
				If(v.subPath.is_set()): {
					"subPath": v.subPath,
				},
				"name": v.name,
			}),
			each(clauses(If(and_(p.volumeMounts.is_set(), p.volumeMounts.hostPath.is_set())), For("v", p.volumeMounts.hostPath)), {
				"mountPath": v.mountPath,
				If(v.subPath.is_set()): {
					"subPath": v.subPath,
				},
				"name": v.name,
			}),
		],
		Let("volumesList"): [
			each(clauses(If(and_(p.volumeMounts.is_set(), p.volumeMounts.pvc.is_set())), For("v", p.volumeMounts.pvc)), {
				"name": v.name,
				"persistentVolumeClaim": {
					"claimName": v.claimName,
				},
			}),
			each(clauses(If(and_(p.volumeMounts.is_set(), p.volumeMounts.configMap.is_set())), For("v", p.volumeMounts.configMap)), {
				"name": v.name,
				"configMap": {
					"defaultMode": v.defaultMode,
					"name": v.cmName,
					If(v.items.is_set()): {
						"items": v.items,
					},
				},
			}),
			each(clauses(If(and_(p.volumeMounts.is_set(), p.volumeMounts.secret.is_set())), For("v", p.volumeMounts.secret)), {
				"name": v.name,
				"secret": {
					"defaultMode": v.defaultMode,
					"secretName": v.secretName,
					If(v.items.is_set()): {
						"items": v.items,
					},
				},
			}),
			each(clauses(If(and_(p.volumeMounts.is_set(), p.volumeMounts.emptyDir.is_set())), For("v", p.volumeMounts.emptyDir)), {
				"name": v.name,
				"emptyDir": {
					"medium": v.medium,
				},
			}),
			each(clauses(If(and_(p.volumeMounts.is_set(), p.volumeMounts.hostPath.is_set())), For("v", p.volumeMounts.hostPath)), {
				"name": v.name,
				"hostPath": {
					"path": v.path,
				},
			}),
		],
		Let("deDupVolumesArray"): [
			each(clauses(For("val", [
				each(For("i, vi", volumesList), {
					clauses(For("j, vj", volumesList), If(and_(lt(j, i), eq(vi.name, vj.name)))): {
						ignore: True,
					},
					embed(): vi,
				}),
			]), If(not_(val["_ignore"].is_set()))), val),
		],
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
		"env": param_of(list_type({
	Doc("name"): usage("Environment variable name"),
	"name": string_type,
	Doc(optional("value")): usage("The value of the environment variable"),
	optional("value"): string_type,
	Doc(optional("valueFrom")): usage("Specifies a source the value of this var should come from"),
	optional("valueFrom"): {
		Doc(optional("secretKeyRef")): usage("Selects a key of a secret in the pod's namespace"),
		optional("secretKeyRef"): {
			Doc("name"): usage("The name of the secret in the pod's namespace to select from"),
			"name": string_type,
			Doc("key"): usage("The key of the secret to select from. Must be a valid secret key"),
			"key": string_type,
		},
		Doc(optional("configMapKeyRef")): usage("Selects a key of a config map in the pod's namespace"),
		optional("configMapKeyRef"): {
			Doc("name"): usage("The name of the config map in the pod's namespace to select from"),
			"name": string_type,
			Doc("key"): usage("The key of the config map to select from. Must be a valid secret key"),
			"key": string_type,
		},
	},
})).describe("Define arguments by using environment variables").optional(),
		"cpu": string().describe("Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)").optional(),
		"memory": string().describe("Specifies the attributes of the memory resource required for the container.").optional(),
		"volumeMounts": param_of({
	Doc(optional("pvc")): usage("Mount PVC type volume"),
	optional("pvc"): list_type({
		"name": string_type,
		"mountPath": string_type,
		Doc("claimName"): usage("The name of the PVC"),
		"claimName": string_type,
	}),
	Doc(optional("configMap")): usage("Mount ConfigMap type volume"),
	optional("configMap"): list_type({
		"name": string_type,
		"mountPath": string_type,
		"defaultMode": int_type.default(420),
		"cmName": string_type,
		optional("items"): list_type({
			"key": string_type,
			"path": string_type,
			"mode": int_type.default(511),
		}),
	}),
	Doc(optional("secret")): usage("Mount Secret type volume"),
	optional("secret"): list_type({
		"name": string_type,
		"mountPath": string_type,
		"defaultMode": int_type.default(420),
		"secretName": string_type,
		optional("items"): list_type({
			"key": string_type,
			"path": string_type,
			"mode": int_type.default(511),
		}),
	}),
	Doc(optional("emptyDir")): usage("Mount EmptyDir type volume"),
	optional("emptyDir"): list_type({
		"name": string_type,
		"mountPath": string_type,
		"medium": one_of("Memory").default(""),
	}),
	Doc(optional("hostPath")): usage("Mount HostPath type volume"),
	optional("hostPath"): list_type({
		"name": string_type,
		"mountPath": string_type,
		"path": string_type,
	}),
}).optional(),
		"volumes": param_of(list_type({
	"name": string_type,
	"mountPath": string_type,
	Doc("type"): usage("Specify volume type, options: \"pvc\",\"configMap\",\"secret\",\"emptyDir\", default to emptyDir"),
	"type": one_of("pvc", "configMap", "secret").default("emptyDir"),
	If(eq(type, "pvc")): {
		"claimName": string_type,
	},
	If(eq(type, "configMap")): {
		"defaultMode": int_type.default(420),
		"cmName": string_type,
		optional("items"): list_type({
			"key": string_type,
			"path": string_type,
			"mode": int_type.default(511),
		}),
	},
	If(eq(type, "secret")): {
		"defaultMode": int_type.default(420),
		"secretName": string_type,
		optional("items"): list_type({
			"key": string_type,
			"path": string_type,
			"mode": int_type.default(511),
		}),
	},
	If(eq(type, "emptyDir")): {
		"medium": one_of("Memory").default(""),
	},
})).describe("Deprecated field, use volumeMounts instead.").optional(),
		"livenessProbe": param_of(healthProbe).describe("Instructions for assessing whether the container is alive.").optional(),
		"readinessProbe": param_of(healthProbe).describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
	}),
	status={
		Let("out"): ctx.output,
		Let("ready"): or_else(out.status.readyReplicas, 0),
		Let("updated"): or_else(out.status.updatedReplicas, 0),
		Let("replicas"): or_else(out.status.replicas, 0),
		Let("observed"): or_else(out.status.observedGeneration, 0),
		"healthy": and_(and_(and_(eq(out.spec.replicas, ready), eq(out.spec.replicas, updated)), eq(out.spec.replicas, replicas)), ge(observed, out.metadata.generation)),
		"message": fmt("Ready:{}/{}", ready, out.spec.replicas),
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
									"volumeMounts": [
										each(For("v", p.volumes), {
											"mountPath": v.mountPath,
											"name": v.name,
										}),
									],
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
							"volumes": [
								each(For("v", p.volumes), {
									"name": v.name,
									If(eq(v.type, "pvc")): {
										"persistentVolumeClaim": {
											"claimName": v.claimName,
										},
									},
									If(eq(v.type, "configMap")): {
										"configMap": {
											"defaultMode": v.defaultMode,
											"name": v.cmName,
											If(v.items.is_set()): {
												"items": v.items,
											},
										},
									},
									If(eq(v.type, "secret")): {
										"secret": {
											"defaultMode": v.defaultMode,
											"secretName": v.secretName,
											If(v.items.is_set()): {
												"items": v.items,
											},
										},
									},
									If(eq(v.type, "emptyDir")): {
										"emptyDir": {
											"medium": v.medium,
										},
									},
								}),
							],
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
