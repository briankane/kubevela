// apply-terraform-config, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// apply_terraform_config publishes apply-terraform-config.
pub fn apply_terraform_config() -> String {
	let namespacedRef = def("NamespacedRef");
	let apply = KUBE_APPLY.result("apply");
	let params = local("params");
	WorkflowStepDefinition {
		name: "apply-terraform-config",
		imports: vec!["vela/builtin", "vela/kube"],
		helpers: Some(obj! {
			// #NamespacedRef names an object, in the step's namespace unless given.
			namespacedRef => obj! {
				"name" => string_type(),
				"namespace" => string_type().default(ctx().get("namespace")),
			},
		}.into_value()),
		description: "Apply terraform configuration in the step".into(),
		alias: "".into(),
		params: decl(obj! {
			"source" => param_of(one_of!(closed(obj! {
			"hcl" => marked(string_type()).usage("directly specify the hcl of the terraform configuration"),
		}), closed(obj! {
			"remote" => marked(string_type().default("https://github.com/kubevela-contrib/terraform-modules.git")).usage("specify the remote url of the terraform configuration"),
			optional("path") => marked(string_type()).usage("specify the path of the terraform configuration"),
		}))).describe("specify the source of the terraform configuration"),
			"deleteResource" => t::bool().describe("whether to delete resource").default(true),
			"variable" => param_of(object_type()).describe("the variable in the configuration"),
			"writeConnectionSecretToRef" => param_of(namespacedRef.clone()).describe("this specifies the namespace and name of a secret to which any connection details for this managed resource should be written.").optional(),
			"providerRef" => param_of(namespacedRef.clone()).describe("providerRef specifies the reference to Provider").optional(),
			"region" => t::string().describe("region is cloud provider's region. It will override the region in the region field of providerRef").optional(),
			"jobEnv" => param_of(object_type()).describe("the envs for job").optional(),
			"forceDelete" => t::bool().describe("forceDelete will force delete Configuration no matter which state it is or whether it has provisioned some resources").default(false),
		}).into(),
		attributes: obj! {}.into(),
		category: "Terraform".into(),
		idempotent: true.into(),
		run: obj! {
			If(and(p("source").get("hcl").is_unset(), p("source").get("remote").is_unset())) => obj! {
				"validateParams" => call(BUILTIN_FAIL, BuiltinFailParams {
					message: "source is required: set source.hcl, or source.remote with an optional source.path".into(),
					..Default::default()
				}),
			},
			"apply" => call(KUBE_APPLY, KubeApplyParams {
				value: as_val(obj! {
					"apiVersion" => "terraform.core.oam.dev/v1beta2",
					"kind" => "Configuration",
					"metadata" => obj! {
						"name" => fmt!("{}-{}", ctx().get("name"), ctx().get("stepName")),
						"namespace" => ctx().get("namespace"),
					},
					"spec" => obj! {
						"deleteResource" => p("deleteResource"),
						"variable" => p("variable"),
						"forceDelete" => p("forceDelete"),
						..obj_for(arr![
							"path",
							"remote",
							"hcl",
						], |item| only_if(at(p("source"), item.clone()).is_set(), obj! {
								key(item.clone()) => at(p("source"), item.clone()),
							})),
						..obj_for(arr![
							"providerRef",
							"jobEnv",
							"writeConnectionSecretToRef",
							"region",
						], |item| only_if(field!(at(params.clone(), item.clone()), "value").is_set(), obj! {
								key(item.clone()) => field!(at(params.clone(), item.clone()), "value"),
							})),
					},
				}),
				..Default::default()
			}),
			"check" => BUILTIN_CONDITIONAL_WAIT.with(obj! {
				If(apply.returns().value().get("status").is_set()) => obj! {
					If(apply.returns().value().get(["status", "apply"]).is_set()) => obj! {
						"$params" => obj! {
							"continue" => eq(apply.returns().value().get(["status", "apply", "state"]), "Available"),
						},
					},
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
