// init-container, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// init_container publishes init-container.
pub fn init_container() -> String {
	let configMapKeyRef = def("ConfigMapKeyRef");
	let secretKeyRef = def("SecretKeyRef");
	let container = def("container");
	let kind = def("kind");
	let addsContainer = local("AddsContainer");
	let envVar = local("EnvVar");
	let podTrait = local("PodTrait");
	let mount = local("mount");
	TraitDefinition {
		name: "init-container",
		helpers: Some(obj! {
			// A trait patching the pod template of the common pod-owning workloads, which
			// restarts their pods.
			Let("PodTrait") => trait_schema().with(obj! {
				"podDisruptive" => true,
				"appliesTo" => list_type(string_type()).default(arr![
					"deployments.apps",
					"statefulsets.apps",
					"daemonsets.apps",
					"jobs.batch",
				]),
			}),
			secretKeyRef => obj! {
				"name" => marked(string_type()).usage("The name of the secret in the pod's namespace to select from"),
				"key" => marked(string_type()).usage("The key of the secret to select from. Must be a valid secret key"),
			},
			configMapKeyRef => obj! {
				"name" => marked(string_type()).usage("The name of the config map in the pod's namespace to select from"),
				"key" => marked(string_type()).usage("The key of the config map to select from. Must be a valid secret key"),
			},
			// One environment variable; open, so a trait can add sources of its own.
			Let("EnvVar") => obj! {
				"name" => marked(string_type()).usage("Environment variable name"),
				optional("value") => marked(string_type()).usage("The value of the environment variable"),
				optional("valueFrom") => marked(obj! {
					optional("secretKeyRef") => marked(secretKeyRef.clone()).usage("Selects a key of a secret in the pod's namespace"),
					optional("configMapKeyRef") => marked(configMapKeyRef.clone()).usage("Selects a key of a config map in the pod's namespace"),
				}).usage("Specifies a source the value of this var should come from"),
			},
			// A trait adding a container of its own to the pod, called a #kind container.
			Let("AddsContainer") => podTrait.clone().with(obj! {
				kind => string_type(),
				"params" => obj! {
					"name" => obj! {
						"type" => string_type(),
						"required" => true,
						"description" => fmt!("Specify the name of {} container", kind.clone()),
					},
					"image" => obj! {
						"type" => string_type(),
						"required" => true,
						"description" => fmt!("Specify the image of {} container", kind.clone()),
					},
					"cmd" => obj! {
						"type" => list_type(string_type()),
					},
					"args" => obj! {
						"type" => list_type(string_type()),
					},
					"env" => obj! {
						"type" => list_type(envVar.clone()),
					},
				},
				// #container is the fields of the added container the parameters above set.
				container => obj! {
					"name" => p("name"),
					"image" => p("image"),
					If(p("cmd").is_set()) => obj! {
						"command" => p("cmd"),
					},
					If(p("args").is_set()) => obj! {
						"args" => p("args"),
					},
					If(p("env").is_set()) => obj! {
						"env" => p("env"),
					},
				},
			}),
		}.into_value()),
		with: vec![addsContainer.clone().into_value()],
		more: obj! {
			kind => "init",
			// The patcher matches entries on a concrete name and does not resolve
			// defaults, so mountName is interpolated wherever it is a patch key.
			Let("mount") => fmt!("{}", p("mountName")),
			container => obj! {
				"imagePullPolicy" => p("imagePullPolicy"),
				"volumeMounts" => marked(list::concat(arr![
					arr![
						obj! {
							"name" => mount.clone(),
							"mountPath" => p("initMountPath"),
						},
					],
					p("extraVolumeMounts"),
				])).patch_key("name"),
			},
		},
		description: "add an init container and use shared volume with pod".into(),
		params: decl(obj! {
			"imagePullPolicy" => t::one_of(&["IfNotPresent", "Always", "Never"]).describe("Specify image pull policy for your service").default("IfNotPresent"),
			"cmd" => obj! {
				"description" => "Specify the commands run in the init container",
			},
			"args" => obj! {
				"description" => "Specify the args run in the init container",
			},
			"env" => obj! {
				"description" => "Specify the env run in the init container",
			},
			"mountName" => t::string().describe("Specify the mount name of shared volume").default("workdir"),
			"appMountPath" => t::string().describe("Specify the mount path of app container"),
			"initMountPath" => t::string().describe("Specify the mount path of init container"),
			"extraVolumeMounts" => param_of(list_type(obj! {
			"name" => marked(string_type()).usage("The name of the volume to be mounted"),
			"mountPath" => marked(string_type()).usage("The mountPath for mount in the init container"),
		})).describe("Specify the extra volume mounts for the init container"),
		}).into(),
		patch: obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						"containers" => marked(arr![
							obj! {
								"name" => ctx().get("name"),
								"volumeMounts" => marked(arr![
									obj! {
										"name" => mount.clone(),
										"mountPath" => p("appMountPath"),
									},
								]).patch_key("name"),
							},
						]).patch_key("name"),
						"initContainers" => marked(arr![
							container.clone(),
						]).patch_key("name"),
						"volumes" => marked(arr![
							obj! {
								"name" => mount.clone(),
								"emptyDir" => obj! {},
							},
						]).patch_key("name"),
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
