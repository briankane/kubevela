"""vela-cli, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, add, all_of, and_, any_type, call, clauses,
                                     context, cue, decl, def_, each, embed, eq, gt, hidden, int_type, list_type, local,
                                     lt, ne, not_, one_of, optional, or_, param_of, param_refs, raw_param, string_type,
                                     usage)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import job, service_account
from vela_definitions.stdlib import strings
from vela_definitions.providers import BuiltinConditionalWait, BuiltinFail, BuiltinFailParams, KubeApply, KubeApplyParams, KubeRead, KubeReadParams, UtilLog, UtilLogParams

p = param_refs()
ctx = context()
stepLog = def_("StepLog")
succeeded = def_("Succeeded")
job_ = def_("job")
ignore = hidden("ignore")
account = local("account")
deDupVolumesArray = local("deDupVolumesArray")
hostPaths = local("hostPaths")
i = local("i")
j = local("j")
job__ = local("job")
mountsArray = local("mountsArray")
secrets = local("secrets")
v = local("v")
val = local("val")
vi = local("vi")
vj = local("vj")
volumesList = local("volumesList")

print(define_workflow_step(
	"vela-cli",
	imports=["vela/builtin", "vela/kube", "vela/util"],
	helpers={
		# #Succeeded waits until the Job applied as job has a succeeded pod.
		succeeded: {
			job_: any_type,
			embed(): all_of(BuiltinConditionalWait, {
				clauses(If(job_["$returns"].value.status.is_set()), If(job_["$returns"].value.status.succeeded.is_set())): {
					"$params": {
						"continue": gt(job_["$returns"].value.status.succeeded, 0),
					},
				},
			}),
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
	category="Scripts \u0026 Commands",
	params=decl({
		"command": list_of(string()).describe("Specify the vela command"),
		"image": string().describe("Specify the image").default("oamdev/vela-cli:v1.6.4"),
		"serviceAccountName": string().describe("The service account the Job runs as, in the Application's namespace").default("default"),
		"storage": param_of({
	Doc(optional("secret")): usage("Mount Secret type storage"),
	optional("secret"): list_type({
		"name": string_type,
		"mountPath": string_type,
		optional("subPath"): string_type,
		"defaultMode": int_type.default(420),
		"secretName": string_type,
		optional("items"): list_type({
			"key": string_type,
			"path": string_type,
			"mode": int_type.default(511),
		}),
	}),
	Doc(optional("hostPath")): usage("Declare host path type storage"),
	optional("hostPath"): list_type({
		"name": string_type,
		"path": string_type,
		"mountPath": string_type,
		"type": one_of("DirectoryOrCreate", "FileOrCreate", "File", "Socket", "CharDevice", "BlockDevice").default("Directory"),
	}),
}).optional(),
	}),
	run={
		Let("secrets"): [
			each(clauses(If(p.storage.is_set()), If(p.storage.secret.is_set()), For("v", p.storage.secret)), v),
		],
		Let("hostPaths"): [
			each(clauses(If(p.storage.is_set()), If(p.storage.hostPath.is_set()), For("v", p.storage.hostPath)), v),
		],
		"mountsArray": [
			each(For("v", secrets), {
				"name": add("secret-", v.name),
				"mountPath": v.mountPath,
				If(v.subPath.is_set()): {
					"subPath": v.subPath,
				},
			}),
			each(For("v", hostPaths), {
				"name": add("hostpath-", v.name),
				"mountPath": v.mountPath,
			}),
		],
		"volumesList": [
			each(For("v", secrets), {
				"name": add("secret-", v.name),
				"secret": {
					"defaultMode": v.defaultMode,
					"secretName": v.secretName,
					If(v.items.is_set()): {
						"items": v.items,
					},
				},
			}),
			each(For("v", hostPaths), {
				"name": add("hostpath-", v.name),
				"hostPath": {
					"path": v.path,
					"type": v.type,
				},
			}),
		],
		"deDupVolumesArray": [
			each(clauses(For("val", [
				each(For("i, vi", volumesList), {
					clauses(For("j, vj", volumesList), If(and_(lt(j, i), eq(vi.name, vj.name)))): {
						ignore: True,
					},
					embed(): vi,
				}),
			]), If(not_(val["_ignore"].is_set()))), val),
		],
		# The Job runs as this account in the Application's namespace. Without it the Job creates no
		# pod and never finishes, so the step fails at once instead. Any other read error (a requester
		# who may not get service accounts) leaves the check to the Job itself.
		"account": call(KubeRead, KubeReadParams(
			value=service_account({
				"metadata": {
					"name": p.serviceAccountName,
					"namespace": ctx.namespace,
				},
			}),
		)),
		"noAccount": {
			clauses(If(account["$returns"].err.is_set()), If(strings.contains(account["$returns"].err, "not found"))): {
				"breakWorkflow": call(BuiltinFail, BuiltinFailParams(
					message=fmt("service account {} not found in namespace {}: the vela-cli Job runs as it", p.serviceAccountName, ctx.namespace),
				)),
			},
		},
		"job": call(KubeApply, KubeApplyParams(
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
			clauses(If(job__["$returns"].value.status.is_set()), If(job__["$returns"].value.status.failed.is_set())): {
				If(gt(job__["$returns"].value.status.failed, 2)): {
					"breakWorkflow": call(BuiltinFail, BuiltinFailParams(
						message="failed to execute vela command",
					)),
				},
			},
		},
		"wait": all_of(succeeded, {
			job_: job__,
		}),
	},
))
