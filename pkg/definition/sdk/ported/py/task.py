"""task, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, LABEL_APP_COMPONENT, LABEL_APP_NAME, Let, NULL, all_of, and_,
                                     call, context, cue, decl, def_, each, embed, eq, int_type, list_type, local,
                                     map_type, ne, not_, one_of, optional, or_, or_else, param_of, param_refs,
                                     raw_param, string_type, usage)
from vela_definitions.roles import define_component
from vela_definitions.kinds import job

p = param_refs()
ctx = context()
healthProbe = def_("HealthProbe")
active = local("active")
failed = local("failed")
st = local("st")
succeeded = local("succeeded")
type = local("type")
v = local("v")

print(define_component(
	"task",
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
	description="Describes jobs that run code or a script to completion.",
	params=decl({
		"labels": param_of(map_type(string_type)).describe("Specify the labels in the workload").optional(),
		"annotations": param_of(map_type(string_type)).describe("Specify the annotations in the workload").optional(),
		"count": integer().describe("Specify number of tasks to run in parallel").default(1).short("c"),
		"image": string().describe("Which image would you like to use for your service").short("i"),
		"imagePullPolicy": enum("Always", "Never", "IfNotPresent").describe("Specify image pull policy for your service").optional(),
		"imagePullSecrets": list_of(string()).describe("Specify image pull secrets for your service").optional(),
		"restart": string().describe("Define the job restart policy, the value can only be Never or OnFailure. By default, it's Never.").default("Never"),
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
})).describe("Declare volumes and volumeMounts").optional(),
		"livenessProbe": param_of(healthProbe).describe("Instructions for assessing whether the container is alive.").optional(),
		"readinessProbe": param_of(healthProbe).describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
	}),
	# Healthy once every parallel pod has succeeded.
	status={
		Let("st"): ctx.output.status,
		Let("active"): or_else(st.active, 0),
		Let("failed"): or_else(st.failed, 0),
		Let("succeeded"): or_else(st.succeeded, 0),
		"healthy": eq(succeeded, ctx.output.spec.parallelism),
		"message": fmt("Active/Failed/Succeeded:{}/{}/{}", active, failed, succeeded),
	},
	workload={
		"definition": job({}),
		"type": "jobs.batch",
		"resource": job({
			"metadata": {
				"name": fmt("{}-{}", ctx.appName, ctx.name),
			},
			"spec": {
				"parallelism": p.count,
				"completions": p.count,
				"template": {
					"metadata": {
						"labels": {
							If(p.labels.is_set()): {
								embed(): p.labels,
							},
							LABEL_APP_NAME: ctx.appName,
							LABEL_APP_COMPONENT: ctx.name,
						},
						If(p.annotations.is_set()): {
							"annotations": p.annotations,
						},
					},
					"spec": {
						"restartPolicy": p.restart,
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
								If(p.livenessProbe.is_set()): {
									"livenessProbe": p.livenessProbe,
								},
								If(p.readinessProbe.is_set()): {
									"readinessProbe": p.readinessProbe,
								},
								If(p.volumes.is_set()): {
									"volumeMounts": [
										each(For("v", p.volumes), {
											"mountPath": v.mountPath,
											"name": v.name,
										}),
									],
								},
							},
						],
						If(p.volumes.is_set()): {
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
						If(p.imagePullSecrets.is_set()): {
							"imagePullSecrets": [
								each(For("v", p.imagePullSecrets), {
									"name": v,
								}),
							],
						},
					},
				},
			},
		}),
	},
))
