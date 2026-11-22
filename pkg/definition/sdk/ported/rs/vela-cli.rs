// vela-cli, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// vela_cli publishes vela-cli.
pub fn vela_cli() -> String {
	let stepLog = def("StepLog");
	let succeeded = def("Succeeded");
	let job_ = def("job");
	let ignore = hidden("ignore");
	let account = local("account");
	let deDupVolumesArray = local("deDupVolumesArray");
	let hostPaths = local("hostPaths");
	let i = local("i");
	let j = local("j");
	let job__ = local("job");
	let mountsArray = local("mountsArray");
	let secrets = local("secrets");
	let v = local("v");
	let val = local("val");
	let vi = local("vi");
	let vj = local("vj");
	let volumesList = local("volumesList");
	WorkflowStepDefinition {
		name: "vela-cli",
		imports: vec!["vela/builtin", "vela/kube", "vela/util"],
		helpers: Some(obj! {
			// #Succeeded waits until the Job applied as job has a succeeded pod.
			succeeded => obj! {
				job_ => any_type(),
				embed() => all!(BUILTIN_CONDITIONAL_WAIT, obj! {
					clauses!(If(job_.get("$returns").get("value").get("status").is_set()), If(job_.get("$returns").get("value").get("status").get("succeeded").is_set())) => obj! {
						"$params" => obj! {
							"continue" => gt(job_.get("$returns").get("value").get("status").get("succeeded"), 0),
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
		category: "Scripts & Commands".into(),
		params: decl(obj! {
			"command" => t::list(t::string()).describe("Specify the vela command"),
			"image" => t::string().describe("Specify the image").default("oamdev/vela-cli:v1.6.4"),
			"serviceAccountName" => t::string().describe("The service account the Job runs as, in the Application's namespace").default("default"),
			"storage" => param_of(obj! {
			Doc(optional("secret")) => usage("Mount Secret type storage"),
			optional("secret") => list_type(obj! {
				"name" => string_type(),
				"mountPath" => string_type(),
				optional("subPath") => string_type(),
				"defaultMode" => int_type().default(420),
				"secretName" => string_type(),
				optional("items") => list_type(obj! {
					"key" => string_type(),
					"path" => string_type(),
					"mode" => int_type().default(511),
				}),
			}),
			Doc(optional("hostPath")) => usage("Declare host path type storage"),
			optional("hostPath") => list_type(obj! {
				"name" => string_type(),
				"path" => string_type(),
				"mountPath" => string_type(),
				"type" => one_of!("DirectoryOrCreate", "FileOrCreate", "File", "Socket", "CharDevice", "BlockDevice").default("Directory"),
			}),
		}).optional(),
		}).into(),
		run: obj! {
			Let("secrets") => arr![
				each(clauses!(If(p("storage").is_set()), If(p("storage").get("secret").is_set()), For("v", p("storage").get("secret"))), v.clone()),
			],
			Let("hostPaths") => arr![
				each(clauses!(If(p("storage").is_set()), If(p("storage").get("hostPath").is_set()), For("v", p("storage").get("hostPath"))), v.clone()),
			],
			"mountsArray" => arr![
				each(For("v", secrets.clone()), obj! {
					"name" => add("secret-", v.get("name")),
					"mountPath" => v.get("mountPath"),
					If(v.get("subPath").is_set()) => obj! {
						"subPath" => v.get("subPath"),
					},
				}),
				each(For("v", hostPaths.clone()), obj! {
					"name" => add("hostpath-", v.get("name")),
					"mountPath" => v.get("mountPath"),
				}),
			],
			"volumesList" => arr![
				each(For("v", secrets.clone()), obj! {
					"name" => add("secret-", v.get("name")),
					"secret" => obj! {
						"defaultMode" => v.get("defaultMode"),
						"secretName" => v.get("secretName"),
						If(v.get("items").is_set()) => obj! {
							"items" => v.get("items"),
						},
					},
				}),
				each(For("v", hostPaths.clone()), obj! {
					"name" => add("hostpath-", v.get("name")),
					"hostPath" => obj! {
						"path" => v.get("path"),
						"type" => v.get("type"),
					},
				}),
			],
			"deDupVolumesArray" => arr![
				each(clauses!(For("val", arr![
					each(For("i, vi", volumesList.clone()), obj! {
						clauses!(For("j, vj", volumesList.clone()), If(and(lt(j.clone(), i.clone()), eq(vi.get("name"), vj.get("name"))))) => obj! {
							ignore => true,
						},
						embed() => vi.clone(),
					}),
				]), If(not(val.get("_ignore").is_set()))), val.clone()),
			],
			// The Job runs as this account in the Application's namespace. Without it the Job creates no
			// pod and never finishes, so the step fails at once instead. Any other read error (a requester
			// who may not get service accounts) leaves the check to the Job itself.
			"account" => call(KUBE_READ, KubeReadParams {
				value: as_val(service_account(obj! {
					"metadata" => obj! {
						"name" => p("serviceAccountName"),
						"namespace" => ctx().get("namespace"),
					},
				})),
				..Default::default()
			}),
			"noAccount" => obj! {
				clauses!(If(account.get("$returns").get("err").is_set()), If(strings::contains(account.get("$returns").get("err"), "not found"))) => obj! {
					"breakWorkflow" => call(BUILTIN_FAIL, BuiltinFailParams {
						message: as_val(fmt!("service account {} not found in namespace {}: the vela-cli Job runs as it", p("serviceAccountName"), ctx().get("namespace"))),
						..Default::default()
					}),
				},
			},
			"job" => call(KUBE_APPLY, KubeApplyParams {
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
				clauses!(If(job__.get("$returns").get("value").get("status").is_set()), If(job__.get("$returns").get("value").get("status").get("failed").is_set())) => obj! {
					If(gt(job__.get("$returns").get("value").get("status").get("failed"), 2)) => obj! {
						"breakWorkflow" => call(BUILTIN_FAIL, BuiltinFailParams {
							message: "failed to execute vela command".into(),
							..Default::default()
						}),
					},
				},
			},
			"wait" => all!(succeeded.clone(), obj! {
				job_ => job__.clone(),
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
