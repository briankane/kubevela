// vela-cli, generated from its CUE by structured.GenerateSDK.
import { add, all, and, anyType, call, Clause, clauses, context, cue, decl, def, Doc, each, embed, eq, fmt, For, gt, hidden, If, intType, Let, listType, local, lt, ne, not, oneOf, optional, or, paramOf, paramRefs, rawParam, stringType, t, usage } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { job, serviceAccount } from "../../ts/kinds";
import { strings } from "../../ts/stdlib";
import { builtin, kube, util } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const stepLog = def("StepLog");
const succeeded = def("Succeeded");
const job_ = def("job");
const ignore = hidden("ignore");
const account = local("account");
const deDupVolumesArray = local("deDupVolumesArray");
const hostPaths = local("hostPaths");
const i = local("i");
const j = local("j");
const job__ = local("job");
const mountsArray = local("mountsArray");
const secrets = local("secrets");
const v = local("v");
const val = local("val");
const vi = local("vi");
const vj = local("vj");
const volumesList = local("volumesList");

console.log(defineWorkflowStep({
	name: "vela-cli",
	imports: ["vela/builtin", "vela/kube", "vela/util"],
	helpers: {
		// #Succeeded waits until the Job applied as job has a succeeded pod.
		[succeeded]: {
			[job_]: anyType,
			[embed()]: all(builtin.ConditionalWait, {
				[clauses(If(job_.$returns.value.status.isSet()), If(job_.$returns.value.status.succeeded.isSet()))]: {
					$params: {
						continue: gt(job_.$returns.value.status.succeeded, 0),
					},
				},
			}),
		},
		// #StepLog streams the logs of the pods labelled with the step's name.
		[stepLog]: call(util.Log, {
			source: {
				resources: [
					{
						labelSelector: {
							"workflow.oam.dev/step-name": fmt`${ctx.name}-${ctx.stepName}`,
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
		[Let("secrets")]: [
			each(clauses(If(p.storage.isSet()), If(p.storage.secret.isSet()), For("v", p.storage.secret)), v),
		],
		[Let("hostPaths")]: [
			each(clauses(If(p.storage.isSet()), If(p.storage.hostPath.isSet()), For("v", p.storage.hostPath)), v),
		],
		mountsArray: [
			each(For("v", secrets), {
				name: add("secret-", v.name),
				mountPath: v.mountPath,
				[If(v.subPath.isSet())]: {
					subPath: v.subPath,
				},
			}),
			each(For("v", hostPaths), {
				name: add("hostpath-", v.name),
				mountPath: v.mountPath,
			}),
		],
		volumesList: [
			each(For("v", secrets), {
				name: add("secret-", v.name),
				secret: {
					defaultMode: v.defaultMode,
					secretName: v.secretName,
					[If(v.items.isSet())]: {
						items: v.items,
					},
				},
			}),
			each(For("v", hostPaths), {
				name: add("hostpath-", v.name),
				hostPath: {
					path: v.path,
					type: v.type,
				},
			}),
		],
		deDupVolumesArray: [
			each(clauses(For("val", [
				each(For("i, vi", volumesList), {
					[clauses(For("j, vj", volumesList), If(and(lt(j, i), eq(vi.name, vj.name))))]: {
						[ignore]: true,
					},
					[embed()]: vi,
				}),
			]), If(not(val._ignore.isSet()))), val),
		],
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
			[clauses(If(account.$returns.err.isSet()), If(strings.contains(account.$returns.err, "not found")))]: {
				breakWorkflow: call(builtin.Fail, {
					message: fmt`service account ${p.serviceAccountName} not found in namespace ${ctx.namespace}: the vela-cli Job runs as it`,
				}),
			},
		},
		job: call(kube.Apply, {
			value: job({
				metadata: {
					name: fmt`${ctx.name}-${ctx.stepName}-${ctx.stepSessionID}`,
					// The Application's namespace, whatever service account is named: the Job
					// runs with what an account of that name there may do.
					namespace: ctx.namespace,
				},
				spec: {
					backoffLimit: 3,
					template: {
						metadata: {
							labels: {
								"workflow.oam.dev/step-name": fmt`${ctx.name}-${ctx.stepName}`,
							},
						},
						spec: {
							containers: [
								{
									name: fmt`${ctx.name}-${ctx.stepName}-${ctx.stepSessionID}-job`,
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
			[clauses(If(job__.$returns.value.status.isSet()), If(job__.$returns.value.status.failed.isSet()))]: {
				[If(gt(job__.$returns.value.status.failed, 2))]: {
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
