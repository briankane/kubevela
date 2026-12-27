"""vela-cli, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt, list_of, string
from vela_definitions.define import (If, Let, add, and_, any_type, call, context, decl, def_, eq, gt, hidden, int_type,
                                     list_for, list_for_kv, list_type, local, lt, marked, obj_for_kv, one_of, only_if,
                                     optional, param_of, param_refs, spread, string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import job, service_account
from vela_definitions.stdlib import strings
from vela_definitions.k8s import JobRef, ServiceAccountRef
from vela_definitions.providers import BuiltinConditionalWait, BuiltinFail, BuiltinFailParams, KubeApply, KubeApplyParamsOf, KubeRead, KubeReadParamsOf, UtilLog, UtilLogParams

p = param_refs()
ctx = context()
stepLog = def_("StepLog")
succeeded = def_("Succeeded")
job_ = def_("job")
ignore = hidden("ignore")
account = KubeRead.of(ServiceAccountRef).result("account")
deDupVolumesArray = local("deDupVolumesArray")
hostPaths = local("hostPaths")
job__ = KubeApply.of(JobRef).result("job")
mountsArray = local("mountsArray")
secrets = local("secrets")
volumesList = local("volumesList")

print(define_workflow_step(
	"vela-cli",
	imports=["vela/builtin", "vela/kube", "vela/util"],
	helpers={
		# #Succeeded waits until the Job applied as job has a succeeded pod.
		succeeded: {
			job_: any_type,
			**spread(BuiltinConditionalWait.with_({
				If(job_["$returns"].value.status.is_set()): {
					If(job_["$returns"].value.status.succeeded.is_set()): {
						"$params": {
							"continue": gt(job_["$returns"].value.status.succeeded, 0),
						},
					},
				},
			})),
		},
		# #StepLog streams the logs of the pods labelled with the step's name.
		stepLog: call(UtilLog, UtilLogParams(
			source={
				"resources": [
					{
						"labelSelector": {
							"workflow.oam.dev/step-name": fmt("{}-{}", ctx.name, ctx.stepName),
						},
					},
				],
			},
		)),
	},
	description="Run a vela command",
	params=decl({
		"command": list_of(string()).describe("Specify the vela command"),
		"image": string().describe("Specify the image").default("oamdev/vela-cli:v1.12.0-alpha.2"),
		"serviceAccountName": string().describe("The service account the Job runs as, in the Application's namespace").default("default"),
		"storage": param_of({
	optional("secret"): marked(list_type({
		"name": string_type,
		"mountPath": string_type,
		optional("subPath"): marked(string_type).comment("+ui:advanced"),
		"defaultMode": marked(int_type.default(420)).comment("+ui:advanced"),
		"secretName": string_type,
		optional("items"): marked(list_type({
			"key": string_type,
			"path": string_type,
			"mode": int_type.default(511),
		})).comment("+ui:advanced"),
	})).usage("Mount Secret type storage"),
	optional("hostPath"): marked(list_type({
		"name": string_type,
		"path": string_type,
		"mountPath": string_type,
		"type": one_of("DirectoryOrCreate", "FileOrCreate", "File", "Socket", "CharDevice", "BlockDevice").default("Directory"),
	})).usage("Declare host path type storage"),
}).optional(),
	}),
	category="Scripts \u0026 Commands",
	idempotent=False,
	run={
		Let("secrets"): [
			only_if(p.storage.is_set(), only_if(p.storage.secret.is_set(), list_for(p.storage.secret, lambda secret: secret))),
		],
		Let("hostPaths"): [
			only_if(p.storage.is_set(), only_if(p.storage.hostPath.is_set(), list_for(p.storage.hostPath, lambda hostPath: hostPath))),
		],
		"mountsArray": [
			list_for(secrets, lambda secret: {
					"name": add("secret-", secret.name),
					"mountPath": secret.mountPath,
					If(secret.subPath.is_set()): {
						"subPath": secret.subPath,
					},
				}),
			list_for(hostPaths, lambda hostPath: {
					"name": add("hostpath-", hostPath.name),
					"mountPath": hostPath.mountPath,
				}),
		],
		"volumesList": [
			list_for(secrets, lambda secret: {
					"name": add("secret-", secret.name),
					"secret": {
						"defaultMode": secret.defaultMode,
						"secretName": secret.secretName,
						If(secret.items.is_set()): {
							"items": secret.items,
						},
					},
				}),
			list_for(hostPaths, lambda hostPath: {
					"name": add("hostpath-", hostPath.name),
					"hostPath": {
						"path": hostPath.path,
						"type": hostPath.type,
					},
				}),
		],
		"deDupVolumesArray": list_for(list_for_kv(volumesList, lambda key_, volumesList2: {
				**spread(obj_for_kv(volumesList, lambda key2, volumesList3: only_if(and_(lt(key2, key_), eq(volumesList2.name, volumesList3.name)), {
						ignore: True,
					}))),
				**spread(volumesList2),
			}), lambda item: only_if(item["_ignore"].is_unset(), item)),
		# The Job runs as this account in the Application's namespace. Without it the Job creates no
		# pod and never finishes, so the step fails at once instead. Any other read error (a requester
		# who may not get service accounts) leaves the check to the Job itself.
		"account": call(KubeRead.of(ServiceAccountRef), KubeReadParamsOf(
			value=service_account({
				"metadata": {
					"name": p.serviceAccountName,
					"namespace": ctx.namespace,
				},
			}),
		)),
		"noAccount": {
			If(account.returns().err.is_set()): {
				If(strings.contains(account.returns().err, "not found")): {
					"breakWorkflow": call(BuiltinFail, BuiltinFailParams(
						message=fmt("service account {} not found in namespace {}: the vela-cli Job runs as it", p.serviceAccountName, ctx.namespace),
					)),
				},
			},
		},
		"job": call(KubeApply.of(JobRef), KubeApplyParamsOf(
			value=job({
				"metadata": {
					"name": fmt("{}-{}-{}", ctx.name, ctx.stepName, ctx.stepSessionID),
					# The Application's namespace, whatever service account is named: the Job
					# runs with what an account of that name there may do.
					"namespace": ctx.namespace,
				},
				"spec": {
					"backoffLimit": 3,
					"template": {
						"metadata": {
							"labels": {
								"workflow.oam.dev/step-name": fmt("{}-{}", ctx.name, ctx.stepName),
							},
						},
						"spec": {
							"containers": [
								{
									"name": fmt("{}-{}-{}-job", ctx.name, ctx.stepName, ctx.stepSessionID),
									"image": p.image,
									"command": p.command,
									"volumeMounts": mountsArray,
								},
							],
							"restartPolicy": "Never",
							"serviceAccountName": p.serviceAccountName,
							"volumes": deDupVolumesArray,
						},
					},
				},
			}),
		)),
		"log": stepLog,
		"fail": {
			If(job__.returns().value.status.is_set()): {
				If(job__.returns().value.status.failed.is_set()): {
					If(gt(job__.returns().value.status.failed, 2)): {
						"breakWorkflow": call(BuiltinFail, BuiltinFailParams(
							message="failed to execute vela command",
						)),
					},
				},
			},
		},
		"wait": succeeded.with_({
			job_: job__,
		}),
	},
))
