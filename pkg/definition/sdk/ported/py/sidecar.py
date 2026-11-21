"""sidecar, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"trait",
	"sidecar",
	all_of(cue("AddsContainer"), {
		"#kind": "sidecar",
		"description": "Inject a sidecar container to K8s pod for your workload which follows the pod spec in path 'spec.template'.",
		"params": decl({
			"cmd": raw_param(r'''{
	description: "Specify the commands run in the sidecar"
}'''),
			"args": raw_param(r'''{
	description: "Specify the args in the sidecar"
}'''),
			"env": cue_type(r'''[...{
	valueFrom?: {
		// +usage=Specify the field reference for env
		fieldRef?: {
			// +usage=Specify the field path for env
			fieldPath: string
		}
	}
}]''').describe("Specify the env in the sidecar").optional(),
			"volumes": cue_type(r'''[...{
	name: string
	path: string
}]''').describe("Specify the shared volume path").optional(),
			"livenessProbe": cue_type("#HealthProbe").describe("Instructions for assessing whether the container is alive.").optional(),
			"readinessProbe": cue_type("#HealthProbe").describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
			"ports": cue_type(r'''[...{
	// +usage=The port that the container exposes
	containerPort: int & >0 & <=65535
	// +usage=The protocol for the port
	protocol: *"TCP" | "UDP" | "SCTP"
	// +usage=The name for the port
	name?: string
	// +usage=The host port to map to the container port
	hostPort?: int & >0 & <=65535
}]''').describe("Specify the ports of the sidecar container").optional(),
		}),
		"#container": cue(r'''{
	if params.volumes.value != _|_ {
		volumeMounts: [for v in params.volumes.value {
			mountPath: v.path
			name:      v.name
		}]
	}
	if params.livenessProbe.value != _|_ {
		livenessProbe: params.livenessProbe.value
	}
	if params.readinessProbe.value != _|_ {
		readinessProbe: params.readinessProbe.value
	}
	if params.ports.value != _|_ {
		ports: params.ports.value
	}
}'''),
		"patch": {
			Doc("spec"): "+patchKey=name",
			"spec": {
				"template": {
					"spec": {
						"containers": [
							cue("#container"),
						],
					},
				},
			},
		},
	}),
	prelude=r'''// A trait patching the pod template of the common pod-owning workloads, which
// restarts their pods.
let PodTrait = definition.#Trait & {
	podDisruptive: true
	appliesTo: *["deployments.apps", "statefulsets.apps", "daemonsets.apps", "jobs.batch"] | [...string]
}

#SecretKeyRef: {
	// +usage=The name of the secret in the pod's namespace to select from
	name: string
	// +usage=The key of the secret to select from. Must be a valid secret key
	key: string
}

#ConfigMapKeyRef: {
	// +usage=The name of the config map in the pod's namespace to select from
	name: string
	// +usage=The key of the config map to select from. Must be a valid secret key
	key: string
}

// One environment variable; open, so a trait can add sources of its own.
let EnvVar = {
	// +usage=Environment variable name
	name: string
	// +usage=The value of the environment variable
	value?: string
	// +usage=Specifies a source the value of this var should come from
	valueFrom?: {
		// +usage=Selects a key of a secret in the pod's namespace
		secretKeyRef?: #SecretKeyRef
		// +usage=Selects a key of a config map in the pod's namespace
		configMapKeyRef?: #ConfigMapKeyRef
	}
}

// A trait adding a container of its own to the pod, called a #kind container.
let AddsContainer = PodTrait & {
	#kind: string
	params: {
		name: {type: string, required: true, description: "Specify the name of \(#kind) container"}
		image: {type: string, required: true, description: "Specify the image of \(#kind) container"}
		cmd: type: [...string]
		args: type: [...string]
		env: type: [...EnvVar]
	}
	// #container is the fields of the added container the parameters above set.
	#container: {
		name:  params.name.value
		image: params.image.value
		if params.cmd.value != _|_ {
			command: params.cmd.value
		}
		if params.args.value != _|_ {
			args: params.args.value
		}
		if params.env.value != _|_ {
			env: params.env.value
		}
	}
}

#HealthProbe: {

	// +usage=Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute.
	exec?: {
		// +usage=A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures.
		command: [...string]
	}

	// +usage=Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute.
	httpGet?: {
		// +usage=The endpoint, relative to the port, to which the HTTP GET request should be directed.
		path: string
		// +usage=The TCP socket within the container to which the HTTP GET request should be directed.
		port: int
		httpHeaders?: [...{
			name:  string
			value: string
		}]
	}

	// +usage=Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute.
	tcpSocket?: {
		// +usage=The TCP socket within the container that should be probed to assess container health.
		port: int
	}

	// +usage=Number of seconds after the container is started before the first probe is initiated.
	initialDelaySeconds: *0 | int

	// +usage=How often, in seconds, to execute the probe.
	periodSeconds: *10 | int

	// +usage=Number of seconds after which the probe times out.
	timeoutSeconds: *1 | int

	// +usage=Minimum consecutive successes for the probe to be considered successful after having failed.
	successThreshold: *1 | int

	// +usage=Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe).
	failureThreshold: *3 | int
}
''',
))
