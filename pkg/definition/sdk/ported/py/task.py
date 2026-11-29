"""task, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import enum, fmt, integer, list_of, string
from vela_definitions.define import (If, LABEL_APP_COMPONENT, LABEL_APP_NAME, Let, context, decl, def_, eq, int_type,
                                     list_for, list_type, local, map_type, marked, one_of, optional, or_else, param_of,
                                     param_refs, spread, string_type)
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

print(define_component(
	"task",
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
	"name": marked(string_type).usage("Environment variable name"),
	optional("value"): marked(string_type).usage("The value of the environment variable"),
	optional("valueFrom"): marked({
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
								**spread(p.labels),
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
									"volumeMounts": list_for(p.volumes, lambda volume: {
											"mountPath": volume.mountPath,
											"name": volume.name,
										}),
								},
							},
						],
						If(p.volumes.is_set()): {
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
						If(p.imagePullSecrets.is_set()): {
							"imagePullSecrets": list_for(p.imagePullSecrets, lambda imagePullSecret: {
									"name": imagePullSecret,
								}),
						},
					},
				},
			},
		}),
	},
))
