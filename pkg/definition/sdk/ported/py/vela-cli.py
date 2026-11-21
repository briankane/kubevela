"""vela-cli, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"vela-cli",
	{
		"description": "Run a vela command",
		"category": "Scripts \u0026 Commands",
		"params": decl({
			"command": list_of(string()).describe("Specify the vela command"),
			"image": string().describe("Specify the image").default("oamdev/vela-cli:v1.6.4"),
			"serviceAccountName": string().describe("The service account the Job runs as, in the Application's namespace").default("default"),
			"storage": cue_type(r'''{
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
}''').optional(),
		}),
		"run": {
			Let("secrets"): cue("[if params.storage.value != _|_ if params.storage.value.secret != _|_ for v in params.storage.value.secret {v}]"),
			Let("hostPaths"): cue("[if params.storage.value != _|_ if params.storage.value.hostPath != _|_ for v in params.storage.value.hostPath {v}]"),
			"mountsArray": [
				each(For("v", cue("secrets")), {
					"name": cue("\"secret-\" + v.name"),
					"mountPath": cue("v.mountPath"),
					If(cue("v.subPath").is_set()): {
						"subPath": cue("v.subPath"),
					},
				}),
				each(For("v", cue("hostPaths")), {
					"name": cue("\"hostpath-\" + v.name"),
					"mountPath": cue("v.mountPath"),
				}),
			],
			"volumesList": [
				each(For("v", cue("secrets")), {
					"name": cue("\"secret-\" + v.name"),
					"secret": {
						"defaultMode": cue("v.defaultMode"),
						"secretName": cue("v.secretName"),
						If(cue("v.items").is_set()): {
							"items": cue("v.items"),
						},
					},
				}),
				each(For("v", cue("hostPaths")), {
					"name": cue("\"hostpath-\" + v.name"),
					"hostPath": {
						"path": cue("v.path"),
						"type": cue("v.type"),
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
			"account": all_of(cue("kube.#Read"), {
				"$params": {
					"value": {
						"apiVersion": "v1",
						"kind": "ServiceAccount",
						"metadata": {
							"name": p.serviceAccountName,
							"namespace": ctx.namespace,
						},
					},
				},
			}),
			"noAccount": {
				Clause("if account.$returns.err != _|_ if strings.Contains(account.$returns.err, \"not found\")"): {
					"breakWorkflow": all_of(cue("builtin.#Fail"), {
						"$params": {
							"message": cue("\"service account \\(params.serviceAccountName.value) not found in namespace \\(context.namespace): the vela-cli Job runs as it\""),
						},
					}),
				},
			},
			"job": all_of(cue("kube.#Apply"), {
				"$params": {
					"value": {
						"apiVersion": "batch/v1",
						"kind": "Job",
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
											"volumeMounts": cue("mountsArray"),
										},
									],
									"restartPolicy": "Never",
									"serviceAccountName": p.serviceAccountName,
									"volumes": cue("deDupVolumesArray"),
								},
							},
						},
					},
				},
			}),
			"log": cue("#StepLog"),
			"fail": {
				Clause("if job.$returns.value.status != _|_ if job.$returns.value.status.failed != _|_"): {
					If(cue("job.$returns.value.status.failed \u003e 2")): {
						"breakWorkflow": all_of(cue("builtin.#Fail"), {
							"$params": {
								"message": "failed to execute vela command",
							},
						}),
					},
				},
			},
			"wait": all_of(cue("#Succeeded"), {
				"#job": cue("job"),
			}),
		},
	},
	imports=["strings", "vela/builtin", "vela/kube", "vela/util"],
	prelude={
		# #Succeeded waits until the Job applied as job has a succeeded pod.
		"#Succeeded": cue(r'''{
	#job: _
	builtin.#ConditionalWait & {
		if #job.$returns.value.status != _|_ if #job.$returns.value.status.succeeded != _|_ {
			$params: continue: #job.$returns.value.status.succeeded > 0
		}
	}
}'''),
		# #StepLog streams the logs of the pods labelled with the step's name.
		"#StepLog": all_of(cue("util.#Log"), {
			"$params": {
				"source": {
					"resources": [
						{
							"labelSelector": {
								"workflow.oam.dev/step-name": cue("\"\\(context.name)-\\(context.stepName)\""),
							},
						},
					],
				},
			},
		}),
	},
))
