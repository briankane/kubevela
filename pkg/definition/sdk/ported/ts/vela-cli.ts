// vela-cli, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "vela-cli",
	imports: ["strings", "vela/builtin", "vela/kube", "vela/util"],
	prelude: String.raw`// #Succeeded waits until the Job applied as job has a succeeded pod.
#Succeeded: {
	#job: _
	builtin.#ConditionalWait & {
		if #job.$returns.value.status != _|_ if #job.$returns.value.status.succeeded != _|_ {
			$params: continue: #job.$returns.value.status.succeeded > 0
		}
	}
}

// #StepLog streams the logs of the pods labelled with the step's name.
#StepLog: util.#Log & {
	$params: source: resources: [{labelSelector: "workflow.oam.dev/step-name": "\(context.name)-\(context.stepName)"}]
}
`,
	spec: {
		description: "Run a vela command",
		category: "Scripts \u0026 Commands",
		params: decl({
			"command": t.list(t.string()).describe("Specify the vela command"),
			"image": t.string().describe("Specify the image").default("oamdev/vela-cli:v1.6.4"),
			"serviceAccountName": t.string().describe("The service account the Job runs as, in the Application's namespace").default("default"),
			"storage": t.cue(String.raw`{
	// +usage=Mount Secret type storage
	secret?: [...{
		name:        string
		mountPath:   string
		subPath?:    string
		defaultMode: *420 | int
		secretName:  string
		items?: [...{
			key:  string
			path: string
			mode: *511 | int
		}]
	}]
	// +usage=Declare host path type storage
	hostPath?: [...{
		name:      string
		path:      string
		mountPath: string
		type:      *"Directory" | "DirectoryOrCreate" | "FileOrCreate" | "File" | "Socket" | "CharDevice" | "BlockDevice"
	}]
}`).optional(),
		}),
		run: {
			[Let("secrets")]: cue("[if params.storage.value != _|_ if params.storage.value.secret != _|_ for v in params.storage.value.secret {v}]"),
			[Let("hostPaths")]: cue("[if params.storage.value != _|_ if params.storage.value.hostPath != _|_ for v in params.storage.value.hostPath {v}]"),
			mountsArray: cue(String.raw`[
	for v in secrets {
		name:      "secret-" + v.name
		mountPath: v.mountPath
		if v.subPath != _|_ {
			subPath: v.subPath
		}
	},
	for v in hostPaths {
		name:      "hostpath-" + v.name
		mountPath: v.mountPath
	},
]`),
			volumesList: cue(String.raw`[
	for v in secrets {
		name: "secret-" + v.name
		secret: {
			defaultMode: v.defaultMode
			secretName:  v.secretName
			if v.items != _|_ {
				items: v.items
			}
		}
	},
	for v in hostPaths {
		name: "hostpath-" + v.name
		hostPath: {
			path: v.path
			type: v.type
		}
	},
]`),
			deDupVolumesArray: cue(String.raw`[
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
			account: cue(String.raw`kube.#Read & {
	$params: value: {
		apiVersion: "v1"
		kind:       "ServiceAccount"
		metadata: {
			name:      params.serviceAccountName.value
			namespace: context.namespace
		}
	}
}`),
			noAccount: cue(String.raw`{
	if account.$returns.err != _|_ if strings.Contains(account.$returns.err, "not found") {
		breakWorkflow: builtin.#Fail & {
			$params: message: "service account \(params.serviceAccountName.value) not found in namespace \(context.namespace): the vela-cli Job runs as it"
		}
	}
}`),
			job: cue(String.raw`kube.#Apply & {
	$params: value: {
		apiVersion: "batch/v1"
		kind:       "Job"
		metadata: {
			name: "\(context.name)-\(context.stepName)-\(context.stepSessionID)"
			// The Application's namespace, whatever service account is named: the Job
			// runs with what an account of that name there may do.
			namespace: context.namespace
		}
		spec: {
			backoffLimit: 3
			template: {
				metadata: labels: "workflow.oam.dev/step-name": "\(context.name)-\(context.stepName)"
				spec: {
					containers: [{
						name:         "\(context.name)-\(context.stepName)-\(context.stepSessionID)-job"
						image:        params.image.value
						command:      params.command.value
						volumeMounts: mountsArray
					}]
					restartPolicy:      "Never"
					serviceAccountName: params.serviceAccountName.value
					volumes:            deDupVolumesArray
				}
			}
		}
	}
}`),
			log: cue("#StepLog"),
			fail: cue(String.raw`{
	if job.$returns.value.status != _|_ if job.$returns.value.status.failed != _|_ {
		if job.$returns.value.status.failed > 2 {
			breakWorkflow: builtin.#Fail & {
				$params: message: "failed to execute vela command"
			}
		}
	}
}`),
			wait: cue("#Succeeded \u0026 {#job: job}"),
		},
	},
}));
