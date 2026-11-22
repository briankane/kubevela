// worker, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, fmt, For, ge, If, intType, labelAppComponent, labelAppName, Let, listType, local, ne, not, oneOf, optional, or, orElse, paramOf, paramRefs, rawParam, stringType, t, usage } from "../../ts/typed";
import { defineComponent } from "../../ts/roles";
import { deployment } from "../../ts/kinds";

const p = paramRefs();
const ctx = context();
const healthProbe = def("HealthProbe");
const deDupVolumesArray = local("deDupVolumesArray");
const mountsArray = local("mountsArray");
const observed = local("observed");
const out = local("out");
const ready = local("ready");
const replicas = local("replicas");
const type = local("type");
const updated = local("updated");
const v = local("v");

console.log(defineComponent({
	name: "worker",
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
	more: {
		[Let("mountsArray")]: [
			each(Clause("if params.volumeMounts.value != _|_ \u0026\u0026 params.volumeMounts.value.pvc != _|_ for v in params.volumeMounts.value.pvc"), {
				mountPath: v.mountPath,
				[If(v.subPath.isSet())]: {
					subPath: v.subPath,
				},
				name: v.name,
			}),
			each(Clause("if params.volumeMounts.value != _|_ \u0026\u0026 params.volumeMounts.value.configMap != _|_ for v in params.volumeMounts.value.configMap"), {
				mountPath: v.mountPath,
				[If(v.subPath.isSet())]: {
					subPath: v.subPath,
				},
				name: v.name,
			}),
			each(Clause("if params.volumeMounts.value != _|_ \u0026\u0026 params.volumeMounts.value.secret != _|_ for v in params.volumeMounts.value.secret"), {
				mountPath: v.mountPath,
				[If(v.subPath.isSet())]: {
					subPath: v.subPath,
				},
				name: v.name,
			}),
			each(Clause("if params.volumeMounts.value != _|_ \u0026\u0026 params.volumeMounts.value.emptyDir != _|_ for v in params.volumeMounts.value.emptyDir"), {
				mountPath: v.mountPath,
				[If(v.subPath.isSet())]: {
					subPath: v.subPath,
				},
				name: v.name,
			}),
			each(Clause("if params.volumeMounts.value != _|_ \u0026\u0026 params.volumeMounts.value.hostPath != _|_ for v in params.volumeMounts.value.hostPath"), {
				mountPath: v.mountPath,
				[If(v.subPath.isSet())]: {
					subPath: v.subPath,
				},
				name: v.name,
			}),
		],
		[Let("volumesList")]: [
			each(Clause("if params.volumeMounts.value != _|_ \u0026\u0026 params.volumeMounts.value.pvc != _|_ for v in params.volumeMounts.value.pvc"), {
				name: v.name,
				persistentVolumeClaim: {
					claimName: v.claimName,
				},
			}),
			each(Clause("if params.volumeMounts.value != _|_ \u0026\u0026 params.volumeMounts.value.configMap != _|_ for v in params.volumeMounts.value.configMap"), {
				name: v.name,
				configMap: {
					defaultMode: v.defaultMode,
					name: v.cmName,
					[If(v.items.isSet())]: {
						items: v.items,
					},
				},
			}),
			each(Clause("if params.volumeMounts.value != _|_ \u0026\u0026 params.volumeMounts.value.secret != _|_ for v in params.volumeMounts.value.secret"), {
				name: v.name,
				secret: {
					defaultMode: v.defaultMode,
					secretName: v.secretName,
					[If(v.items.isSet())]: {
						items: v.items,
					},
				},
			}),
			each(Clause("if params.volumeMounts.value != _|_ \u0026\u0026 params.volumeMounts.value.emptyDir != _|_ for v in params.volumeMounts.value.emptyDir"), {
				name: v.name,
				emptyDir: {
					medium: v.medium,
				},
			}),
			each(Clause("if params.volumeMounts.value != _|_ \u0026\u0026 params.volumeMounts.value.hostPath != _|_ for v in params.volumeMounts.value.hostPath"), {
				name: v.name,
				hostPath: {
					path: v.path,
				},
			}),
		],
		[Let("deDupVolumesArray")]: cue(String.raw`[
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
]`),
	},
	description: "Describes long-running, scalable, containerized services that running at backend. They do NOT have network endpoint to receive external network traffic.",
	labels: {
		"ui-hidden": "true",
	},
	params: decl({
		"image": t.string().describe("Which image would you like to use for your service").short("i"),
		"imagePullPolicy": t.string().describe("Specify image pull policy for your service").optional(),
		"imagePullSecrets": t.list(t.string()).describe("Specify image pull secrets for your service").optional(),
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
		"volumeMounts": paramOf({
	[Doc(optional("pvc"))]: usage("Mount PVC type volume"),
	[optional("pvc")]: listType({
		name: stringType,
		mountPath: stringType,
		[Doc("claimName")]: usage("The name of the PVC"),
		claimName: stringType,
	}),
	[Doc(optional("configMap"))]: usage("Mount ConfigMap type volume"),
	[optional("configMap")]: listType({
		name: stringType,
		mountPath: stringType,
		defaultMode: intType.default(420),
		cmName: stringType,
		[optional("items")]: listType({
			key: stringType,
			path: stringType,
			mode: intType.default(511),
		}),
	}),
	[Doc(optional("secret"))]: usage("Mount Secret type volume"),
	[optional("secret")]: listType({
		name: stringType,
		mountPath: stringType,
		defaultMode: intType.default(420),
		secretName: stringType,
		[optional("items")]: listType({
			key: stringType,
			path: stringType,
			mode: intType.default(511),
		}),
	}),
	[Doc(optional("emptyDir"))]: usage("Mount EmptyDir type volume"),
	[optional("emptyDir")]: listType({
		name: stringType,
		mountPath: stringType,
		medium: oneOf("Memory").default(""),
	}),
	[Doc(optional("hostPath"))]: usage("Mount HostPath type volume"),
	[optional("hostPath")]: listType({
		name: stringType,
		mountPath: stringType,
		path: stringType,
	}),
}).optional(),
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
})).describe("Deprecated field, use volumeMounts instead.").optional(),
		"livenessProbe": paramOf(healthProbe).describe("Instructions for assessing whether the container is alive.").optional(),
		"readinessProbe": paramOf(healthProbe).describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
	}),
	status: {
		[Let("out")]: ctx.output,
		[Let("ready")]: orElse(out.status.readyReplicas, 0),
		[Let("updated")]: orElse(out.status.updatedReplicas, 0),
		[Let("replicas")]: orElse(out.status.replicas, 0),
		[Let("observed")]: orElse(out.status.observedGeneration, 0),
		healthy: and(and(and(eq(out.spec.replicas, ready), eq(out.spec.replicas, updated)), eq(out.spec.replicas, replicas)), ge(observed, out.metadata.generation)),
		message: fmt`Ready:${ready}/${out.spec.replicas}`,
	},
	workload: {
		type: "deployments.apps",
		resource: deployment({
			spec: {
				selector: {
					matchLabels: {
						[labelAppComponent]: ctx.name,
					},
				},
				template: {
					metadata: {
						labels: {
							[labelAppName]: ctx.appName,
							[labelAppComponent]: ctx.name,
						},
					},
					spec: {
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
								[If(and(p.volumes.isSet(), not(p.volumeMounts.isSet())))]: {
									volumeMounts: [
										each(For("v", p.volumes), {
											mountPath: v.mountPath,
											name: v.name,
										}),
									],
								},
								[If(p.volumeMounts.isSet())]: {
									volumeMounts: mountsArray,
								},
								[If(p.livenessProbe.isSet())]: {
									livenessProbe: p.livenessProbe,
								},
								[If(p.readinessProbe.isSet())]: {
									readinessProbe: p.readinessProbe,
								},
							},
						],
						[If(p.imagePullSecrets.isSet())]: {
							imagePullSecrets: [
								each(For("v", p.imagePullSecrets), {
									name: v,
								}),
							],
						},
						[If(and(p.volumes.isSet(), not(p.volumeMounts.isSet())))]: {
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
						[If(p.volumeMounts.isSet())]: {
							volumes: deDupVolumesArray,
						},
					},
				},
			},
		}),
	},
}));
