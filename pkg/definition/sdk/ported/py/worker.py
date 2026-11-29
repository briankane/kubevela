"""worker, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt, list_of, string
from vela_definitions.define import (If, LABEL_APP_COMPONENT, LABEL_APP_NAME, Let, and_, context, decl, def_, eq, ge,
                                     hidden, int_type, list_for, list_for_kv, list_type, local, lt, marked, obj_for_kv,
                                     one_of, only_if, optional, or_else, param_of, param_refs, spread, string_type)
from vela_definitions.roles import define_component
from vela_definitions.kinds import deployment

p = param_refs()
ctx = context()
healthProbe = def_("HealthProbe")
ignore = hidden("ignore")
deDupVolumesArray = local("deDupVolumesArray")
mountsArray = local("mountsArray")
observed = local("observed")
out = local("out")
ready = local("ready")
replicas = local("replicas")
type = local("type")
updated = local("updated")
volumesList = local("volumesList")

print(define_component(
	"worker",
	helpers={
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
	more={
		Let("mountsArray"): [
			only_if(and_(p.volumeMounts.is_set(), p.volumeMounts.pvc.is_set()), list_for(p.volumeMounts.pvc, lambda pvc2: {
					"mountPath": pvc2.mountPath,
					If(pvc2.subPath.is_set()): {
						"subPath": pvc2.subPath,
					},
					"name": pvc2.name,
				})),
			only_if(and_(p.volumeMounts.is_set(), p.volumeMounts.configMap.is_set()), list_for(p.volumeMounts.configMap, lambda configMap2: {
					"mountPath": configMap2.mountPath,
					If(configMap2.subPath.is_set()): {
						"subPath": configMap2.subPath,
					},
					"name": configMap2.name,
				})),
			only_if(and_(p.volumeMounts.is_set(), p.volumeMounts.secret.is_set()), list_for(p.volumeMounts.secret, lambda secret2: {
					"mountPath": secret2.mountPath,
					If(secret2.subPath.is_set()): {
						"subPath": secret2.subPath,
					},
					"name": secret2.name,
				})),
			only_if(and_(p.volumeMounts.is_set(), p.volumeMounts.emptyDir.is_set()), list_for(p.volumeMounts.emptyDir, lambda emptyDir2: {
					"mountPath": emptyDir2.mountPath,
					If(emptyDir2.subPath.is_set()): {
						"subPath": emptyDir2.subPath,
					},
					"name": emptyDir2.name,
				})),
			only_if(and_(p.volumeMounts.is_set(), p.volumeMounts.hostPath.is_set()), list_for(p.volumeMounts.hostPath, lambda hostPath2: {
					"mountPath": hostPath2.mountPath,
					If(hostPath2.subPath.is_set()): {
						"subPath": hostPath2.subPath,
					},
					"name": hostPath2.name,
				})),
		],
		Let("volumesList"): [
			only_if(and_(p.volumeMounts.is_set(), p.volumeMounts.pvc.is_set()), list_for(p.volumeMounts.pvc, lambda pvc2: {
					"name": pvc2.name,
					"persistentVolumeClaim": {
						"claimName": pvc2.claimName,
					},
				})),
			only_if(and_(p.volumeMounts.is_set(), p.volumeMounts.configMap.is_set()), list_for(p.volumeMounts.configMap, lambda configMap2: {
					"name": configMap2.name,
					"configMap": {
						"defaultMode": configMap2.defaultMode,
						"name": configMap2.cmName,
						If(configMap2.items.is_set()): {
							"items": configMap2.items,
						},
					},
				})),
			only_if(and_(p.volumeMounts.is_set(), p.volumeMounts.secret.is_set()), list_for(p.volumeMounts.secret, lambda secret2: {
					"name": secret2.name,
					"secret": {
						"defaultMode": secret2.defaultMode,
						"secretName": secret2.secretName,
						If(secret2.items.is_set()): {
							"items": secret2.items,
						},
					},
				})),
			only_if(and_(p.volumeMounts.is_set(), p.volumeMounts.emptyDir.is_set()), list_for(p.volumeMounts.emptyDir, lambda emptyDir2: {
					"name": emptyDir2.name,
					"emptyDir": {
						"medium": emptyDir2.medium,
					},
				})),
			only_if(and_(p.volumeMounts.is_set(), p.volumeMounts.hostPath.is_set()), list_for(p.volumeMounts.hostPath, lambda hostPath2: {
					"name": hostPath2.name,
					"hostPath": {
						"path": hostPath2.path,
					},
				})),
		],
		Let("deDupVolumesArray"): list_for(list_for_kv(volumesList, lambda key_, volumesList2: {
				**spread(obj_for_kv(volumesList, lambda key2, volumesList3: only_if(and_(lt(key2, key_), eq(volumesList2.name, volumesList3.name)), {
						ignore: True,
					}))),
				**spread(volumesList2),
			}), lambda item: only_if(item["_ignore"].is_unset(), item)),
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
	"name": marked(string_type).usage("Environment variable name"),
	optional("value"): marked(string_type).usage("The value of the environment variable"),
	optional("valueFrom"): marked({
		optional("fieldRef"): marked({
			"fieldPath": marked(string_type).usage("Path of the field to select, such as metadata.namespace"),
			optional("apiVersion"): marked(string_type).usage("Version of the schema the fieldPath is written in, v1 by default"),
		}).usage("Selects a field of the pod, such as metadata.name or status.podIP"),
		optional("resourceFieldRef"): marked({
			"resource": marked(string_type).usage("The resource to select, such as limits.cpu or requests.memory"),
			optional("containerName"): marked(string_type).usage("Container to read the resource from, this container by default"),
			optional("divisor"): marked(one_of(string_type, int_type)).usage("Unit the value is expressed in, such as 1Mi, 1 by default"),
		}).usage("Selects a resource limit or request of a container, such as limits.memory"),
		optional("secretKeyRef"): marked({
			"name": marked(string_type).usage("The name of the secret in the pod's namespace to select from"),
			"key": marked(string_type).usage("The key of the secret to select from. Must be a valid secret key"),
		}).usage("Selects a key of a secret in the pod's namespace"),
		optional("configMapKeyRef"): marked({
			"name": marked(string_type).usage("The name of the config map in the pod's namespace to select from"),
			"key": marked(string_type).usage("The key of the config map to select from. Must be a valid secret key"),
		}).usage("Selects a key of a config map in the pod's namespace"),
	}).usage("Specifies a source the value of this var should come from"),
})).describe("Define arguments by using environment variables").optional(),
		"cpu": string().describe("Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)").optional(),
		"memory": string().describe("Specifies the attributes of the memory resource required for the container.").optional(),
		"volumeMounts": param_of({
	optional("pvc"): marked(list_type({
		"name": string_type,
		"mountPath": string_type,
		"claimName": marked(string_type).usage("The name of the PVC"),
	})).usage("Mount PVC type volume"),
	optional("configMap"): marked(list_type({
		"name": string_type,
		"mountPath": string_type,
		"defaultMode": int_type.default(420),
		"cmName": string_type,
		optional("items"): list_type({
			"key": string_type,
			"path": string_type,
			"mode": int_type.default(511),
		}),
	})).usage("Mount ConfigMap type volume"),
	optional("secret"): marked(list_type({
		"name": string_type,
		"mountPath": string_type,
		"defaultMode": int_type.default(420),
		"secretName": string_type,
		optional("items"): list_type({
			"key": string_type,
			"path": string_type,
			"mode": int_type.default(511),
		}),
	})).usage("Mount Secret type volume"),
	optional("emptyDir"): marked(list_type({
		"name": string_type,
		"mountPath": string_type,
		"medium": one_of("Memory").default(""),
	})).usage("Mount EmptyDir type volume"),
	optional("hostPath"): marked(list_type({
		"name": string_type,
		"mountPath": string_type,
		"path": string_type,
	})).usage("Mount HostPath type volume"),
}).optional(),
		"volumes": param_of(list_type({
	"name": string_type,
	"mountPath": string_type,
	"type": marked(one_of("pvc", "configMap", "secret").default("emptyDir")).usage("Specify volume type, options: \"pvc\",\"configMap\",\"secret\",\"emptyDir\", default to emptyDir"),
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
								If(and_(p.volumes.is_set(), p.volumeMounts.is_unset())): {
									"volumeMounts": list_for(p.volumes, lambda volume: {
											"mountPath": volume.mountPath,
											"name": volume.name,
										}),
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
							"imagePullSecrets": list_for(p.imagePullSecrets, lambda imagePullSecret: {
									"name": imagePullSecret,
								}),
						},
						If(and_(p.volumes.is_set(), p.volumeMounts.is_unset())): {
							"volumes": list_for(p.volumes, lambda volume: {
									"name": volume.name,
									If(eq(volume.type, "pvc")): {
										"persistentVolumeClaim": {
											"claimName": volume.claimName,
										},
									},
									If(eq(volume.type, "configMap")): {
										"configMap": {
											"defaultMode": volume.defaultMode,
											"name": volume.cmName,
											If(volume.items.is_set()): {
												"items": volume.items,
											},
										},
									},
									If(eq(volume.type, "secret")): {
										"secret": {
											"defaultMode": volume.defaultMode,
											"secretName": volume.secretName,
											If(volume.items.is_set()): {
												"items": volume.items,
											},
										},
									},
									If(eq(volume.type, "emptyDir")): {
										"emptyDir": {
											"medium": volume.medium,
										},
									},
								}),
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
