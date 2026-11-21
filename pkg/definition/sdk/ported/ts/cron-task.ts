// cron-task, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "component",
	name: "cron-task",
	imports: ["vela/k8s"],
	prelude: "// _Pod is a workload whose resource carries _pod, the pod template.\n_Pod: definition.#Component \u0026 {\n\tparams: #PodParams\n\n\tlet vm = params.volumeMounts.value\n\tlet mounts = [\n\t\tfor kind in [\"pvc\", \"configMap\", \"secret\", \"emptyDir\", \"hostPath\"] if vm != _|_ if vm[kind] != _|_ for v in vm[kind] {\n\t\t\tmountPath: v.mountPath\n\t\t\tif v.subPath != _|_ {\n\t\t\t\tsubPath: v.subPath\n\t\t\t}\n\t\t\tif v.readOnly != _|_ {\n\t\t\t\treadOnly: v.readOnly\n\t\t\t}\n\t\t\tif v.mountPropagation != _|_ {\n\t\t\t\tmountPropagation: v.mountPropagation\n\t\t\t}\n\t\t\tname: v.name\n\t\t},\n\t]\n\tlet volumesList = [\n\t\tif vm != _|_ if vm.pvc != _|_ for v in vm.pvc {\n\t\t\tname: v.name\n\t\t\tpersistentVolumeClaim: claimName: v.claimName\n\t\t},\n\t\tif vm != _|_ if vm.configMap != _|_ for v in vm.configMap {\n\t\t\tname: v.name\n\t\t\tconfigMap: {\n\t\t\t\tdefaultMode: v.defaultMode\n\t\t\t\tname:        v.cmName\n\t\t\t\tif v.items != _|_ {\n\t\t\t\t\titems: v.items\n\t\t\t\t}\n\t\t\t}\n\t\t},\n\t\tif vm != _|_ if vm.secret != _|_ for v in vm.secret {\n\t\t\tname: v.name\n\t\t\tsecret: {\n\t\t\t\tdefaultMode: v.defaultMode\n\t\t\t\tsecretName:  v.secretName\n\t\t\t\tif v.items != _|_ {\n\t\t\t\t\titems: v.items\n\t\t\t\t}\n\t\t\t}\n\t\t},\n\t\tif vm != _|_ if vm.emptyDir != _|_ for v in vm.emptyDir {\n\t\t\tname: v.name\n\t\t\temptyDir: medium: v.medium\n\t\t},\n\t\tif vm != _|_ if vm.hostPath != _|_ for v in vm.hostPath {\n\t\t\tname: v.name\n\t\t\thostPath: path: v.path\n\t\t},\n\t]\n\n\t// The first volume of each name wins.\n\tlet podVolumes = [\n\t\tfor i, vi in volumesList if len([for j, vj in volumesList if j \u003c i \u0026\u0026 vj.name == vi.name {vj}]) == 0 {vi},\n\t]\n\tlet legacy = params.volumes.value != _|_ \u0026\u0026 params.volumeMounts.value == _|_\n\n\t_pod: {\n\t\tmetadata: {\n\t\t\tlabels: {\n\t\t\t\tif params.labels.value != _|_ {\n\t\t\t\t\tparams.labels.value\n\t\t\t\t}\n\t\t\t\t\"app.oam.dev/name\":      context.appName\n\t\t\t\t\"app.oam.dev/component\": context.name\n\t\t\t}\n\t\t\tif params.annotations.value != _|_ {\n\t\t\t\tannotations: params.annotations.value\n\t\t\t}\n\t\t}\n\t\tspec: {\n\t\t\tcontainers: [{\n\t\t\t\tname:  context.name\n\t\t\t\timage: params.image.value\n\t\t\t\tif params.imagePullPolicy.value != _|_ {\n\t\t\t\t\timagePullPolicy: params.imagePullPolicy.value\n\t\t\t\t}\n\t\t\t\tif params.cmd.value != _|_ {\n\t\t\t\t\tcommand: params.cmd.value\n\t\t\t\t}\n\t\t\t\tif params.env.value != _|_ {\n\t\t\t\t\tenv: params.env.value\n\t\t\t\t}\n\n\t\t\t\t// limit, where a workload declares it, raises the limit above the request.\n\t\t\t\tif params.cpu.value != _|_ {\n\t\t\t\t\tresources: {\n\t\t\t\t\t\trequests: cpu: params.cpu.value\n\t\t\t\t\t\tlimits: cpu: [if params.limit.value.cpu != _|_ {params.limit.value.cpu}, params.cpu.value][0]\n\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t\tif params.memory.value != _|_ {\n\t\t\t\t\tresources: {\n\t\t\t\t\t\trequests: memory: params.memory.value\n\t\t\t\t\t\tlimits: memory: [if params.limit.value.memory != _|_ {params.limit.value.memory}, params.memory.value][0]\n\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t\tif legacy {\n\t\t\t\t\tvolumeMounts: [for v in params.volumes.value {mountPath: v.mountPath, name: v.name}]\n\t\t\t\t}\n\t\t\t\tif params.volumeMounts.value != _|_ {\n\t\t\t\t\tvolumeMounts: mounts\n\t\t\t\t}\n\t\t\t\tif params.livenessProbe.value != _|_ {\n\t\t\t\t\tlivenessProbe: params.livenessProbe.value\n\t\t\t\t}\n\t\t\t\tif params.readinessProbe.value != _|_ {\n\t\t\t\t\treadinessProbe: params.readinessProbe.value\n\t\t\t\t}\n\t\t\t}]\n\t\t\tif params.imagePullSecrets.value != _|_ {\n\t\t\t\timagePullSecrets: [for v in params.imagePullSecrets.value {name: v}]\n\t\t\t}\n\t\t\tif legacy {\n\t\t\t\tvolumes: [for v in params.volumes.value {\n\t\t\t\t\tname: v.name\n\t\t\t\t\tif v.type == \"pvc\" {\n\t\t\t\t\t\tpersistentVolumeClaim: claimName: v.claimName\n\t\t\t\t\t}\n\t\t\t\t\tif v.type == \"configMap\" {\n\t\t\t\t\t\tconfigMap: {\n\t\t\t\t\t\t\tdefaultMode: v.defaultMode\n\t\t\t\t\t\t\tname:        v.cmName\n\t\t\t\t\t\t\tif v.items != _|_ {\n\t\t\t\t\t\t\t\titems: v.items\n\t\t\t\t\t\t\t}\n\t\t\t\t\t\t}\n\t\t\t\t\t}\n\t\t\t\t\tif v.type == \"secret\" {\n\t\t\t\t\t\tsecret: {\n\t\t\t\t\t\t\tdefaultMode: v.defaultMode\n\t\t\t\t\t\t\tsecretName:  v.secretName\n\t\t\t\t\t\t\tif v.items != _|_ {\n\t\t\t\t\t\t\t\titems: v.items\n\t\t\t\t\t\t\t}\n\t\t\t\t\t\t}\n\t\t\t\t\t}\n\t\t\t\t\tif v.type == \"emptyDir\" {\n\t\t\t\t\t\temptyDir: medium: v.medium\n\t\t\t\t\t}\n\t\t\t\t}]\n\t\t\t}\n\t\t\tif params.volumeMounts.value != _|_ {\n\t\t\t\tvolumes: podVolumes\n\t\t\t}\n\t\t}\n\t}\n}\n\n#ProbeBase: {\n\t// +usage=Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute.\n\texec?: {\n\t\t// +usage=A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures.\n\t\tcommand: [...string]\n\t}\n\n\t// +usage=Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute.\n\ttcpSocket?: {\n\t\t// +usage=The TCP socket within the container that should be probed to assess container health.\n\t\tport: int\n\t}\n\n\t// +usage=Number of seconds after the container is started before the first probe is initiated.\n\tinitialDelaySeconds: *0 | int\n\n\t// +usage=How often, in seconds, to execute the probe.\n\tperiodSeconds: *10 | int\n\n\t// +usage=Number of seconds after which the probe times out.\n\ttimeoutSeconds: *1 | int\n\n\t// +usage=Minimum consecutive successes for the probe to be considered successful after having failed.\n\tsuccessThreshold: *1 | int\n\n\t// +usage=Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe).\n\tfailureThreshold: *3 | int\n}\n\n#HTTPGet: {\n\t// +usage=The endpoint, relative to the port, to which the HTTP GET request should be directed.\n\tpath: string\n\t// +usage=The TCP socket within the container to which the HTTP GET request should be directed.\n\tport: int\n\thttpHeaders?: [...{\n\t\tname:  string\n\t\tvalue: string\n\t}]\n}\n\n// #HealthProbe is the probe of a job's container.\n#HealthProbe: {\n\t#ProbeBase\n\n\t// +usage=Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute.\n\thttpGet?: #HTTPGet\n}\n\n#Env: [...{\n\t// +usage=Environment variable name\n\tname: string\n\t// +usage=The value of the environment variable\n\tvalue?: string\n\t// +usage=Specifies a source the value of this var should come from\n\tvalueFrom?: {\n\t\t// +usage=Selects a key of a secret in the pod's namespace\n\t\tsecretKeyRef?: {\n\t\t\t// +usage=The name of the secret in the pod's namespace to select from\n\t\t\tname: string\n\t\t\t// +usage=The key of the secret to select from. Must be a valid secret key\n\t\t\tkey: string\n\t\t}\n\t\t// +usage=Selects a key of a config map in the pod's namespace\n\t\tconfigMapKeyRef?: {\n\t\t\t// +usage=The name of the config map in the pod's namespace to select from\n\t\t\tname: string\n\t\t\t// +usage=The key of the config map to select from. Must be a valid secret key\n\t\t\tkey: string\n\t\t}\n\t}\n}]\n\n#Items: [...{\n\tkey:  string\n\tpath: string\n\tmode: *511 | int\n}]\n\n#VolumeMounts: {\n\t// +usage=Mount PVC type volume\n\tpvc?: [...{\n\t\tname:      string\n\t\tmountPath: string\n\t\tsubPath?:  string\n\t\t// +usage=The name of the PVC\n\t\tclaimName: string\n\t}]\n\t// +usage=Mount ConfigMap type volume\n\tconfigMap?: [...{\n\t\tname:        string\n\t\tmountPath:   string\n\t\tsubPath?:    string\n\t\tdefaultMode: *420 | int\n\t\tcmName:      string\n\t\titems?:      #Items\n\t}]\n\t// +usage=Mount Secret type volume\n\tsecret?: [...{\n\t\tname:        string\n\t\tmountPath:   string\n\t\tsubPath?:    string\n\t\tdefaultMode: *420 | int\n\t\tsecretName:  string\n\t\titems?:      #Items\n\t}]\n\t// +usage=Mount EmptyDir type volume\n\temptyDir?: [...{\n\t\tname:      string\n\t\tmountPath: string\n\t\tsubPath?:  string\n\t\tmedium:    *\"\" | \"Memory\"\n\t}]\n\t// +usage=Mount HostPath type volume\n\thostPath?: [...{\n\t\tname:      string\n\t\tmountPath: string\n\t\tsubPath?:  string\n\t\tpath:      string\n\t}]\n}\n\n#LegacyVolumes: [...{\n\tname:      string\n\tmountPath: string\n\t// +usage=Specify volume type, options: \"pvc\",\"configMap\",\"secret\",\"emptyDir\", default to emptyDir\n\ttype: *\"emptyDir\" | \"pvc\" | \"configMap\" | \"secret\"\n\tif type == \"pvc\" {\n\t\tclaimName: string\n\t}\n\tif type == \"configMap\" {\n\t\tdefaultMode: *420 | int\n\t\tcmName:      string\n\t\titems?:      #Items\n\t}\n\tif type == \"secret\" {\n\t\tdefaultMode: *420 | int\n\t\tsecretName:  string\n\t\titems?:      #Items\n\t}\n\tif type == \"emptyDir\" {\n\t\tmedium: *\"\" | \"Memory\"\n\t}\n}]\n\n#HostAliases: [...{\n\tip: string\n\thostnames: [...string]\n}]\n\n// #PodParams are the parameters every workload component shares; the probe and\n// volumeMounts types differ, so each mixin sets them.\n#PodParams: definition.#Params \u0026 {\n\tlabels: {type: [string]: string, description: \"Specify the labels in the workload\"}\n\tannotations: {type: [string]: string, description: \"Specify the annotations in the workload\"}\n\timage: {type: string, required: true, short: \"i\", description: \"Which image would you like to use for your service\"}\n\timagePullPolicy: {type: \"Always\" | \"Never\" | \"IfNotPresent\", description: \"Specify image pull policy for your service\"}\n\timagePullSecrets: {type: [...string], description: \"Specify image pull secrets for your service\"}\n\tcmd: {type: [...string], description: \"Commands to run in the container\"}\n\tenv: {type: #Env, description: \"Define arguments by using environment variables\"}\n\tcpu: {type: string, description: \"Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)\"}\n\tmemory: {type: string, description: \"Specifies the attributes of the memory resource required for the container.\"}\n\tvolumes: {type: #LegacyVolumes, description: \"Deprecated field, use volumeMounts instead.\"}\n\tlivenessProbe: description:  \"Instructions for assessing whether the container is alive.\"\n\treadinessProbe: description: \"Instructions for assessing whether the container is in a suitable state to serve traffic.\"\n}\n",
	spec: all(cue("_Pod"), {
		workload: {
			resource: all(cue("k8s.#CronJob"), cue(String.raw`{
	if context.clusterVersion.minor < 25 {
		apiVersion: "batch/v1beta1"
	}
	if context.clusterVersion.minor >= 25 {
		apiVersion: "batch/v1"
	}
	kind: "CronJob"
	spec: {
		schedule:                   params.schedule.value
		concurrencyPolicy:          params.concurrencyPolicy.value
		suspend:                    params.suspend.value
		successfulJobsHistoryLimit: params.successfulJobsHistoryLimit.value
		failedJobsHistoryLimit:     params.failedJobsHistoryLimit.value
		if params.startingDeadlineSeconds.value != _|_ {
			startingDeadlineSeconds: params.startingDeadlineSeconds.value
		}
		jobTemplate: {
			metadata: _pod.metadata
			spec: {
				parallelism: params.count.value
				completions: params.count.value
				if params.ttlSecondsAfterFinished.value != _|_ {
					ttlSecondsAfterFinished: params.ttlSecondsAfterFinished.value
				}
				if params.activeDeadlineSeconds.value != _|_ {
					activeDeadlineSeconds: params.activeDeadlineSeconds.value
				}
				backoffLimit: params.backoffLimit.value
				template:     _pod
			}
		}
	}
}`)),
			type: "autodetects.core.oam.dev",
		},
		description: "Describes cron jobs that run code or a script to completion.",
		params: decl({
			"schedule": t.string().describe("Specify the schedule in Cron format, see https://en.wikipedia.org/wiki/Cron"),
			"startingDeadlineSeconds": t.int().describe("Specify deadline in seconds for starting the job if it misses scheduled").optional(),
			"suspend": t.bool().describe("suspend subsequent executions").default(false),
			"concurrencyPolicy": t.enum("Allow", "Forbid", "Replace").describe("Specifies how to treat concurrent executions of a Job").default("Allow"),
			"successfulJobsHistoryLimit": t.int().describe("The number of successful finished jobs to retain").default(3),
			"failedJobsHistoryLimit": t.int().describe("The number of failed finished jobs to retain").default(1),
			"count": t.int().describe("Specify number of tasks to run in parallel").default(1).short("c"),
			"restart": t.string().describe("Define the job restart policy, the value can only be Never or OnFailure. By default, it's Never.").default("Never"),
			"volumeMounts": t.cue("#VolumeMounts").optional(),
			"hostAliases": t.cue("#HostAliases").describe("An optional list of hosts and IPs that will be injected into the pod's hosts file").optional(),
			"ttlSecondsAfterFinished": t.int().describe("Limits the lifetime of a Job that has finished").optional(),
			"activeDeadlineSeconds": t.int().describe("The duration in seconds relative to the startTime that the job may be continuously active before the system tries to terminate it").optional(),
			"backoffLimit": t.int().describe("The number of retries before marking this job failed").default(6),
			"livenessProbe": t.cue("#HealthProbe").optional(),
			"readinessProbe": t.cue("#HealthProbe").optional(),
		}),
		_pod: {
			spec: cue(String.raw`{
	restartPolicy: params.restart.value
	if params.hostAliases.value != _|_ {
		hostAliases: [for v in params.hostAliases.value {ip: v.ip, hostnames: v.hostnames}]
	}
}`),
		},
	}),
}));
