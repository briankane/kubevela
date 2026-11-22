// sidecar, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, intType, Let, listType, local, ne, not, oneOf, optional, or, paramOf, paramRefs, patchKey, rawParam, stringType, t, traitSchema, usage } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const configMapKeyRef = def("ConfigMapKeyRef");
const healthProbe = def("HealthProbe");
const secretKeyRef = def("SecretKeyRef");
const container = def("container");
const kind = def("kind");
const addsContainer = local("AddsContainer");
const envVar = local("EnvVar");
const podTrait = local("PodTrait");
const v = local("v");

console.log(defineTrait({
	name: "sidecar",
	helpers: {
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		[Let("PodTrait")]: all(traitSchema, {
			podDisruptive: true,
			appliesTo: listType(stringType).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		[secretKeyRef]: {
			[Doc("name")]: usage("The name of the secret in the pod's namespace to select from"),
			name: stringType,
			[Doc("key")]: usage("The key of the secret to select from. Must be a valid secret key"),
			key: stringType,
		},
		[configMapKeyRef]: {
			[Doc("name")]: usage("The name of the config map in the pod's namespace to select from"),
			name: stringType,
			[Doc("key")]: usage("The key of the config map to select from. Must be a valid secret key"),
			key: stringType,
		},
		// One environment variable; open, so a trait can add sources of its own.
		[Let("EnvVar")]: {
			[Doc("name")]: usage("Environment variable name"),
			name: stringType,
			[Doc(optional("value"))]: usage("The value of the environment variable"),
			[optional("value")]: stringType,
			[Doc(optional("valueFrom"))]: usage("Specifies a source the value of this var should come from"),
			[optional("valueFrom")]: {
				[Doc(optional("secretKeyRef"))]: usage("Selects a key of a secret in the pod's namespace"),
				[optional("secretKeyRef")]: secretKeyRef,
				[Doc(optional("configMapKeyRef"))]: usage("Selects a key of a config map in the pod's namespace"),
				[optional("configMapKeyRef")]: configMapKeyRef,
			},
		},
		// A trait adding a container of its own to the pod, called a #kind container.
		[Let("AddsContainer")]: all(podTrait, {
			[kind]: stringType,
			params: {
				name: {
					type: stringType,
					required: true,
					description: cue("\"Specify the name of \\(#kind) container\""),
				},
				image: {
					type: stringType,
					required: true,
					description: cue("\"Specify the image of \\(#kind) container\""),
				},
				cmd: {
					type: listType(stringType),
				},
				args: {
					type: listType(stringType),
				},
				env: {
					type: listType(envVar),
				},
			},
			// #container is the fields of the added container the parameters above set.
			[container]: {
				name: p.name,
				image: p.image,
				[If(p.cmd.isSet())]: {
					command: p.cmd,
				},
				[If(p.args.isSet())]: {
					args: p.args,
				},
				[If(p.env.isSet())]: {
					env: p.env,
				},
			},
		}),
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
	with: [addsContainer],
	more: {
		[kind]: "sidecar",
		[container]: {
			[If(p.volumes.isSet())]: {
				volumeMounts: [
					each(For("v", p.volumes), {
						mountPath: v.path,
						name: v.name,
					}),
				],
			},
			[If(p.livenessProbe.isSet())]: {
				livenessProbe: p.livenessProbe,
			},
			[If(p.readinessProbe.isSet())]: {
				readinessProbe: p.readinessProbe,
			},
			[If(p.ports.isSet())]: {
				ports: p.ports,
			},
		},
	},
	description: "Inject a sidecar container to K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params: decl({
		"cmd": {
			description: "Specify the commands run in the sidecar",
		},
		"args": {
			description: "Specify the args in the sidecar",
		},
		"env": paramOf(listType({
	[optional("valueFrom")]: {
		[Doc(optional("fieldRef"))]: usage("Specify the field reference for env"),
		[optional("fieldRef")]: {
			[Doc("fieldPath")]: usage("Specify the field path for env"),
			fieldPath: stringType,
		},
	},
})).describe("Specify the env in the sidecar").optional(),
		"volumes": paramOf(listType({
	name: stringType,
	path: stringType,
})).describe("Specify the shared volume path").optional(),
		"livenessProbe": paramOf(healthProbe).describe("Instructions for assessing whether the container is alive.").optional(),
		"readinessProbe": paramOf(healthProbe).describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
		"ports": paramOf(listType({
	[Doc("containerPort")]: usage("The port that the container exposes"),
	containerPort: intType.above(0).max(65535),
	[Doc("protocol")]: usage("The protocol for the port"),
	protocol: oneOf("UDP", "SCTP").default("TCP"),
	[Doc(optional("name"))]: usage("The name for the port"),
	[optional("name")]: stringType,
	[Doc(optional("hostPort"))]: usage("The host port to map to the container port"),
	[optional("hostPort")]: intType.above(0).max(65535),
})).describe("Specify the ports of the sidecar container").optional(),
	}),
	patch: {
		[Doc("spec")]: patchKey("name"),
		spec: {
			template: {
				spec: {
					containers: [
						container,
					],
				},
			},
		},
	},
}));
