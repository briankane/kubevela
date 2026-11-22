// vela-cli, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** velaCli publishes vela-cli. */
fun velaCli(): String = define(
	kind = "workflow-step",
	name = "vela-cli",
	imports = listOf("strings", "vela/builtin", "vela/kube", "vela/util"),
	helpers = obj(
		// #Succeeded waits until the Job applied as job has a succeeded pod.
		"#Succeeded" to cue("{\n\t#job: _\n\tbuiltin.#ConditionalWait & {\n\t\tif #job.\$returns.value.status != _|_ if #job.\$returns.value.status.succeeded != _|_ {\n\t\t\t\$params: continue: #job.\$returns.value.status.succeeded > 0\n\t\t}\n\t}\n}"),
		// #StepLog streams the logs of the pods labelled with the step's name.
		"#StepLog" to call(UtilLog, UtilLogParams(
			source = As<Any?>(obj(
				"resources" to arr(
					obj(
						"labelSelector" to obj(
							"workflow.oam.dev/step-name" to cue("\"\\(context.name)-\\(context.stepName)\""),
						),
					),
				),
			)),
		)),
	),
	spec = obj(
		"description" to "Run a vela command",
		"category" to "Scripts & Commands",
		"params" to decl(obj(
			"command" to t.list(t.string()).describe("Specify the vela command"),
			"image" to t.string().describe("Specify the image").default("oamdev/vela-cli:v1.6.4"),
			"serviceAccountName" to t.string().describe("The service account the Job runs as, in the Application's namespace").default("default"),
			"storage" to t.cue("""{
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
}""").optional(),
		)),
		"run" to obj(
			Let("secrets") to cue("[if params.storage.value != _|_ if params.storage.value.secret != _|_ for v in params.storage.value.secret {v}]"),
			Let("hostPaths") to cue("[if params.storage.value != _|_ if params.storage.value.hostPath != _|_ for v in params.storage.value.hostPath {v}]"),
			"mountsArray" to arr(
				each(For("v", cue("secrets")), obj(
					"name" to cue("\"secret-\" + v.name"),
					"mountPath" to cue("v.mountPath"),
					If(cue("v.subPath").isSet()) to obj(
						"subPath" to cue("v.subPath"),
					),
				)),
				each(For("v", cue("hostPaths")), obj(
					"name" to cue("\"hostpath-\" + v.name"),
					"mountPath" to cue("v.mountPath"),
				)),
			),
			"volumesList" to arr(
				each(For("v", cue("secrets")), obj(
					"name" to cue("\"secret-\" + v.name"),
					"secret" to obj(
						"defaultMode" to cue("v.defaultMode"),
						"secretName" to cue("v.secretName"),
						If(cue("v.items").isSet()) to obj(
							"items" to cue("v.items"),
						),
					),
				)),
				each(For("v", cue("hostPaths")), obj(
					"name" to cue("\"hostpath-\" + v.name"),
					"hostPath" to obj(
						"path" to cue("v.path"),
						"type" to cue("v.type"),
					),
				)),
			),
			"deDupVolumesArray" to cue("""[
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
]"""),
			// The Job runs as this account in the Application's namespace. Without it the Job creates no
			// pod and never finishes, so the step fails at once instead. Any other read error (a requester
			// who may not get service accounts) leaves the check to the Job itself.
			"account" to call(KubeRead, KubeReadParams(
				value = As<Map<String, Val<Any?>>>(obj(
					"apiVersion" to "v1",
					"kind" to "ServiceAccount",
					"metadata" to obj(
						"name" to p("serviceAccountName"),
						"namespace" to ctx["namespace"],
					),
				)),
			)),
			"noAccount" to obj(
				Clause("if account.\$returns.err != _|_ if strings.Contains(account.\$returns.err, \"not found\")") to obj(
					"breakWorkflow" to call(BuiltinFail, BuiltinFailParams(
						message = cue("\"service account \\(params.serviceAccountName.value) not found in namespace \\(context.namespace): the vela-cli Job runs as it\""),
					)),
				),
			),
			"job" to call(KubeApply, KubeApplyParams(
				value = As<Map<String, Val<Any?>>>(obj(
					"apiVersion" to "batch/v1",
					"kind" to "Job",
					"metadata" to obj(
						"name" to cue("\"\\(context.name)-\\(context.stepName)-\\(context.stepSessionID)\""),
						// The Application's namespace, whatever service account is named: the Job
						// runs with what an account of that name there may do.
						"namespace" to ctx["namespace"],
					),
					"spec" to obj(
						"backoffLimit" to 3,
						"template" to obj(
							"metadata" to obj(
								"labels" to obj(
									"workflow.oam.dev/step-name" to cue("\"\\(context.name)-\\(context.stepName)\""),
								),
							),
							"spec" to obj(
								"containers" to arr(
									obj(
										"name" to cue("\"\\(context.name)-\\(context.stepName)-\\(context.stepSessionID)-job\""),
										"image" to p("image"),
										"command" to p("command"),
										"volumeMounts" to cue("mountsArray"),
									),
								),
								"restartPolicy" to "Never",
								"serviceAccountName" to p("serviceAccountName"),
								"volumes" to cue("deDupVolumesArray"),
							),
						),
					),
				)),
			)),
			"log" to cue("#StepLog"),
			"fail" to obj(
				Clause("if job.\$returns.value.status != _|_ if job.\$returns.value.status.failed != _|_") to obj(
					If(cue("job.\$returns.value.status.failed > 2")) to obj(
						"breakWorkflow" to call(BuiltinFail, BuiltinFailParams(
							message = v<String>("failed to execute vela command"),
						)),
					),
				),
			),
			"wait" to all(cue("#Succeeded"), obj(
				"#job" to cue("job"),
			)),
		),
	),
)
