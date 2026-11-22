// worker, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, intType, labelAppComponent, labelAppName, Let, listType, local, ne, not, optional, or, orElse, paramRefs, rawParam, stringType, t, usage } from "../../ts/typed";
import { defineComponent } from "../../ts/roles";
import { deployment } from "../../ts/kinds";

const p = paramRefs();
const ctx = context();
const healthProbe = def("HealthProbe");
const deDupVolumesArray = local("deDupVolumesArray");
const mountsArray = local("mountsArray");
const out = local("out");
const ready = local("ready");
const replicas = local("replicas");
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
				[optional("httpHeaders")]: cue(String.raw`[...{
	name:  string
	value: string
}]`),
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
		[Let("mountsArray")]: cue(String.raw`[
	if params.volumeMounts.value != _|_ && params.volumeMounts.value.pvc != _|_ for v in params.volumeMounts.value.pvc {
		{
			mountPath: v.mountPath
			if v.subPath != _|_ {
				subPath: v.subPath
			}
			name: v.name
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.configMap != _|_ for v in params.volumeMounts.value.configMap {
		{
			mountPath: v.mountPath
			if v.subPath != _|_ {
				subPath: v.subPath
			}
			name: v.name
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.secret != _|_ for v in params.volumeMounts.value.secret {
		{
			mountPath: v.mountPath
			if v.subPath != _|_ {
				subPath: v.subPath
			}
			name: v.name
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.emptyDir != _|_ for v in params.volumeMounts.value.emptyDir {
		{
			mountPath: v.mountPath
			if v.subPath != _|_ {
				subPath: v.subPath
			}
			name: v.name
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.hostPath != _|_ for v in params.volumeMounts.value.hostPath {
		{
			mountPath: v.mountPath
			if v.subPath != _|_ {
				subPath: v.subPath
			}
			name: v.name
		}
	},
]`),
		[Let("volumesList")]: cue(String.raw`[
	if params.volumeMounts.value != _|_ && params.volumeMounts.value.pvc != _|_ for v in params.volumeMounts.value.pvc {
		{
			name: v.name
			persistentVolumeClaim: claimName: v.claimName
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.configMap != _|_ for v in params.volumeMounts.value.configMap {
		{
			name: v.name
			configMap: {
				defaultMode: v.defaultMode
				name:        v.cmName
				if v.items != _|_ {
					items: v.items
				}
			}
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.secret != _|_ for v in params.volumeMounts.value.secret {
		{
			name: v.name
			secret: {
				defaultMode: v.defaultMode
				secretName:  v.secretName
				if v.items != _|_ {
					items: v.items
				}
			}
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.emptyDir != _|_ for v in params.volumeMounts.value.emptyDir {
		{
			name: v.name
			emptyDir: medium: v.medium
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.hostPath != _|_ for v in params.volumeMounts.value.hostPath {
		{
			name: v.name
			hostPath: {
				path: v.path
			}
		}
	},
]`),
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
		"env": t.cue(String.raw`[...{
	// +usage=Environment variable name
	name: string
	// +usage=The value of the environment variable
	value?: string
	// +usage=Specifies a source the value of this var should come from
	valueFrom?: {
		// +usage=Selects a key of a secret in the pod's namespace
		secretKeyRef?: {
			// +usage=The name of the secret in the pod's namespace to select from
			name: string
			// +usage=The key of the secret to select from. Must be a valid secret key
			key: string
		}
		// +usage=Selects a key of a config map in the pod's namespace
		configMapKeyRef?: {
			// +usage=The name of the config map in the pod's namespace to select from
			name: string
			// +usage=The key of the config map to select from. Must be a valid secret key
			key: string
		}
	}
}]`).describe("Define arguments by using environment variables").optional(),
		"cpu": t.string().describe("Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)").optional(),
		"memory": t.string().describe("Specifies the attributes of the memory resource required for the container.").optional(),
		"volumeMounts": t.cue(String.raw`{
	// +usage=Mount PVC type volume
	pvc?: [...{
		name:      string
		mountPath: string
		// +usage=The name of the PVC
		claimName: string
	}]
	// +usage=Mount ConfigMap type volume
	configMap?: [...{
		name:        string
		mountPath:   string
		defaultMode: *420 | int
		cmName:      string
		items?: [...{
			key:  string
			path: string
			mode: *511 | int
		}]
	}]
	// +usage=Mount Secret type volume
	secret?: [...{
		name:        string
		mountPath:   string
		defaultMode: *420 | int
		secretName:  string
		items?: [...{
			key:  string
			path: string
			mode: *511 | int
		}]
	}]
	// +usage=Mount EmptyDir type volume
	emptyDir?: [...{
		name:      string
		mountPath: string
		medium:    *"" | "Memory"
	}]
	// +usage=Mount HostPath type volume
	hostPath?: [...{
		name:      string
		mountPath: string
		path:      string
	}]
}`).optional(),
		"volumes": t.cue(String.raw`[...{
	name:      string
	mountPath: string
	// +usage=Specify volume type, options: "pvc","configMap","secret","emptyDir", default to emptyDir
	type: *"emptyDir" | "pvc" | "configMap" | "secret"
	if type == "pvc" {
		claimName: string
	}
	if type == "configMap" {
		defaultMode: *420 | int
		cmName:      string
		items?: [...{
			key:  string
			path: string
			mode: *511 | int
		}]
	}
	if type == "secret" {
		defaultMode: *420 | int
		secretName:  string
		items?: [...{
			key:  string
			path: string
			mode: *511 | int
		}]
	}
	if type == "emptyDir" {
		medium: *"" | "Memory"
	}
}]`).describe("Deprecated field, use volumeMounts instead.").optional(),
		"livenessProbe": t.cue("#HealthProbe").describe("Instructions for assessing whether the container is alive.").optional(),
		"readinessProbe": t.cue("#HealthProbe").describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
	}),
	status: {
		[Let("out")]: ctx.output,
		[Let("ready")]: orElse(out.status.readyReplicas, 0),
		[Let("updated")]: orElse(out.status.updatedReplicas, 0),
		[Let("replicas")]: orElse(out.status.replicas, 0),
		[Let("observed")]: orElse(out.status.observedGeneration, 0),
		healthy: and(and(and(eq(out.spec.replicas, ready), eq(out.spec.replicas, updated)), eq(out.spec.replicas, replicas)), cue("(observed \u003e= out.metadata.generation)")),
		message: cue("\"Ready:\\(ready)/\\(out.spec.replicas)\""),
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
									volumeMounts: cue(String.raw`[for v in params.volumes.value {
	{
		mountPath: v.mountPath
		name:      v.name
	}}]`),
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
							volumes: cue(String.raw`[for v in params.volumes.value {
	{
		name: v.name
		if v.type == "pvc" {
			persistentVolumeClaim: claimName: v.claimName
		}
		if v.type == "configMap" {
			configMap: {
				defaultMode: v.defaultMode
				name:        v.cmName
				if v.items != _|_ {
					items: v.items
				}
			}
		}
		if v.type == "secret" {
			secret: {
				defaultMode: v.defaultMode
				secretName:  v.secretName
				if v.items != _|_ {
					items: v.items
				}
			}
		}
		if v.type == "emptyDir" {
			emptyDir: medium: v.medium
		}
	}
}]`),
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
