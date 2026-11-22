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
			Let("PodTrait") => all!(trait_schema(), obj! {
				"podDisruptive" => true,
				"appliesTo" => list_type(string_type()).default(arr![
					"deployments.apps",
					"statefulsets.apps",
					"daemonsets.apps",
					"jobs.batch",
				]),
			}),
			secretKeyRef => obj! {
				Doc("name") => usage("The name of the secret in the pod's namespace to select from"),
				"name" => string_type(),
				Doc("key") => usage("The key of the secret to select from. Must be a valid secret key"),
				"key" => string_type(),
			},
			configMapKeyRef => obj! {
				Doc("name") => usage("The name of the config map in the pod's namespace to select from"),
				"name" => string_type(),
				Doc("key") => usage("The key of the config map to select from. Must be a valid secret key"),
				"key" => string_type(),
			},
			// One environment variable; open, so a trait can add sources of its own.
			Let("EnvVar") => obj! {
				Doc("name") => usage("Environment variable name"),
				"name" => string_type(),
				Doc(optional("value")) => usage("The value of the environment variable"),
				optional("value") => string_type(),
				Doc(optional("valueFrom")) => usage("Specifies a source the value of this var should come from"),
				optional("valueFrom") => obj! {
					Doc(optional("secretKeyRef")) => usage("Selects a key of a secret in the pod's namespace"),
					optional("secretKeyRef") => secretKeyRef.clone(),
					Doc(optional("configMapKeyRef")) => usage("Selects a key of a config map in the pod's namespace"),
					optional("configMapKeyRef") => configMapKeyRef.clone(),
				},
			},
			// A trait adding a container of its own to the pod, called a #kind container.
			Let("AddsContainer") => all!(podTrait.clone(), obj! {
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
				Doc("volumeMounts") => patch_key("name"),
				"volumeMounts" => list::concat(arr![
					arr![
						obj! {
							"name" => mount.clone(),
							"mountPath" => p("initMountPath"),
						},
					],
					p("extraVolumeMounts"),
				]),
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
			Doc("name") => usage("The name of the volume to be mounted"),
			"name" => string_type(),
			Doc("mountPath") => usage("The mountPath for mount in the init container"),
			"mountPath" => string_type(),
		})).describe("Specify the extra volume mounts for the init container"),
		}).into(),
		patch: obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						Doc("containers") => patch_key("name"),
						"containers" => arr![
							obj! {
								"name" => ctx().get("name"),
								Doc("volumeMounts") => patch_key("name"),
								"volumeMounts" => arr![
									obj! {
										"name" => mount.clone(),
										"mountPath" => p("appMountPath"),
									},
								],
							},
						],
						Doc("initContainers") => patch_key("name"),
						"initContainers" => arr![
							container.clone(),
						],
						Doc("volumes") => patch_key("name"),
						"volumes" => arr![
							obj! {
								"name" => mount.clone(),
								"emptyDir" => obj! {},
							},
						],
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
