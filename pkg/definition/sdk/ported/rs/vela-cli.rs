// vela-cli, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;
use vela_definitions::k8s::{Job, JobRef, ServiceAccount, ServiceAccountRef};

/// vela_cli publishes vela-cli.
pub fn vela_cli() -> String {
	let stepLog = def("StepLog");
	let succeeded = def("Succeeded");
	let job_ = def("job");
	let ignore = hidden("ignore");
	let account = KUBE_READ.of(ServiceAccountRef).result("account");
	let deDupVolumesArray = local("deDupVolumesArray");
	let hostPaths = local("hostPaths");
	let job__ = KUBE_APPLY.of(JobRef).result("job");
	let mountsArray = local("mountsArray");
	let secrets = local("secrets");
	let volumesList = local("volumesList");
	WorkflowStepDefinition {
		name: "vela-cli",
		imports: vec!["vela/builtin", "vela/kube", "vela/util"],
		helpers: Some(obj! {
			// #Succeeded waits until the Job applied as job has a succeeded pod.
			succeeded => obj! {
				job_ => any_type(),
				..BUILTIN_CONDITIONAL_WAIT.with(obj! {
					If(job_.get(["$returns", "value", "status"]).is_set()) => obj! {
						If(job_.get(["$returns", "value", "status", "succeeded"]).is_set()) => obj! {
							"$params" => obj! {
								"continue" => gt(job_.get(["$returns", "value", "status", "succeeded"]), 0),
							},
						},
					},
				}),
			},
			// #StepLog streams the logs of the pods labelled with the step's name.
			stepLog => call(UTIL_LOG, UtilLogParams {
				source: as_val(obj! {
					"resources" => arr![
						obj! {
							"labelSelector" => obj! {
								"workflow.oam.dev/step-name" => fmt!("{}-{}", ctx().get("name"), ctx().get("stepName")),
							},
						},
					],
				}),
				..Default::default()
			}),
		}.into_value()),
		description: "Run a vela command".into(),
		params: decl(obj! {
			"command" => t::list(t::string()).describe("Specify the vela command"),
			"image" => t::string().describe("Specify the image").default("oamdev/vela-cli:v1.12.0-alpha.2"),
			"serviceAccountName" => t::string().describe("The service account the Job runs as, in the Application's namespace").default("default"),
			"storage" => param_of(obj! {
			optional("secret") => marked(list_type(obj! {
				"name" => string_type(),
				"mountPath" => string_type(),
				optional("subPath") => marked(string_type()).comment("+ui:advanced"),
				"defaultMode" => marked(int_type().default(420)).comment("+ui:advanced"),
				"secretName" => string_type(),
				optional("items") => marked(list_type(obj! {
					"key" => string_type(),
					"path" => string_type(),
					"mode" => int_type().default(511),
				})).comment("+ui:advanced"),
			})).usage("Mount Secret type storage"),
			optional("hostPath") => marked(list_type(obj! {
				"name" => string_type(),
				"path" => string_type(),
				"mountPath" => string_type(),
				"type" => one_of!("DirectoryOrCreate", "FileOrCreate", "File", "Socket", "CharDevice", "BlockDevice").default("Directory"),
			})).usage("Declare host path type storage"),
		}).optional(),
		}).into(),
		category: "Scripts & Commands".into(),
		idempotent: false.into(),
		run: obj! {
			Let("secrets") => arr![
				only_if(p("storage").is_set(), only_if(p("storage").get("secret").is_set(), list_for(p("storage").get("secret"), |secret| secret.clone()))),
			],
			Let("hostPaths") => arr![
				only_if(p("storage").is_set(), only_if(p("storage").get("hostPath").is_set(), list_for(p("storage").get("hostPath"), |hostPath| hostPath.clone()))),
			],
			"mountsArray" => arr![
				list_for(secrets.clone(), |secret| obj! {
						"name" => add("secret-", secret.get("name")),
						"mountPath" => secret.get("mountPath"),
						If(secret.get("subPath").is_set()) => obj! {
							"subPath" => secret.get("subPath"),
						},
					}),
				list_for(hostPaths.clone(), |hostPath| obj! {
						"name" => add("hostpath-", hostPath.get("name")),
						"mountPath" => hostPath.get("mountPath"),
					}),
			],
			"volumesList" => arr![
				list_for(secrets.clone(), |secret| obj! {
						"name" => add("secret-", secret.get("name")),
						"secret" => obj! {
							"defaultMode" => secret.get("defaultMode"),
							"secretName" => secret.get("secretName"),
							If(secret.get("items").is_set()) => obj! {
								"items" => secret.get("items"),
							},
						},
					}),
				list_for(hostPaths.clone(), |hostPath| obj! {
						"name" => add("hostpath-", hostPath.get("name")),
						"hostPath" => obj! {
							"path" => hostPath.get("path"),
							"type" => hostPath.get("type"),
						},
					}),
			],
			"deDupVolumesArray" => list_for(list_for_kv(volumesList.clone(), |key_, volumesList2| obj! {
					..obj_for_kv(volumesList.clone(), |key2, volumesList3| only_if(and(lt(key2.clone(), key_.clone()), eq(volumesList2.get("name"), volumesList3.get("name"))), obj! {
							ignore => true,
						})),
					..volumesList2.clone(),
				}), |item| only_if(item.get("_ignore").is_unset(), item.clone())),
			// The Job runs as this account in the Application's namespace. Without it the Job creates no
			// pod and never finishes, so the step fails at once instead. Any other read error (a requester
			// who may not get service accounts) leaves the check to the Job itself.
			"account" => call(KUBE_READ.of(ServiceAccountRef), KubeReadParamsOf::<ServiceAccount> {
				value: as_val(service_account(obj! {
					"metadata" => obj! {
						"name" => p("serviceAccountName"),
						"namespace" => ctx().get("namespace"),
					},
				})),
				..Default::default()
			}),
			"noAccount" => obj! {
				If(account.returns().err().is_set()) => obj! {
					If(strings::contains(account.returns().err(), "not found")) => obj! {
						"breakWorkflow" => call(BUILTIN_FAIL, BuiltinFailParams {
							message: as_val(fmt!("service account {} not found in namespace {}: the vela-cli Job runs as it", p("serviceAccountName"), ctx().get("namespace"))),
							..Default::default()
						}),
					},
				},
			},
			"job" => call(KUBE_APPLY.of(JobRef), KubeApplyParamsOf::<Job> {
				value: as_val(job(obj! {
					"metadata" => obj! {
						"name" => fmt!("{}-{}-{}", ctx().get("name"), ctx().get("stepName"), ctx().get("stepSessionID")),
						// The Application's namespace, whatever service account is named: the Job
						// runs with what an account of that name there may do.
						"namespace" => ctx().get("namespace"),
					},
					"spec" => obj! {
						"backoffLimit" => 3,
						"template" => obj! {
							"metadata" => obj! {
								"labels" => obj! {
									"workflow.oam.dev/step-name" => fmt!("{}-{}", ctx().get("name"), ctx().get("stepName")),
								},
							},
							"spec" => obj! {
								"containers" => arr![
									obj! {
										"name" => fmt!("{}-{}-{}-job", ctx().get("name"), ctx().get("stepName"), ctx().get("stepSessionID")),
										"image" => p("image"),
										"command" => p("command"),
										"volumeMounts" => mountsArray.clone(),
									},
								],
								"restartPolicy" => "Never",
								"serviceAccountName" => p("serviceAccountName"),
								"volumes" => deDupVolumesArray.clone(),
							},
						},
					},
				})),
				..Default::default()
			}),
			"log" => stepLog.clone(),
			"fail" => obj! {
				If(job__.returns().value().status().0.clone().is_set()) => obj! {
					If(job__.returns().value().status().failed().is_set()) => obj! {
						If(gt(job__.returns().value().status().failed(), 2)) => obj! {
							"breakWorkflow" => call(BUILTIN_FAIL, BuiltinFailParams {
								message: "failed to execute vela command".into(),
								..Default::default()
							}),
						},
					},
				},
			},
			"wait" => succeeded.clone().with(obj! {
				job_ => job__.clone(),
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
