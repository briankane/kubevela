// worker, generated from its CUE by structured.GenerateSDK.
import { and, context, decl, def, eq, fmt, ge, hidden, If, intType, labelAppComponent, labelAppName, Let, listFor, listForKV, listType, local, lt, marked, objForKV, oneOf, onlyIf, optional, orElse, paramOf, paramRefs, spread, stringType, t } from "../../ts/typed";
import { defineComponent } from "../../ts/roles";
import { deployment } from "../../ts/kinds";

const p = paramRefs();
const ctx = context();
const healthProbe = def("HealthProbe");
const ignore = hidden("ignore");
const deDupVolumesArray = local("deDupVolumesArray");
const mountsArray = local("mountsArray");
const observed = local("observed");
const out = local("out");
const ready = local("ready");
const replicas = local("replicas");
const type = local("type");
const updated = local("updated");
const volumesList = local("volumesList");

console.log(defineComponent({
	name: "worker",
	helpers: {
		[healthProbe]: {
			[optional("exec")]: marked({
				command: marked(listType(stringType)).usage("A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures."),
			}).usage("Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute."),
			[optional("httpGet")]: marked({
				path: marked(stringType).usage("The endpoint, relative to the port, to which the HTTP GET request should be directed."),
				port: marked(intType).usage("The TCP socket within the container to which the HTTP GET request should be directed."),
				[optional("httpHeaders")]: listType({
					name: stringType,
					value: stringType,
				}),
			}).usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
			[optional("tcpSocket")]: marked({
				port: marked(intType).usage("The TCP socket within the container that should be probed to assess container health."),
			}).usage("Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute."),
			initialDelaySeconds: marked(intType.default(0)).usage("Number of seconds after the container is started before the first probe is initiated."),
			periodSeconds: marked(intType.default(10)).usage("How often, in seconds, to execute the probe."),
			timeoutSeconds: marked(intType.default(1)).usage("Number of seconds after which the probe times out."),
			successThreshold: marked(intType.default(1)).usage("Minimum consecutive successes for the probe to be considered successful after having failed."),
			failureThreshold: marked(intType.default(3)).usage("Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe)."),
		},
	},
	more: {
		[Let("mountsArray")]: [
			onlyIf(and(p.volumeMounts.isSet(), p.volumeMounts.pvc.isSet()), listFor(p.volumeMounts.pvc, (pvc2) => ({
					mountPath: pvc2.mountPath,
					[If(pvc2.subPath.isSet())]: {
						subPath: pvc2.subPath,
					},
					name: pvc2.name,
				}))),
			onlyIf(and(p.volumeMounts.isSet(), p.volumeMounts.configMap.isSet()), listFor(p.volumeMounts.configMap, (configMap2) => ({
					mountPath: configMap2.mountPath,
					[If(configMap2.subPath.isSet())]: {
						subPath: configMap2.subPath,
					},
					name: configMap2.name,
				}))),
			onlyIf(and(p.volumeMounts.isSet(), p.volumeMounts.secret.isSet()), listFor(p.volumeMounts.secret, (secret2) => ({
					mountPath: secret2.mountPath,
					[If(secret2.subPath.isSet())]: {
						subPath: secret2.subPath,
					},
					name: secret2.name,
				}))),
			onlyIf(and(p.volumeMounts.isSet(), p.volumeMounts.emptyDir.isSet()), listFor(p.volumeMounts.emptyDir, (emptyDir2) => ({
					mountPath: emptyDir2.mountPath,
					[If(emptyDir2.subPath.isSet())]: {
						subPath: emptyDir2.subPath,
					},
					name: emptyDir2.name,
				}))),
			onlyIf(and(p.volumeMounts.isSet(), p.volumeMounts.hostPath.isSet()), listFor(p.volumeMounts.hostPath, (hostPath2) => ({
					mountPath: hostPath2.mountPath,
					[If(hostPath2.subPath.isSet())]: {
						subPath: hostPath2.subPath,
					},
					name: hostPath2.name,
				}))),
		],
		[Let("volumesList")]: [
			onlyIf(and(p.volumeMounts.isSet(), p.volumeMounts.pvc.isSet()), listFor(p.volumeMounts.pvc, (pvc2) => ({
					name: pvc2.name,
					persistentVolumeClaim: {
						claimName: pvc2.claimName,
					},
				}))),
			onlyIf(and(p.volumeMounts.isSet(), p.volumeMounts.configMap.isSet()), listFor(p.volumeMounts.configMap, (configMap2) => ({
					name: configMap2.name,
					configMap: {
						defaultMode: configMap2.defaultMode,
						name: configMap2.cmName,
						[If(configMap2.items.isSet())]: {
							items: configMap2.items,
						},
					},
				}))),
			onlyIf(and(p.volumeMounts.isSet(), p.volumeMounts.secret.isSet()), listFor(p.volumeMounts.secret, (secret2) => ({
					name: secret2.name,
					secret: {
						defaultMode: secret2.defaultMode,
						secretName: secret2.secretName,
						[If(secret2.items.isSet())]: {
							items: secret2.items,
						},
					},
				}))),
			onlyIf(and(p.volumeMounts.isSet(), p.volumeMounts.emptyDir.isSet()), listFor(p.volumeMounts.emptyDir, (emptyDir2) => ({
					name: emptyDir2.name,
					emptyDir: {
						medium: emptyDir2.medium,
					},
				}))),
			onlyIf(and(p.volumeMounts.isSet(), p.volumeMounts.hostPath.isSet()), listFor(p.volumeMounts.hostPath, (hostPath2) => ({
					name: hostPath2.name,
					hostPath: {
						path: hostPath2.path,
					},
				}))),
		],
		[Let("deDupVolumesArray")]: listFor(listForKV(volumesList, (key_, volumesList2) => ({
				...spread(objForKV(volumesList, (key2, volumesList3) => onlyIf(and(lt(key2, key_), eq(volumesList2.name, volumesList3.name)), {
						[ignore]: true,
					}))),
				...spread(volumesList2),
			})), (item) => onlyIf(item._ignore.isUnset(), item)),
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
	name: marked(stringType).usage("Environment variable name"),
	[optional("value")]: marked(stringType).usage("The value of the environment variable"),
	[optional("valueFrom")]: marked({
		[optional("fieldRef")]: marked({
			fieldPath: marked(stringType).usage("Path of the field to select, such as metadata.namespace"),
			[optional("apiVersion")]: marked(stringType).usage("Version of the schema the fieldPath is written in, v1 by default"),
		}).usage("Selects a field of the pod, such as metadata.name or status.podIP"),
		[optional("resourceFieldRef")]: marked({
			resource: marked(stringType).usage("The resource to select, such as limits.cpu or requests.memory"),
			[optional("containerName")]: marked(stringType).usage("Container to read the resource from, this container by default"),
			[optional("divisor")]: marked(oneOf(stringType, intType)).usage("Unit the value is expressed in, such as 1Mi, 1 by default"),
		}).usage("Selects a resource limit or request of a container, such as limits.memory"),
		[optional("secretKeyRef")]: marked({
			name: marked(stringType).usage("The name of the secret in the pod's namespace to select from"),
			key: marked(stringType).usage("The key of the secret to select from. Must be a valid secret key"),
		}).usage("Selects a key of a secret in the pod's namespace"),
		[optional("configMapKeyRef")]: marked({
			name: marked(stringType).usage("The name of the config map in the pod's namespace to select from"),
			key: marked(stringType).usage("The key of the config map to select from. Must be a valid secret key"),
		}).usage("Selects a key of a config map in the pod's namespace"),
	}).usage("Specifies a source the value of this var should come from"),
})).describe("Define arguments by using environment variables").optional(),
		"cpu": t.string().describe("Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)").optional(),
		"memory": t.string().describe("Specifies the attributes of the memory resource required for the container.").optional(),
		"volumeMounts": paramOf({
	[optional("pvc")]: marked(listType({
		name: stringType,
		mountPath: stringType,
		claimName: marked(stringType).usage("The name of the PVC"),
	})).usage("Mount PVC type volume"),
	[optional("configMap")]: marked(listType({
		name: stringType,
		mountPath: stringType,
		defaultMode: intType.default(420),
		cmName: stringType,
		[optional("items")]: listType({
			key: stringType,
			path: stringType,
			mode: intType.default(511),
		}),
	})).usage("Mount ConfigMap type volume"),
	[optional("secret")]: marked(listType({
		name: stringType,
		mountPath: stringType,
		defaultMode: intType.default(420),
		secretName: stringType,
		[optional("items")]: listType({
			key: stringType,
			path: stringType,
			mode: intType.default(511),
		}),
	})).usage("Mount Secret type volume"),
	[optional("emptyDir")]: marked(listType({
		name: stringType,
		mountPath: stringType,
		medium: oneOf("Memory").default(""),
	})).usage("Mount EmptyDir type volume"),
	[optional("hostPath")]: marked(listType({
		name: stringType,
		mountPath: stringType,
		path: stringType,
	})).usage("Mount HostPath type volume"),
}).optional(),
		"volumes": paramOf(listType({
	name: stringType,
	mountPath: stringType,
	type: marked(oneOf("pvc", "configMap", "secret").default("emptyDir")).usage("Specify volume type, options: \"pvc\",\"configMap\",\"secret\",\"emptyDir\", default to emptyDir"),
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
								[If(and(p.volumes.isSet(), p.volumeMounts.isUnset()))]: {
									volumeMounts: listFor(p.volumes, (volume) => ({
											mountPath: volume.mountPath,
											name: volume.name,
										})),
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
							imagePullSecrets: listFor(p.imagePullSecrets, (imagePullSecret) => ({
									name: imagePullSecret,
								})),
						},
						[If(and(p.volumes.isSet(), p.volumeMounts.isUnset()))]: {
							volumes: listFor(p.volumes, (volume) => ({
									name: volume.name,
									[If(eq(volume.type, "pvc"))]: {
										persistentVolumeClaim: {
											claimName: volume.claimName,
										},
									},
									[If(eq(volume.type, "configMap"))]: {
										configMap: {
											defaultMode: volume.defaultMode,
											name: volume.cmName,
											[If(volume.items.isSet())]: {
												items: volume.items,
											},
										},
									},
									[If(eq(volume.type, "secret"))]: {
										secret: {
											defaultMode: volume.defaultMode,
											secretName: volume.secretName,
											[If(volume.items.isSet())]: {
												items: volume.items,
											},
										},
									},
									[If(eq(volume.type, "emptyDir"))]: {
										emptyDir: {
											medium: volume.medium,
										},
									},
								})),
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
