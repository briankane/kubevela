// vela-cli, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, intType, Let, listType, local, ne, not, oneOf, optional, or, paramOf, paramRefs, rawParam, stringType, t, usage } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { job, serviceAccount } from "../../ts/kinds";
import { builtin, kube, util } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const stepLog = def("StepLog");
const succeeded = def("Succeeded");
const job_ = def("job");
const deDupVolumesArray = local("deDupVolumesArray");
const hostPaths = local("hostPaths");
const job__ = local("job");
const mountsArray = local("mountsArray");
const secrets = local("secrets");
const v = local("v");

console.log(defineWorkflowStep({
	name: "vela-cli",
	imports: ["strings", "vela/builtin", "vela/kube", "vela/util"],
	helpers: {
		// #Succeeded waits until the Job applied as job has a succeeded pod.
		[succeeded]: cue(String.raw`{
	#job: _
	builtin.#ConditionalWait & {
		if #job.$returns.value.status != _|_ if #job.$returns.value.status.succeeded != _|_ {
			$params: continue: #job.$returns.value.status.succeeded > 0
		}
	}
}`),
		// #StepLog streams the logs of the pods labelled with the step's name.
		[stepLog]: call(util.Log, {
			source: {
				resources: [
					{
						labelSelector: {
							"workflow.oam.dev/step-name": cue("\"\\(context.name)-\\(context.stepName)\""),
						},
					},
				],
			},
		}),
	},
	description: "Run a vela command",
	category: "Scripts \u0026 Commands",
	params: decl({
		"command": t.list(t.string()).describe("Specify the vela command"),
		"image": t.string().describe("Specify the image").default("oamdev/vela-cli:v1.6.4"),
		"serviceAccountName": t.string().describe("The service account the Job runs as, in the Application's namespace").default("default"),
		"storage": paramOf({
	[Doc(optional("secret"))]: usage("Mount Secret type storage"),
	[optional("secret")]: listType({
		name: stringType,
		mountPath: stringType,
		[optional("subPath")]: stringType,
		defaultMode: intType.default(420),
		secretName: stringType,
		[optional("items")]: listType({
			key: stringType,
			path: stringType,
			mode: intType.default(511),
		}),
	}),
	[Doc(optional("hostPath"))]: usage("Declare host path type storage"),
	[optional("hostPath")]: listType({
		name: stringType,
		path: stringType,
		mountPath: stringType,
		type: oneOf("DirectoryOrCreate", "FileOrCreate", "File", "Socket", "CharDevice", "BlockDevice").default("Directory"),
	}),
}).optional(),
	}),
	run: {
		[Let("secrets")]: cue("[if params.storage.value != _|_ if params.storage.value.secret != _|_ for v in params.storage.value.secret {v}]"),
		[Let("hostPaths")]: cue("[if params.storage.value != _|_ if params.storage.value.hostPath != _|_ for v in params.storage.value.hostPath {v}]"),
		mountsArray: [
			each(For("v", secrets), {
				name: cue("\"secret-\" + v.name"),
				mountPath: v.mountPath,
				[If(v.subPath.isSet())]: {
					subPath: v.subPath,
				},
			}),
			each(For("v", hostPaths), {
				name: cue("\"hostpath-\" + v.name"),
				mountPath: v.mountPath,
			}),
		],
		volumesList: [
			each(For("v", secrets), {
				name: cue("\"secret-\" + v.name"),
				secret: {
					defaultMode: v.defaultMode,
					secretName: v.secretName,
					[If(v.items.isSet())]: {
						items: v.items,
					},
				},
			}),
			each(For("v", hostPaths), {
				name: cue("\"hostpath-\" + v.name"),
				hostPath: {
					path: v.path,
					type: v.type,
				},
			}),
		],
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
		// The Job runs as this account in the Application's namespace. Without it the Job creates no
		// pod and never finishes, so the step fails at once instead. Any other read error (a requester
		// who may not get service accounts) leaves the check to the Job itself.
		account: call(kube.Read, {
			value: serviceAccount({
				metadata: {
					name: p.serviceAccountName,
					namespace: ctx.namespace,
				},
			}),
		}),
		noAccount: {
			[Clause("if account.$returns.err != _|_ if strings.Contains(account.$returns.err, \"not found\")")]: {
				breakWorkflow: call(builtin.Fail, {
					message: cue("\"service account \\(params.serviceAccountName.value) not found in namespace \\(context.namespace): the vela-cli Job runs as it\""),
				}),
			},
		},
		job: call(kube.Apply, {
			value: job({
				metadata: {
					name: cue("\"\\(context.name)-\\(context.stepName)-\\(context.stepSessionID)\""),
					// The Application's namespace, whatever service account is named: the Job
					// runs with what an account of that name there may do.
					namespace: ctx.namespace,
				},
				spec: {
					backoffLimit: 3,
					template: {
						metadata: {
							labels: {
								"workflow.oam.dev/step-name": cue("\"\\(context.name)-\\(context.stepName)\""),
							},
						},
						spec: {
							containers: [
								{
									name: cue("\"\\(context.name)-\\(context.stepName)-\\(context.stepSessionID)-job\""),
									image: p.image,
									command: p.command,
									volumeMounts: mountsArray,
								},
							],
							restartPolicy: "Never",
							serviceAccountName: p.serviceAccountName,
							volumes: deDupVolumesArray,
						},
					},
				},
			}),
		}),
		log: stepLog,
		fail: {
			[Clause("if job.$returns.value.status != _|_ if job.$returns.value.status.failed != _|_")]: {
				[If(cue("job.$returns.value.status.failed \u003e 2"))]: {
					breakWorkflow: call(builtin.Fail, {
						message: "failed to execute vela command",
					}),
				},
			},
		},
		wait: all(succeeded, {
			[job_]: job__,
		}),
	},
}));
