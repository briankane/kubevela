// sidecar, generated from its CUE by structured.GenerateSDK.
import { context, decl, def, fmt, If, intType, Let, listFor, listType, local, marked, oneOf, optional, paramOf, paramRefs, stringType, traitSchema } from "../../ts/typed";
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

console.log(defineTrait({
	name: "sidecar",
	helpers: {
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		[Let("PodTrait")]: traitSchema.with({
			podDisruptive: true,
			appliesTo: listType(stringType).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		[secretKeyRef]: {
			name: marked(stringType).usage("The name of the secret in the pod's namespace to select from"),
			key: marked(stringType).usage("The key of the secret to select from. Must be a valid secret key"),
		},
		[configMapKeyRef]: {
			name: marked(stringType).usage("The name of the config map in the pod's namespace to select from"),
			key: marked(stringType).usage("The key of the config map to select from. Must be a valid secret key"),
		},
		// One environment variable; open, so a trait can add sources of its own.
		[Let("EnvVar")]: {
			name: marked(stringType).usage("Environment variable name"),
			[optional("value")]: marked(stringType).usage("The value of the environment variable"),
			[optional("valueFrom")]: marked({
				[optional("secretKeyRef")]: marked(secretKeyRef).usage("Selects a key of a secret in the pod's namespace"),
				[optional("configMapKeyRef")]: marked(configMapKeyRef).usage("Selects a key of a config map in the pod's namespace"),
			}).usage("Specifies a source the value of this var should come from"),
		},
		// A trait adding a container of its own to the pod, called a #kind container.
		[Let("AddsContainer")]: podTrait.with({
			[kind]: stringType,
			params: {
				name: {
					type: stringType,
					required: true,
					description: fmt`Specify the name of ${kind} container`,
				},
				image: {
					type: stringType,
					required: true,
					description: fmt`Specify the image of ${kind} container`,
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
	with: [addsContainer],
	more: {
		[kind]: "sidecar",
		[container]: {
			[If(p.volumes.isSet())]: {
				volumeMounts: listFor(p.volumes, (volume) => ({
						mountPath: volume.path,
						name: volume.name,
					})),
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
		[optional("fieldRef")]: marked({
			fieldPath: marked(stringType).usage("Specify the field path for env"),
		}).usage("Specify the field reference for env"),
	},
})).describe("Specify the env in the sidecar").optional(),
		"volumes": paramOf(listType({
	name: stringType,
	path: stringType,
})).describe("Specify the shared volume path").optional(),
		"livenessProbe": paramOf(healthProbe).describe("Instructions for assessing whether the container is alive.").optional(),
		"readinessProbe": paramOf(healthProbe).describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
		"ports": paramOf(listType({
	containerPort: marked(intType.above(0).max(65535)).usage("The port that the container exposes"),
	protocol: marked(oneOf("UDP", "SCTP").default("TCP")).usage("The protocol for the port"),
	[optional("name")]: marked(stringType).usage("The name for the port"),
	[optional("hostPort")]: marked(intType.above(0).max(65535)).usage("The host port to map to the container port"),
})).describe("Specify the ports of the sidecar container").optional(),
	}),
	patch: {
		spec: marked({
			template: {
				spec: {
					containers: [
						container,
					],
				},
			},
		}).patchKey("name"),
	},
}));
