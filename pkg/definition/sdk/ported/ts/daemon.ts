// daemon, generated from its CUE by structured.GenerateSDK.
import { add, and, anyType, at, boolType, componentSchema, context, decl, def, enumType, eq, fmt, ge, hidden, If, intType, key, labelAppComponent, labelAppComponentRevision, labelAppName, len, Let, listFor, listForKV, listType, local, lt, mapType, marked, ne, oneOf, onlyIf, optional, orElse, paramOf, paramRefs, paramsSchema, spread, stringType, t, thenFor } from "../../ts/typed";
import { defineComponent } from "../../ts/roles";
import { service } from "../../ts/kinds";
import { strconv } from "../../ts/stdlib";
import { k8s } from "../../ts/workload";

const p = paramRefs();
const ctx = context();
const daemonVolumeMounts = def("DaemonVolumeMounts");
const env = def("Env");
const httpGet = def("HTTPGet");
const hostAliases = def("HostAliases");
const items = def("Items");
const legacyVolumes = def("LegacyVolumes");
const podParams = def("PodParams");
const probeBase = def("ProbeBase");
const serviceParams = def("ServiceParams");
const serviceProbe = def("ServiceProbe");
const expose = def("expose");
const kind = def("kind");
const pod = hidden("Pod");
const service_ = hidden("Service");
const exposed = hidden("exposed");
const pod_ = hidden("pod");
const current = local("current");
const desired = local("desired");
const legacy = local("legacy");
const mounts = local("mounts");
const observed = local("observed");
const out = local("out");
const podVolumes = local("podVolumes");
const portList = local("portList");
const ready = local("ready");
const type = local("type");
const updated = local("updated");
const vm = local("vm");
const volumesList = local("volumesList");

console.log(defineComponent({
	name: "daemon",
	imports: ["vela/k8s"],
	helpers: {
		// _Pod is a workload whose resource carries _pod, the pod template.
		[pod]: componentSchema.with({
			params: podParams,
			[Let("vm")]: p.volumeMounts,
			[Let("mounts")]: listFor([
				"pvc",
				"configMap",
				"secret",
				"emptyDir",
				"hostPath",
			], (item) => onlyIf(vm.isSet(), onlyIf(at(vm, item).isSet(), thenFor(at(vm, item), (item2) => ({
						mountPath: item2.mountPath,
						[If(item2.subPath.isSet())]: {
							subPath: item2.subPath,
						},
						[If(item2.readOnly.isSet())]: {
							readOnly: item2.readOnly,
						},
						[If(item2.mountPropagation.isSet())]: {
							mountPropagation: item2.mountPropagation,
						},
						name: item2.name,
					}))))),
			[Let("volumesList")]: [
				onlyIf(vm.isSet(), onlyIf(vm.pvc.isSet(), listFor(vm.pvc, (pvc) => ({
						name: pvc.name,
						persistentVolumeClaim: {
							claimName: pvc.claimName,
						},
					})))),
				onlyIf(vm.isSet(), onlyIf(vm.configMap.isSet(), listFor(vm.configMap, (configMap) => ({
						name: configMap.name,
						configMap: {
							defaultMode: configMap.defaultMode,
							name: configMap.cmName,
							[If(configMap.items.isSet())]: {
								items: configMap.items,
							},
						},
					})))),
				onlyIf(vm.isSet(), onlyIf(vm.secret.isSet(), listFor(vm.secret, (secret) => ({
						name: secret.name,
						secret: {
							defaultMode: secret.defaultMode,
							secretName: secret.secretName,
							[If(secret.items.isSet())]: {
								items: secret.items,
							},
						},
					})))),
				onlyIf(vm.isSet(), onlyIf(vm.emptyDir.isSet(), listFor(vm.emptyDir, (emptyDir) => ({
						name: emptyDir.name,
						emptyDir: {
							medium: emptyDir.medium,
						},
					})))),
				onlyIf(vm.isSet(), onlyIf(vm.hostPath.isSet(), listFor(vm.hostPath, (hostPath) => ({
						name: hostPath.name,
						hostPath: {
							path: hostPath.path,
						},
					})))),
			],
			// The first volume of each name wins.
			[Let("podVolumes")]: listForKV(volumesList, (key_, volumesList2) => onlyIf(eq(len(listForKV(volumesList, (key2, volumesList3) => onlyIf(and(lt(key2, key_), eq(volumesList3.name, volumesList2.name)), volumesList3))), 0), volumesList2)),
			[Let("legacy")]: and(p.volumes.isSet(), p.volumeMounts.isUnset()),
			[pod_]: {
				metadata: {
					labels: {
						[If(p.labels.isSet())]: {
							...spread(p.labels),
						},
						[labelAppName]: ctx.appName,
						[labelAppComponent]: ctx.name,
					},
					[If(p.annotations.isSet())]: {
						annotations: p.annotations,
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
									requests: {
										cpu: p.cpu,
									},
									limits: {
										cpu: orElse(p.limit.cpu, p.cpu),
									},
								},
							},
							[If(p.memory.isSet())]: {
								resources: {
									requests: {
										memory: p.memory,
									},
									limits: {
										memory: orElse(p.limit.memory, p.memory),
									},
								},
							},
							[If(legacy)]: {
								volumeMounts: listFor(p.volumes, (volume) => ({
										mountPath: volume.mountPath,
										name: volume.name,
									})),
							},
							[If(p.volumeMounts.isSet())]: {
								volumeMounts: mounts,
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
					[If(legacy)]: {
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
						volumes: podVolumes,
					},
				},
			},
		}),
		// _Service is a long-running apps/v1 workload of kind #kind, its exposed ports
		// published as the Service #expose.
		[service_]: pod.with({
			[kind]: stringType,
			[expose]: stringType,
			params: serviceParams,
			workload: {
				resource: {
					apiVersion: "apps/v1",
					kind: kind,
					spec: {
						selector: {
							matchLabels: {
								[labelAppComponent]: ctx.name,
							},
						},
						template: pod_,
					},
				},
			},
			[pod_]: {
				metadata: {
					labels: {
						[If(p.addRevisionLabel)]: {
							[labelAppComponentRevision]: ctx.revision,
						},
					},
				},
				spec: {
					containers: [
						{
							[If(p.port.isSet())]: {
								[If(p.ports.isUnset())]: {
									ports: [
										{
											containerPort: p.port,
										},
									],
								},
							},
						},
					],
					[If(p.hostAliases.isSet())]: {
						hostAliases: marked(p.hostAliases).patchKey("ip"),
					},
				},
			},
			[exposed]: listType(anyType),
			outputs: {
				[key(expose)]: {
					when: ne(len(exposed), 0),
					resource: k8s.Service.with(service({
						metadata: {
							name: ctx.name,
						},
						spec: {
							selector: {
								[labelAppComponent]: ctx.name,
							},
							ports: exposed,
							type: p.exposeType,
						},
					})),
				},
			},
		}),
		[probeBase]: {
			[optional("exec")]: marked({
				command: marked(listType(stringType)).usage("A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures."),
			}).usage("Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute."),
			[optional("tcpSocket")]: marked({
				port: marked(intType).usage("The TCP socket within the container that should be probed to assess container health."),
			}).usage("Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute."),
			initialDelaySeconds: marked(intType.default(0)).usage("Number of seconds after the container is started before the first probe is initiated."),
			periodSeconds: marked(intType.default(10)).usage("How often, in seconds, to execute the probe."),
			timeoutSeconds: marked(intType.default(1)).usage("Number of seconds after which the probe times out."),
			successThreshold: marked(intType.default(1)).usage("Minimum consecutive successes for the probe to be considered successful after having failed."),
			failureThreshold: marked(intType.default(3)).usage("Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe)."),
		},
		[httpGet]: {
			path: marked(stringType).usage("The endpoint, relative to the port, to which the HTTP GET request should be directed."),
			port: marked(intType).usage("The TCP socket within the container to which the HTTP GET request should be directed."),
			[optional("httpHeaders")]: listType({
				name: stringType,
				value: stringType,
			}),
		},
		// #ServiceProbe is the probe of a long-running container, which may name the host and scheme.
		[serviceProbe]: {
			...spread(probeBase),
			[optional("httpGet")]: marked({
				...spread(httpGet),
				[optional("host")]: stringType,
				[optional("scheme")]: stringType.default("HTTP"),
			}).usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
		},
		[env]: listType({
			name: marked(stringType).usage("Environment variable name"),
			[optional("value")]: marked(stringType).usage("The value of the environment variable"),
			[optional("valueFrom")]: marked({
				[optional("secretKeyRef")]: marked({
					name: marked(stringType).usage("The name of the secret in the pod's namespace to select from"),
					key: marked(stringType).usage("The key of the secret to select from. Must be a valid secret key"),
				}).usage("Selects a key of a secret in the pod's namespace"),
				[optional("configMapKeyRef")]: marked({
					name: marked(stringType).usage("The name of the config map in the pod's namespace to select from"),
					key: marked(stringType).usage("The key of the config map to select from. Must be a valid secret key"),
				}).usage("Selects a key of a config map in the pod's namespace"),
			}).usage("Specifies a source the value of this var should come from"),
		}),
		[items]: listType({
			key: stringType,
			path: stringType,
			mode: intType.default(511),
		}),
		// #DaemonVolumeMounts has no subPath, and a hostPath mount may be read-only or propagate.
		[daemonVolumeMounts]: {
			[optional("pvc")]: marked(listType({
				name: stringType,
				mountPath: stringType,
				claimName: marked(stringType).usage("The name of the PVC"),
			})).usage("Mount PVC type volume"),
			[optional("configMap")]: marked(listType({
				name: stringType,
				mountPath: stringType,
				defaultMode: marked(intType.default(420)).comment("+ui:advanced"),
				cmName: stringType,
				[optional("items")]: marked(items).comment("+ui:advanced"),
			})).usage("Mount ConfigMap type volume"),
			[optional("secret")]: marked(listType({
				name: stringType,
				mountPath: stringType,
				defaultMode: marked(intType.default(420)).comment("+ui:advanced"),
				secretName: stringType,
				[optional("items")]: marked(items).comment("+ui:advanced"),
			})).usage("Mount Secret type volume"),
			[optional("emptyDir")]: marked(listType({
				name: stringType,
				mountPath: stringType,
				medium: oneOf("Memory").default(""),
			})).usage("Mount EmptyDir type volume"),
			[optional("hostPath")]: marked(listType({
				name: stringType,
				mountPath: stringType,
				[optional("mountPropagation")]: enumType("None", "HostToContainer", "Bidirectional"),
				path: stringType,
				[optional("readOnly")]: boolType,
			})).usage("Mount HostPath type volume"),
		},
		[legacyVolumes]: listType({
			name: stringType,
			mountPath: stringType,
			type: marked(oneOf("pvc", "configMap", "secret").default("emptyDir")).usage("Specify volume type, options: \"pvc\",\"configMap\",\"secret\",\"emptyDir\", default to emptyDir"),
			[If(eq(type, "pvc"))]: {
				claimName: stringType,
			},
			[If(eq(type, "configMap"))]: {
				defaultMode: intType.default(420),
				cmName: stringType,
				[optional("items")]: items,
			},
			[If(eq(type, "secret"))]: {
				defaultMode: intType.default(420),
				secretName: stringType,
				[optional("items")]: items,
			},
			[If(eq(type, "emptyDir"))]: {
				medium: oneOf("Memory").default(""),
			},
		}),
		[hostAliases]: listType({
			ip: stringType,
			hostnames: listType(stringType),
		}),
		// #PodParams are the parameters every workload component shares; the probe and
		// volumeMounts types differ, so each mixin sets them.
		[podParams]: paramsSchema.with({
			labels: {
				type: mapType(stringType),
				description: "Specify the labels in the workload",
			},
			annotations: {
				type: mapType(stringType),
				description: "Specify the annotations in the workload",
			},
			image: {
				type: stringType,
				required: true,
				short: "i",
				description: "Which image would you like to use for your service",
			},
			imagePullPolicy: {
				type: enumType("Always", "Never", "IfNotPresent"),
				description: "Specify image pull policy for your service",
			},
			imagePullSecrets: {
				type: listType(stringType),
				description: "Specify image pull secrets for your service",
			},
			cmd: {
				type: listType(stringType),
				description: "Commands to run in the container",
			},
			env: {
				type: env,
				description: "Define arguments by using environment variables",
			},
			cpu: {
				type: stringType,
				description: "Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)",
			},
			memory: {
				type: stringType,
				description: "Specifies the attributes of the memory resource required for the container.",
			},
			volumes: {
				type: legacyVolumes,
				description: "Deprecated field, use volumeMounts instead.",
			},
			livenessProbe: {
				description: "Instructions for assessing whether the container is alive.",
			},
			readinessProbe: {
				description: "Instructions for assessing whether the container is in a suitable state to serve traffic.",
			},
		}),
		// #ServiceParams are what the long-running workloads add.
		[serviceParams]: paramsSchema.with({
			port: {
				type: intType,
				hidden: true,
				short: "p",
				description: "Deprecated field, please use ports instead",
			},
			ports: {
				description: "Which ports do you want customer traffic sent to, defaults to 80",
			},
			addRevisionLabel: {
				type: boolType,
				default: false,
				hidden: true,
				description: "If addRevisionLabel is true, the revision label will be added to the underlying pods",
			},
			hostAliases: {
				type: hostAliases,
				description: "Specify the hostAliases to add",
			},
			livenessProbe: {
				type: serviceProbe,
			},
			readinessProbe: {
				type: serviceProbe,
			},
		}),
	},
	with: [service_],
	more: {
		[kind]: "DaemonSet",
		[expose]: "webserviceExpose",
		[Let("portList")]: [
			onlyIf(p.ports.isSet(), listFor(p.ports, (port) => ({
					port: port.port,
					expose: port.expose,
					protocol: port.protocol,
					name: orElse(port.name, add("port-", strconv.formatInt(port.port, 10))),
				}))),
		],
		[pod_]: {
			spec: {
				containers: [
					{
						[If(p.ports.isSet())]: {
							ports: listFor(portList, (portList2) => ({
									containerPort: portList2.port,
									protocol: portList2.protocol,
									name: portList2.name,
								})),
						},
					},
				],
			},
		},
		[exposed]: listFor(portList, (portList2) => onlyIf(portList2.expose, {
				port: portList2.port,
				targetPort: portList2.port,
				protocol: portList2.protocol,
				name: portList2.name,
			})),
	},
	description: "Describes daemonset services in Kubernetes.",
	params: decl({
		"volumeMounts": paramOf(daemonVolumeMounts).optional(),
		"ports": paramOf(listType({
	port: marked(intType).usage("Number of port to expose on the pod's IP address"),
	[optional("name")]: marked(stringType).usage("Name of the port"),
	protocol: marked(oneOf("UDP", "SCTP").default("TCP")).usage("Protocol for port. Must be UDP, TCP, or SCTP"),
	expose: marked(boolType.default(false)).usage("Specify if the port should be exposed"),
})).optional(),
		"exposeType": t.enum("ClusterIP", "NodePort", "LoadBalancer", "ExternalName").describe("Specify what kind of Service you want. options: \"ClusterIP\", \"NodePort\", \"LoadBalancer\", \"ExternalName\"").default("ClusterIP").hidden(),
	}),
	status: {
		[Let("out")]: ctx.output,
		[Let("ready")]: orElse(out.status.numberReady, 0),
		[Let("desired")]: orElse(out.status.desiredNumberScheduled, 0),
		[Let("current")]: orElse(out.status.currentNumberScheduled, 0),
		[Let("updated")]: orElse(out.status.updatedNumberScheduled, 0),
		[Let("observed")]: orElse(out.status.observedGeneration, 0),
		healthy: and(and(and(eq(desired, ready), eq(desired, updated)), eq(desired, current)), ge(observed, out.metadata.generation)),
		message: fmt`Ready:${ready}/${desired}`,
	},
	// The resource is a DaemonSet, checked field by field.
	workload: {
		resource: k8s.DaemonSet,
		type: "daemonsets.apps",
	},
}));
