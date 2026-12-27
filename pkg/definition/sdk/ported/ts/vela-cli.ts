// vela-cli, generated from its CUE by structured.GenerateSDK.
import { add, and, anyType, call, cast, context, decl, def, eq, fmt, gt, hidden, If, intType, Let, listFor, listForKV, listType, local, lt, marked, objForKV, oneOf, onlyIf, optional, paramOf, paramRefs, spread, stringType, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { job, serviceAccount } from "../../ts/kinds";
import { strings } from "../../ts/stdlib";
import type { Job, ServiceAccount } from "../../ts/k8s";
import { builtin, kube, util } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const stepLog = def("StepLog");
const succeeded = def("Succeeded");
const job_ = def("job");
const ignore = hidden("ignore");
const account = kube.Read.of<ServiceAccount>().result("account");
const deDupVolumesArray = local("deDupVolumesArray");
const hostPaths = local("hostPaths");
const job__ = kube.Apply.of<Job>().result("job");
const mountsArray = local("mountsArray");
const secrets = local("secrets");
const volumesList = local("volumesList");

console.log(defineWorkflowStep({
	name: "vela-cli",
	imports: ["vela/builtin", "vela/kube", "vela/util"],
	helpers: {
		// #Succeeded waits until the Job applied as job has a succeeded pod.
		[succeeded]: {
			[job_]: anyType,
			...spread(builtin.ConditionalWait.with({
				[If(job_.$returns.value.status.isSet())]: {
					[If(job_.$returns.value.status.succeeded.isSet())]: {
						$params: {
							continue: gt(job_.$returns.value.status.succeeded, 0),
						},
					},
				},
			})),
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
	params: decl({
		"command": t.list(t.string()).describe("Specify the vela command"),
		"image": t.string().describe("Specify the image").default("oamdev/vela-cli:v1.12.0-alpha.2"),
		"serviceAccountName": t.string().describe("The service account the Job runs as, in the Application's namespace").default("default"),
		"storage": paramOf({
	[optional("secret")]: marked(listType({
		name: stringType,
		mountPath: stringType,
		[optional("subPath")]: marked(stringType).comment("+ui:advanced"),
		defaultMode: marked(intType.default(420)).comment("+ui:advanced"),
		secretName: stringType,
		[optional("items")]: marked(listType({
			key: stringType,
			path: stringType,
			mode: intType.default(511),
		})).comment("+ui:advanced"),
	})).usage("Mount Secret type storage"),
	[optional("hostPath")]: marked(listType({
		name: stringType,
		path: stringType,
		mountPath: stringType,
		type: oneOf("DirectoryOrCreate", "FileOrCreate", "File", "Socket", "CharDevice", "BlockDevice").default("Directory"),
	})).usage("Declare host path type storage"),
}).optional(),
	}),
	category: "Scripts \u0026 Commands",
	idempotent: false,
	run: {
		[Let("secrets")]: [
			onlyIf(p.storage.isSet(), onlyIf(p.storage.secret.isSet(), listFor(p.storage.secret, (secret) => secret))),
		],
		[Let("hostPaths")]: [
			onlyIf(p.storage.isSet(), onlyIf(p.storage.hostPath.isSet(), listFor(p.storage.hostPath, (hostPath) => hostPath))),
		],
		mountsArray: [
			listFor(secrets, (secret) => ({
					name: add("secret-", secret.name),
					mountPath: secret.mountPath,
					[If(secret.subPath.isSet())]: {
						subPath: secret.subPath,
					},
				})),
			listFor(hostPaths, (hostPath) => ({
					name: add("hostpath-", hostPath.name),
					mountPath: hostPath.mountPath,
				})),
		],
		volumesList: [
			listFor(secrets, (secret) => ({
					name: add("secret-", secret.name),
					secret: {
						defaultMode: secret.defaultMode,
						secretName: secret.secretName,
						[If(secret.items.isSet())]: {
							items: secret.items,
						},
					},
				})),
			listFor(hostPaths, (hostPath) => ({
					name: add("hostpath-", hostPath.name),
					hostPath: {
						path: hostPath.path,
						type: hostPath.type,
					},
				})),
		],
		deDupVolumesArray: listFor(listForKV(volumesList, (key_, volumesList2) => ({
				...spread(objForKV(volumesList, (key2, volumesList3) => onlyIf(and(lt(key2, key_), eq(volumesList2.name, volumesList3.name)), {
						[ignore]: true,
					}))),
				...spread(volumesList2),
			})), (item) => onlyIf(item._ignore.isUnset(), item)),
		// The Job runs as this account in the Application's namespace. Without it the Job creates no
		// pod and never finishes, so the step fails at once instead. Any other read error (a requester
		// who may not get service accounts) leaves the check to the Job itself.
		account: call(kube.Read.of<ServiceAccount>(), {
			value: cast<ServiceAccount>(serviceAccount({
				metadata: {
					name: p.serviceAccountName,
					namespace: ctx.namespace,
				},
			})),
		}),
		noAccount: {
			[If(account.returns().err.isSet())]: {
				[If(strings.contains(account.returns().err, "not found"))]: {
					breakWorkflow: call(builtin.Fail, {
						message: fmt`service account ${p.serviceAccountName} not found in namespace ${ctx.namespace}: the vela-cli Job runs as it`,
					}),
				},
			},
		},
		job: call(kube.Apply.of<Job>(), {
			value: cast<Job>(job({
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
			})),
		}),
		log: stepLog,
		fail: {
			[If(job__.returns().value.status.isSet())]: {
				[If(job__.returns().value.status.failed.isSet())]: {
					[If(gt(job__.returns().value.status.failed, 2))]: {
						breakWorkflow: call(builtin.Fail, {
							message: "failed to execute vela command",
						}),
					},
				},
			},
		},
		wait: succeeded.with({
			[job_]: job__,
		}),
	},
}));
