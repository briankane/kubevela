// daemon, generated from its CUE by structured.GenerateSDK.
import { add, all, and, anyType, at, boolType, call, Clause, clauses, componentSchema, context, cue, decl, def, Doc, each, embed, enumType, eq, fmt, For, ge, hidden, If, intType, key, labelAppComponent, labelAppComponentRevision, labelAppName, len, Let, listType, local, lt, mapType, ne, not, oneOf, optional, or, orElse, paramOf, paramRefs, paramsSchema, patchKey, rawParam, stringType, t, usage } from "../../ts/typed";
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
const i = local("i");
const j = local("j");
const kind_ = local("kind");
const legacy = local("legacy");
const mounts = local("mounts");
const observed = local("observed");
const out = local("out");
const p_ = local("p");
const podVolumes = local("podVolumes");
const portList = local("portList");
const ready = local("ready");
const type = local("type");
const updated = local("updated");
const v = local("v");
const vi = local("vi");
const vj = local("vj");
const vm = local("vm");
const volumesList = local("volumesList");

console.log(defineComponent({
	name: "daemon",
	imports: ["vela/k8s"],
	helpers: {
		// _Pod is a workload whose resource carries _pod, the pod template.
		[pod]: all(componentSchema, {
			params: podParams,
			[Let("vm")]: p.volumeMounts,
			[Let("mounts")]: [
				each(clauses(For("kind", [
					"pvc",
					"configMap",
					"secret",
					"emptyDir",
					"hostPath",
				]), If(vm.isSet()), If(at(vm, kind_).isSet()), For("v", at(vm, kind_))), {
					mountPath: v.mountPath,
					[If(v.subPath.isSet())]: {
						subPath: v.subPath,
					},
					[If(v.readOnly.isSet())]: {
						readOnly: v.readOnly,
					},
					[If(v.mountPropagation.isSet())]: {
						mountPropagation: v.mountPropagation,
					},
					name: v.name,
				}),
			],
			[Let("volumesList")]: [
				each(clauses(If(vm.isSet()), If(vm.pvc.isSet()), For("v", vm.pvc)), {
					name: v.name,
					persistentVolumeClaim: {
						claimName: v.claimName,
					},
				}),
				each(clauses(If(vm.isSet()), If(vm.configMap.isSet()), For("v", vm.configMap)), {
					name: v.name,
					configMap: {
						defaultMode: v.defaultMode,
						name: v.cmName,
						[If(v.items.isSet())]: {
							items: v.items,
						},
					},
				}),
				each(clauses(If(vm.isSet()), If(vm.secret.isSet()), For("v", vm.secret)), {
					name: v.name,
					secret: {
						defaultMode: v.defaultMode,
						secretName: v.secretName,
						[If(v.items.isSet())]: {
							items: v.items,
						},
					},
				}),
				each(clauses(If(vm.isSet()), If(vm.emptyDir.isSet()), For("v", vm.emptyDir)), {
					name: v.name,
					emptyDir: {
						medium: v.medium,
					},
				}),
				each(clauses(If(vm.isSet()), If(vm.hostPath.isSet()), For("v", vm.hostPath)), {
					name: v.name,
					hostPath: {
						path: v.path,
					},
				}),
			],
			// The first volume of each name wins.
			[Let("podVolumes")]: [
				each(clauses(For("i, vi", volumesList), If(eq(len([
					each(clauses(For("j, vj", volumesList), If(and(lt(j, i), eq(vj.name, vi.name)))), vj),
				]), 0))), vi),
			],
			[Let("legacy")]: and(p.volumes.isSet(), not(p.volumeMounts.isSet())),
			[pod_]: {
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
								volumeMounts: [
									each(For("v", p.volumes), {
										mountPath: v.mountPath,
										name: v.name,
									}),
								],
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
						imagePullSecrets: [
							each(For("v", p.imagePullSecrets), {
								name: v,
							}),
						],
					},
					[If(legacy)]: {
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
						volumes: podVolumes,
					},
				},
			},
		}),
		// _Service is a long-running apps/v1 workload of kind #kind, its exposed ports
		// published as the Service #expose.
		[service_]: all(pod, {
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
							[clauses(If(p.port.isSet()), If(not(p.ports.isSet())))]: {
								ports: [
									{
										containerPort: p.port,
									},
								],
							},
						},
					],
					[If(p.hostAliases.isSet())]: {
						[Doc("hostAliases")]: patchKey("ip"),
						hostAliases: p.hostAliases,
					},
				},
			},
			[exposed]: listType(anyType),
			outputs: {
				[key(expose)]: {
					when: ne(len(exposed), 0),
					resource: all(k8s.Service, service({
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
			[Doc(optional("exec"))]: usage("Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute."),
			[optional("exec")]: {
				[Doc("command")]: usage("A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures."),
				command: listType(stringType),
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
		[httpGet]: {
			[Doc("path")]: usage("The endpoint, relative to the port, to which the HTTP GET request should be directed."),
			path: stringType,
			[Doc("port")]: usage("The TCP socket within the container to which the HTTP GET request should be directed."),
			port: intType,
			[optional("httpHeaders")]: listType({
				name: stringType,
				value: stringType,
			}),
		},
		// #ServiceProbe is the probe of a long-running container, which may name the host and scheme.
		[serviceProbe]: {
			[embed()]: probeBase,
			[Doc(optional("httpGet"))]: usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
			[optional("httpGet")]: {
				[embed()]: httpGet,
				[optional("host")]: stringType,
				[optional("scheme")]: stringType.default("HTTP"),
			},
		},
		[env]: listType({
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
		}),
		[items]: listType({
			key: stringType,
			path: stringType,
			mode: intType.default(511),
		}),
		// #DaemonVolumeMounts has no subPath, and a hostPath mount may be read-only or propagate.
		[daemonVolumeMounts]: {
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
				[optional("items")]: items,
			}),
			[Doc(optional("secret"))]: usage("Mount Secret type volume"),
			[optional("secret")]: listType({
				name: stringType,
				mountPath: stringType,
				defaultMode: intType.default(420),
				secretName: stringType,
				[optional("items")]: items,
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
				[optional("mountPropagation")]: enumType("None", "HostToContainer", "Bidirectional"),
				path: stringType,
				[optional("readOnly")]: boolType,
			}),
		},
		[legacyVolumes]: listType({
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
		[podParams]: all(paramsSchema, {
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
		[serviceParams]: all(paramsSchema, {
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
			each(clauses(If(p.ports.isSet()), For("v", p.ports)), {
				port: v.port,
				expose: v.expose,
				protocol: v.protocol,
				name: orElse(v.name, add("port-", strconv.formatInt(v.port, 10))),
			}),
		],
		[pod_]: {
			spec: {
				containers: [
					{
						[If(p.ports.isSet())]: {
							ports: [
								each(For("p", portList), {
									containerPort: p_.port,
									protocol: p_.protocol,
									name: p_.name,
								}),
							],
						},
					},
				],
			},
		},
		[exposed]: [
			each(clauses(For("p", portList), If(p_.expose)), {
				port: p_.port,
				targetPort: p_.port,
				protocol: p_.protocol,
				name: p_.name,
			}),
		],
	},
	// The resource is a DaemonSet, checked field by field.
	workload: {
		resource: k8s.DaemonSet,
		type: "daemonsets.apps",
	},
	description: "Describes daemonset services in Kubernetes.",
	params: decl({
		"volumeMounts": paramOf(daemonVolumeMounts).optional(),
		"ports": paramOf(listType({
	[Doc("port")]: usage("Number of port to expose on the pod's IP address"),
	port: intType,
	[Doc(optional("name"))]: usage("Name of the port"),
	[optional("name")]: stringType,
	[Doc("protocol")]: usage("Protocol for port. Must be UDP, TCP, or SCTP"),
	protocol: oneOf("UDP", "SCTP").default("TCP"),
	[Doc("expose")]: usage("Specify if the port should be exposed"),
	expose: boolType.default(false),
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
}));
