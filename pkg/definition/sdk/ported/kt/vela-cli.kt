// vela-cli, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val stepLog = def("StepLog")
private val succeeded = def("Succeeded")
private val job_ = def("job")
private val ignore = hidden("ignore")
private val account = local("account")
private val deDupVolumesArray = local("deDupVolumesArray")
private val hostPaths = local("hostPaths")
private val i = local("i")
private val j = local("j")
private val job__ = local("job")
private val mountsArray = local("mountsArray")
private val secrets = local("secrets")
private val v_ = local("v")
private val val_ = local("val")
private val vi = local("vi")
private val vj = local("vj")
private val volumesList = local("volumesList")

/** velaCli publishes vela-cli. */
fun velaCli(): String = defineWorkflowStep(
	name = "vela-cli",
	imports = listOf("vela/builtin", "vela/kube", "vela/util"),
	helpers = obj(
		// #Succeeded waits until the Job applied as job has a succeeded pod.
		succeeded to obj(
			job_ to anyType,
			embed() to all(BuiltinConditionalWait, obj(
				clauses(If(job_["\$returns"]["value"]["status"].isSet()), If(job_["\$returns"]["value"]["status"]["succeeded"].isSet())) to obj(
					"\$params" to obj(
						"continue" to gt(job_["\$returns"]["value"]["status"]["succeeded"], 0),
					),
				),
			)),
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
	category = "Scripts & Commands",
	params = decl(obj(
		"command" to t.list(t.string()).describe("Specify the vela command"),
		"image" to t.string().describe("Specify the image").default("oamdev/vela-cli:v1.6.4"),
		"serviceAccountName" to t.string().describe("The service account the Job runs as, in the Application's namespace").default("default"),
		"storage" to paramOf(obj(
			Doc(optional("secret")) to usage("Mount Secret type storage"),
			optional("secret") to listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				optional("subPath") to stringType,
				"defaultMode" to intType.default(420),
				"secretName" to stringType,
				optional("items") to listType(obj(
					"key" to stringType,
					"path" to stringType,
					"mode" to intType.default(511),
				)),
			)),
			Doc(optional("hostPath")) to usage("Declare host path type storage"),
			optional("hostPath") to listType(obj(
				"name" to stringType,
				"path" to stringType,
				"mountPath" to stringType,
				"type" to oneOf("DirectoryOrCreate", "FileOrCreate", "File", "Socket", "CharDevice", "BlockDevice").default("Directory"),
			)),
		)).optional(),
	)),
	run = obj(
		Let("secrets") to arr(
			each(clauses(If(p("storage").isSet()), If(p("storage")["secret"].isSet()), For("v", p("storage")["secret"])), v_),
		),
		Let("hostPaths") to arr(
			each(clauses(If(p("storage").isSet()), If(p("storage")["hostPath"].isSet()), For("v", p("storage")["hostPath"])), v_),
		),
		"mountsArray" to arr(
			each(For("v", secrets), obj(
				"name" to add("secret-", v_["name"]),
				"mountPath" to v_["mountPath"],
				If(v_["subPath"].isSet()) to obj(
					"subPath" to v_["subPath"],
				),
			)),
			each(For("v", hostPaths), obj(
				"name" to add("hostpath-", v_["name"]),
				"mountPath" to v_["mountPath"],
			)),
		),
		"volumesList" to arr(
			each(For("v", secrets), obj(
				"name" to add("secret-", v_["name"]),
				"secret" to obj(
					"defaultMode" to v_["defaultMode"],
					"secretName" to v_["secretName"],
					If(v_["items"].isSet()) to obj(
						"items" to v_["items"],
					),
				),
			)),
			each(For("v", hostPaths), obj(
				"name" to add("hostpath-", v_["name"]),
				"hostPath" to obj(
					"path" to v_["path"],
					"type" to v_["type"],
				),
			)),
		),
		"deDupVolumesArray" to arr(
			each(clauses(For("val", arr(
				each(For("i, vi", volumesList), obj(
					clauses(For("j, vj", volumesList), If(and(lt(j, i), eq(vi["name"], vj["name"])))) to obj(
						ignore to true,
					),
					embed() to vi,
				)),
			)), If(not(val_["_ignore"].isSet()))), val_),
		),
		// The Job runs as this account in the Application's namespace. Without it the Job creates no
		// pod and never finishes, so the step fails at once instead. Any other read error (a requester
		// who may not get service accounts) leaves the check to the Job itself.
		"account" to call(KubeRead, KubeReadParams(
			value = As<Map<String, Val<Any?>>>(serviceAccount(obj(
				"metadata" to obj(
					"name" to p("serviceAccountName"),
					"namespace" to ctx["namespace"],
				),
			))),
		)),
		"noAccount" to obj(
			clauses(If(account["\$returns"]["err"].isSet()), If(strings.contains(account["\$returns"]["err"], "not found"))) to obj(
				"breakWorkflow" to call(BuiltinFail, BuiltinFailParams(
					message = As<String>(fmt("service account {} not found in namespace {}: the vela-cli Job runs as it", p("serviceAccountName"), ctx["namespace"])),
				)),
			),
		),
		"job" to call(KubeApply, KubeApplyParams(
			value = As<Map<String, Val<Any?>>>(job(obj(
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
			clauses(If(job__["\$returns"]["value"]["status"].isSet()), If(job__["\$returns"]["value"]["status"]["failed"].isSet())) to obj(
				If(gt(job__["\$returns"]["value"]["status"]["failed"], 2)) to obj(
					"breakWorkflow" to call(BuiltinFail, BuiltinFailParams(
						message = v<String>("failed to execute vela command"),
					)),
				),
			),
		),
		"wait" to all(succeeded, obj(
			job_ to job__,
		)),
	),
)
