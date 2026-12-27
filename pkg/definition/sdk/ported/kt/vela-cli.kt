// vela-cli, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*
import io.kubevela.definitions.k8s.*

private val stepLog = def("StepLog")
private val succeeded = def("Succeeded")
private val job_ = def("job")
private val ignore = hidden("ignore")
private val account = KubeRead.of(::ServiceAccountRef).result("account")
private val deDupVolumesArray = local("deDupVolumesArray")
private val hostPaths = local("hostPaths")
private val job__ = KubeApply.of(::JobRef).result("job")
private val mountsArray = local("mountsArray")
private val secrets = local("secrets")
private val volumesList = local("volumesList")

/** velaCli publishes vela-cli. */
fun velaCli(): String = defineWorkflowStep(
	name = "vela-cli",
	imports = listOf("vela/builtin", "vela/kube", "vela/util"),
	helpers = obj(
		// #Succeeded waits until the Job applied as job has a succeeded pod.
		succeeded to obj(
			job_ to anyType,
			spread(BuiltinConditionalWait.with(obj(
				If(job_["\$returns", "value", "status"].isSet()) to obj(
					If(job_["\$returns", "value", "status", "succeeded"].isSet()) to obj(
						"\$params" to obj(
							"continue" to gt(job_["\$returns", "value", "status", "succeeded"], 0),
						),
					),
				),
			))),
		),
		// #StepLog streams the logs of the pods labelled with the step's name.
		stepLog to call(UtilLog, UtilLogParams(
			source = As<Any?>(obj(
				"resources" to arr(
					obj(
						"labelSelector" to obj(
							"workflow.oam.dev/step-name" to fmt("{}-{}", ctx["name"], ctx["stepName"]),
						),
					),
				),
			)),
		)),
	),
	description = "Run a vela command",
	params = decl(obj(
		"command" to t.list(t.string()).describe("Specify the vela command"),
		"image" to t.string().describe("Specify the image").default("oamdev/vela-cli:v1.12.0-alpha.2"),
		"serviceAccountName" to t.string().describe("The service account the Job runs as, in the Application's namespace").default("default"),
		"storage" to paramOf(obj(
			optional("secret") to marked(listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				optional("subPath") to marked(stringType).comment("+ui:advanced"),
				"defaultMode" to marked(intType.default(420)).comment("+ui:advanced"),
				"secretName" to stringType,
				optional("items") to marked(listType(obj(
					"key" to stringType,
					"path" to stringType,
					"mode" to intType.default(511),
				))).comment("+ui:advanced"),
			))).usage("Mount Secret type storage"),
			optional("hostPath") to marked(listType(obj(
				"name" to stringType,
				"path" to stringType,
				"mountPath" to stringType,
				"type" to oneOf("DirectoryOrCreate", "FileOrCreate", "File", "Socket", "CharDevice", "BlockDevice").default("Directory"),
			))).usage("Declare host path type storage"),
		)).optional(),
	)),
	category = "Scripts & Commands",
	idempotent = false,
	run = obj(
		Let("secrets") to arr(
			onlyIf(p("storage").isSet(), onlyIf(p("storage")["secret"].isSet(), listFor(p("storage")["secret"], { secret -> secret }))),
		),
		Let("hostPaths") to arr(
			onlyIf(p("storage").isSet(), onlyIf(p("storage")["hostPath"].isSet(), listFor(p("storage")["hostPath"], { hostPath -> hostPath }))),
		),
		"mountsArray" to arr(
			listFor(secrets, { secret -> obj(
					"name" to add("secret-", secret["name"]),
					"mountPath" to secret["mountPath"],
					If(secret["subPath"].isSet()) to obj(
						"subPath" to secret["subPath"],
					),
				) }),
			listFor(hostPaths, { hostPath -> obj(
					"name" to add("hostpath-", hostPath["name"]),
					"mountPath" to hostPath["mountPath"],
				) }),
		),
		"volumesList" to arr(
			listFor(secrets, { secret -> obj(
					"name" to add("secret-", secret["name"]),
					"secret" to obj(
						"defaultMode" to secret["defaultMode"],
						"secretName" to secret["secretName"],
						If(secret["items"].isSet()) to obj(
							"items" to secret["items"],
						),
					),
				) }),
			listFor(hostPaths, { hostPath -> obj(
					"name" to add("hostpath-", hostPath["name"]),
					"hostPath" to obj(
						"path" to hostPath["path"],
						"type" to hostPath["type"],
					),
				) }),
		),
		"deDupVolumesArray" to listFor(listForKV(volumesList, { key_, volumesList2 -> obj(
				spread(objForKV(volumesList, { key2, volumesList3 -> onlyIf(and(lt(key2, key_), eq(volumesList2["name"], volumesList3["name"])), obj(
						ignore to true,
					)) })),
				spread(volumesList2),
			) }), { item -> onlyIf(item["_ignore"].isUnset(), item) }),
		// The Job runs as this account in the Application's namespace. Without it the Job creates no
		// pod and never finishes, so the step fails at once instead. Any other read error (a requester
		// who may not get service accounts) leaves the check to the Job itself.
		"account" to call(KubeRead.of(::ServiceAccountRef), KubeReadParamsOf<ServiceAccount>(
			value = As<ServiceAccount>(serviceAccount(obj(
				"metadata" to obj(
					"name" to p("serviceAccountName"),
					"namespace" to ctx["namespace"],
				),
			))),
		)),
		"noAccount" to obj(
			If(account.returns().err.isSet()) to obj(
				If(strings.contains(account.returns().err, "not found")) to obj(
					"breakWorkflow" to call(BuiltinFail, BuiltinFailParams(
						message = As<String>(fmt("service account {} not found in namespace {}: the vela-cli Job runs as it", p("serviceAccountName"), ctx["namespace"])),
					)),
				),
			),
		),
		"job" to call(KubeApply.of(::JobRef), KubeApplyParamsOf<Job>(
			value = As<Job>(job(obj(
				"metadata" to obj(
					"name" to fmt("{}-{}-{}", ctx["name"], ctx["stepName"], ctx["stepSessionID"]),
					// The Application's namespace, whatever service account is named: the Job
					// runs with what an account of that name there may do.
					"namespace" to ctx["namespace"],
				),
				"spec" to obj(
					"backoffLimit" to 3,
					"template" to obj(
						"metadata" to obj(
							"labels" to obj(
								"workflow.oam.dev/step-name" to fmt("{}-{}", ctx["name"], ctx["stepName"]),
							),
						),
						"spec" to obj(
							"containers" to arr(
								obj(
									"name" to fmt("{}-{}-{}-job", ctx["name"], ctx["stepName"], ctx["stepSessionID"]),
									"image" to p("image"),
									"command" to p("command"),
									"volumeMounts" to mountsArray,
								),
							),
							"restartPolicy" to "Never",
							"serviceAccountName" to p("serviceAccountName"),
							"volumes" to deDupVolumesArray,
						),
					),
				),
			))),
		)),
		"log" to stepLog,
		"fail" to obj(
			If(job__.returns().value.status.ref.isSet()) to obj(
				If(job__.returns().value.status.failed.isSet()) to obj(
					If(gt(job__.returns().value.status.failed, 2)) to obj(
						"breakWorkflow" to call(BuiltinFail, BuiltinFailParams(
							message = v<String>("failed to execute vela command"),
						)),
					),
				),
			),
		),
		"wait" to succeeded.with(obj(
			job_ to job__,
		)),
	),
)
