"""vela-cli, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, def_,
                                     each, eq, int_type, list_type, local, ne, not_, one_of, optional, or_, param_of,
                                     param_refs, raw_param, string_type, usage)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import job, service_account
from vela_definitions.providers import BuiltinFail, BuiltinFailParams, KubeApply, KubeApplyParams, KubeRead, KubeReadParams, UtilLog, UtilLogParams

p = param_refs()
ctx = context()
stepLog = def_("StepLog")
succeeded = def_("Succeeded")
job_ = def_("job")
deDupVolumesArray = local("deDupVolumesArray")
hostPaths = local("hostPaths")
job__ = local("job")
mountsArray = local("mountsArray")
secrets = local("secrets")
v = local("v")

print(define_workflow_step(
	"vela-cli",
	imports=["strings", "vela/builtin", "vela/kube", "vela/util"],
	helpers={
		# #Succeeded waits until the Job applied as job has a succeeded pod.
		succeeded: cue(r'''{
	#job: _
	builtin.#ConditionalWait & {
		if #job.$returns.value.status != _|_ if #job.$returns.value.status.succeeded != _|_ {
			$params: continue: #job.$returns.value.status.succeeded > 0
		}
	}
}'''),
		# #StepLog streams the logs of the pods labelled with the step's name.
		stepLog: call(UtilLog, UtilLogParams(
			source={
				"resources": [
					{
						"labelSelector": {
							"workflow.oam.dev/step-name": cue("\"\\(context.name)-\\(context.stepName)\""),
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
		Let("secrets"): cue("[if params.storage.value != _|_ if params.storage.value.secret != _|_ for v in params.storage.value.secret {v}]"),
		Let("hostPaths"): cue("[if params.storage.value != _|_ if params.storage.value.hostPath != _|_ for v in params.storage.value.hostPath {v}]"),
		"mountsArray": [
			each(For("v", secrets), {
				"name": cue("\"secret-\" + v.name"),
				"mountPath": v.mountPath,
				If(v.subPath.is_set()): {
					"subPath": v.subPath,
				},
			}),
			each(For("v", hostPaths), {
				"name": cue("\"hostpath-\" + v.name"),
				"mountPath": v.mountPath,
			}),
		],
		"volumesList": [
			each(For("v", secrets), {
				"name": cue("\"secret-\" + v.name"),
				"secret": {
					"defaultMode": v.defaultMode,
					"secretName": v.secretName,
					If(v.items.is_set()): {
						"items": v.items,
					},
				},
			}),
			each(For("v", hostPaths), {
				"name": cue("\"hostpath-\" + v.name"),
				"hostPath": {
					"path": v.path,
					"type": v.type,
				},
			}),
		],
		"deDupVolumesArray": cue(r'''[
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
]'''),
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
			Clause("if account.$returns.err != _|_ if strings.Contains(account.$returns.err, \"not found\")"): {
				"breakWorkflow": call(BuiltinFail, BuiltinFailParams(
					message=cue("\"service account \\(params.serviceAccountName.value) not found in namespace \\(context.namespace): the vela-cli Job runs as it\""),
				)),
			},
		},
		"job": call(KubeApply, KubeApplyParams(
			value=job({
				"metadata": {
					"name": cue("\"\\(context.name)-\\(context.stepName)-\\(context.stepSessionID)\""),
					# The Application's namespace, whatever service account is named: the Job
					# runs with what an account of that name there may do.
					"namespace": ctx.namespace,
				},
				"spec": {
					"backoffLimit": 3,
					"template": {
						"metadata": {
							"labels": {
								"workflow.oam.dev/step-name": cue("\"\\(context.name)-\\(context.stepName)\""),
							},
						},
						"spec": {
							"containers": [
								{
									"name": cue("\"\\(context.name)-\\(context.stepName)-\\(context.stepSessionID)-job\""),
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
			Clause("if job.$returns.value.status != _|_ if job.$returns.value.status.failed != _|_"): {
				If(cue("job.$returns.value.status.failed \u003e 2")): {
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
