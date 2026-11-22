// task, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, embed, eq, fmt, For, If, intType, labelAppComponent, labelAppName, Let, listType, local, mapType, ne, not, oneOf, optional, or, orElse, paramOf, paramRefs, rawParam, stringType, t, usage } from "../../ts/typed";
import { defineComponent } from "../../ts/roles";
import { job } from "../../ts/kinds";

const p = paramRefs();
const ctx = context();
const healthProbe = def("HealthProbe");
const active = local("active");
const failed = local("failed");
const st = local("st");
const succeeded = local("succeeded");
const type = local("type");
const v = local("v");

console.log(defineComponent({
	name: "task",
	helpers: {
		[healthProbe]: {
			[Doc(optional("exec"))]: usage("Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute."),
			[optional("exec")]: {
				[Doc("command")]: usage("A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures."),
				command: listType(stringType),
			},
			[Doc(optional("httpGet"))]: usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
			[optional("httpGet")]: {
				[Doc("path")]: usage("The endpoint, relative to the port, to which the HTTP GET request should be directed."),
				path: stringType,
				[Doc("port")]: usage("The TCP socket within the container to which the HTTP GET request should be directed."),
				port: intType,
				[optional("httpHeaders")]: listType({
					name: stringType,
					value: stringType,
				}),
			},
			[Doc(optional("tcpSocket"))]: usage("Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute."),
			[optional("tcpSocket")]: {
				[Doc("port")]: usage("The TCP socket within the container that should be probed to assess container health."),
				port: intType,
			},
			[Doc("initialDelaySeconds")]: usage("Number of seconds after the container is started before the first probe is initiated."),
			initialDelaySeconds: intType.default(0),
			[Doc("periodSeconds")]: usage("How often, in seconds, to execute the probe."),
			periodSeconds: intType.default(10),
			[Doc("timeoutSeconds")]: usage("Number of seconds after which the probe times out."),
			timeoutSeconds: intType.default(1),
			[Doc("successThreshold")]: usage("Minimum consecutive successes for the probe to be considered successful after having failed."),
			successThreshold: intType.default(1),
			[Doc("failureThreshold")]: usage("Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe)."),
			failureThreshold: intType.default(3),
		},
	},
	description: "Describes jobs that run code or a script to completion.",
	params: decl({
		"labels": paramOf(mapType(stringType)).describe("Specify the labels in the workload").optional(),
		"annotations": paramOf(mapType(stringType)).describe("Specify the annotations in the workload").optional(),
		"count": t.int().describe("Specify number of tasks to run in parallel").default(1).short("c"),
		"image": t.string().describe("Which image would you like to use for your service").short("i"),
		"imagePullPolicy": t.enum("Always", "Never", "IfNotPresent").describe("Specify image pull policy for your service").optional(),
		"imagePullSecrets": t.list(t.string()).describe("Specify image pull secrets for your service").optional(),
		"restart": t.string().describe("Define the job restart policy, the value can only be Never or OnFailure. By default, it's Never.").default("Never"),
		"cmd": t.list(t.string()).describe("Commands to run in the container").optional(),
		"env": paramOf(listType({
	[Doc("name")]: usage("Environment variable name"),
	name: stringType,
	[Doc(optional("value"))]: usage("The value of the environment variable"),
	[optional("value")]: stringType,
	[Doc(optional("valueFrom"))]: usage("Specifies a source the value of this var should come from"),
	[optional("valueFrom")]: {
		[Doc(optional("secretKeyRef"))]: usage("Selects a key of a secret in the pod's namespace"),
		[optional("secretKeyRef")]: {
			[Doc("name")]: usage("The name of the secret in the pod's namespace to select from"),
			name: stringType,
			[Doc("key")]: usage("The key of the secret to select from. Must be a valid secret key"),
			key: stringType,
		},
		[Doc(optional("configMapKeyRef"))]: usage("Selects a key of a config map in the pod's namespace"),
		[optional("configMapKeyRef")]: {
			[Doc("name")]: usage("The name of the config map in the pod's namespace to select from"),
			name: stringType,
			[Doc("key")]: usage("The key of the config map to select from. Must be a valid secret key"),
			key: stringType,
		},
	},
})).describe("Define arguments by using environment variables").optional(),
		"cpu": t.string().describe("Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)").optional(),
		"memory": t.string().describe("Specifies the attributes of the memory resource required for the container.").optional(),
		"volumes": paramOf(listType({
	name: stringType,
	mountPath: stringType,
	[Doc("type")]: usage("Specify volume type, options: \"pvc\",\"configMap\",\"secret\",\"emptyDir\", default to emptyDir"),
	type: oneOf("pvc", "configMap", "secret").default("emptyDir"),
	[If(eq(type, "pvc"))]: {
		claimName: stringType,
	},
	[If(eq(type, "configMap"))]: {
		defaultMode: intType.default(420),
		cmName: stringType,
		[optional("items")]: listType({
			key: stringType,
			path: stringType,
			mode: intType.default(511),
		}),
	},
	[If(eq(type, "secret"))]: {
		defaultMode: intType.default(420),
		secretName: stringType,
		[optional("items")]: listType({
			key: stringType,
			path: stringType,
			mode: intType.default(511),
		}),
	},
	[If(eq(type, "emptyDir"))]: {
		medium: oneOf("Memory").default(""),
	},
})).describe("Declare volumes and volumeMounts").optional(),
		"livenessProbe": paramOf(healthProbe).describe("Instructions for assessing whether the container is alive.").optional(),
		"readinessProbe": paramOf(healthProbe).describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
	}),
	// Healthy once every parallel pod has succeeded.
	status: {
		[Let("st")]: ctx.output.status,
		[Let("active")]: orElse(st.active, 0),
		[Let("failed")]: orElse(st.failed, 0),
		[Let("succeeded")]: orElse(st.succeeded, 0),
		healthy: eq(succeeded, ctx.output.spec.parallelism),
		message: fmt`Active/Failed/Succeeded:${active}/${failed}/${succeeded}`,
	},
	workload: {
		definition: job({}),
		type: "jobs.batch",
		resource: job({
			metadata: {
				name: fmt`${ctx.appName}-${ctx.name}`,
			},
			spec: {
				parallelism: p.count,
				completions: p.count,
				template: {
					metadata: {
						labels: {
							[If(p.labels.isSet())]: {
								[embed()]: p.labels,
							},
							[labelAppName]: ctx.appName,
							[labelAppComponent]: ctx.name,
						},
						[If(p.annotations.isSet())]: {
							annotations: p.annotations,
						},
					},
					spec: {
						restartPolicy: p.restart,
						containers: [
							{
								name: ctx.name,
								image: p.image,
								[If(p.imagePullPolicy.isSet())]: {
									imagePullPolicy: p.imagePullPolicy,
								},
								[If(p.cmd.isSet())]: {
									command: p.cmd,
								},
								[If(p.env.isSet())]: {
									env: p.env,
								},
								[If(p.cpu.isSet())]: {
									resources: {
										limits: {
											cpu: p.cpu,
										},
										requests: {
											cpu: p.cpu,
										},
									},
								},
								[If(p.memory.isSet())]: {
									resources: {
										limits: {
											memory: p.memory,
										},
										requests: {
											memory: p.memory,
										},
									},
								},
								[If(p.livenessProbe.isSet())]: {
									livenessProbe: p.livenessProbe,
								},
								[If(p.readinessProbe.isSet())]: {
									readinessProbe: p.readinessProbe,
								},
								[If(p.volumes.isSet())]: {
									volumeMounts: [
										each(For("v", p.volumes), {
											mountPath: v.mountPath,
											name: v.name,
										}),
									],
								},
							},
						],
						[If(p.volumes.isSet())]: {
							volumes: [
								each(For("v", p.volumes), {
									name: v.name,
									[If(eq(v.type, "pvc"))]: {
										persistentVolumeClaim: {
											claimName: v.claimName,
										},
									},
									[If(eq(v.type, "configMap"))]: {
										configMap: {
											defaultMode: v.defaultMode,
											name: v.cmName,
											[If(v.items.isSet())]: {
												items: v.items,
											},
										},
									},
									[If(eq(v.type, "secret"))]: {
										secret: {
											defaultMode: v.defaultMode,
											secretName: v.secretName,
											[If(v.items.isSet())]: {
												items: v.items,
											},
										},
									},
									[If(eq(v.type, "emptyDir"))]: {
										emptyDir: {
											medium: v.medium,
										},
									},
								}),
							],
						},
						[If(p.imagePullSecrets.isSet())]: {
							imagePullSecrets: [
								each(For("v", p.imagePullSecrets), {
									name: v,
								}),
							],
						},
					},
				},
			},
		}),
	},
}));
