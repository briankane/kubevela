// helmchart, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::workload::*;

/// helmchart publishes helmchart.
pub fn helmchart() -> String {
	let rendered = HELM_RENDER.hidden("rendered");
	let criteria = local("criteria");
	let failed = local("failed");
	let opts = local("opts");
	let rel = local("rel");
	let velaContext = local("velaContext");
	ComponentDefinition {
		name: "helmchart",
		imports: vec!["vela/helm"],
		more: obj! {
			// The release name and namespace default independently.
			Let("rel") => obj! {
				"name" => string_type().default(ctx().get("name")),
				"namespace" => string_type().default(ctx().get("namespace")),
				If(p("release").is_set()) => obj! {
					If(p("release").get("name").is_set()) => obj! {
						"name" => p("release").get("name"),
					},
					If(p("release").get("namespace").is_set()) => obj! {
						"namespace" => p("release").get("namespace"),
					},
				},
			},
			// The cache key defaults to the Application and component.
			Let("opts") => obj! {
				If(p("options").is_set()) => obj! {
					..p("options"),
				},
				"cache" => obj! {
					"key" => string_type().default(fmt!("{}-{}", ctx().get("appName"), ctx().get("name"))),
				},
			},
			// Taken outside $params, whose own context field would otherwise be what
			// context reads there.
			Let("velaContext") => obj! {
				"appName" => ctx().get("appName"),
				"appNamespace" => ctx().get("appNamespace"),
				"name" => ctx().get("name"),
				"namespace" => ctx().get("namespace"),
				If(ctx().get("cluster").is_set()) => obj! {
					"cluster" => ctx().get("cluster"),
				},
			},
			rendered => HELM_RENDER.call_with(obj! {
				"chart" => p("chart"),
				"release" => rel.clone(),
				If(p("values").is_set()) => obj! {
					"values" => p("values"),
				},
				If(p("valuesFrom").is_set()) => obj! {
					"valuesFrom" => p("valuesFrom"),
				},
				"options" => opts.clone(),
				// The ownership context the provider labels the resources with.
				"context" => velaContext.clone(),
			}),
		},
		description: "Deploy Helm charts natively in KubeVela without FluxCD".into(),
		labels: obj! {
			"custom.definition.oam.dev/category" => "helm",
		}.into(),
		params: decl(obj! {
			"chart" => param_of(obj! {
			"source" => marked(string_type()).comment("Chart location - automatically detected based on format:\n- OCI: \"oci://ghcr.io/org/charts/app\"\n- Direct URL: \"https://example.com/charts/app-1.0.0.tgz\"\n- Repo chart: \"postgresql\" (requires repoURL to be set)"),
			optional("repoURL") => marked(string_type()).comment("Repository URL for repository-based charts"),
			optional("version") => marked(string_type().default("latest")).comment("Version/tag for repository and OCI charts (ignored for direct URLs)"),
			optional("auth") => marked(obj! {
				optional("secretRef") => marked(obj! {
					"name" => marked(string_type()).comment("Secret name."),
					optional("namespace") => marked(string_type()).comment("Secret namespace. MAY be omitted (defaults to the Application namespace)."),
				}).comment("Reference to a Kubernetes Secret containing credentials."),
			}).comment("Authentication for private chart repositories.\n\nThe referenced Secret MUST be one of:\n  - kubernetes.io/basic-auth       (keys: username, password)\n  - kubernetes.io/dockerconfigjson (key:  .dockerconfigjson)\n  - kubernetes.io/tls              (keys: tls.crt, tls.key; optional ca.crt)\n  - Opaque                         (keys: username+password OR token,\n                                    optionally caFile/certFile/keyFile/insecureSkipTLS,\n                                    plus insecurePlainHTTP for OCI sources only)\n\nBearer tokens (RFC 6750) are honored on any HTTPS chart source\n(Helm repositories and direct .tgz URLs).\nThey MUST NOT be combined with insecureSkipTLS (RFC 6750 mandates TLS),\nMUST NOT be set alongside basic-auth keys in the same Secret, and\nMUST NOT be used with OCI sources (the registry performs its own\nBasic->Bearer exchange per the OCI Distribution Spec).\n\nToken values are passed opaquely per RFC 7519; KubeVela does not\ndecode, validate, or inspect JWT structure or claims. Token freshness,\naudience, and revocation remain the user's responsibility.\n\nThe Secret MUST live in the Application namespace. Any other is\nrejected, the release namespace included (mirrors the valuesFrom\npolicy).\n\nLeave auth.secretRef out to use a Helm registry added with\n`vela helm registry add`: a registry whose URL serves the chart and\nthat allows the Application's namespace supplies its credentials.\nauth.secretRef, when set, always wins."),
		}).describe("Chart source configuration"),
			"release" => obj! {
				"description" => "Release configuration (optional - uses context defaults)",
				"type" => obj! {
					optional("name") => marked(string_type().default(ctx().get("name"))).comment("Release name (defaults to component name)"),
					optional("namespace") => marked(string_type().default(ctx().get("namespace"))).comment("Target namespace (defaults to Application namespace)"),
				},
			},
			"values" => param_of(object_type()).describe("Inline values merged with the highest priority; override everything in valuesFrom.").optional(),
			"valuesFrom" => param_of(list_type(obj! {
			"kind" => marked(enum_type!("Secret", "ConfigMap")).usage("Source kind. Only Secret and ConfigMap are supported; OCIRepository is reserved for a future release."),
			"name" => marked(string_type()).usage("Name of the Secret or ConfigMap."),
			optional("namespace") => marked(string_type()).usage("Namespace of the Secret or ConfigMap. Defaults to, and MUST be, the Application's own namespace. Any other is rejected, the release namespace included, to prevent cross-tenant reads via the controller's cluster-wide RBAC."),
			optional("key") => marked(string_type()).usage("Key inside .data whose value is parsed as YAML. Defaults to \"values.yaml\" (FluxCD / Helm convention). Only ConfigMap.data and Secret.data are read; ConfigMap.binaryData is rejected."),
			optional("optional") => marked(bool_type().default(false)).usage("If true, a missing Secret/ConfigMap or missing key is skipped silently. Parse errors and permission errors still fail the render."),
		})).describe("Additional values sources merged in array order. Later entries override earlier ones on conflict, and inline `values` override everything in valuesFrom. Deep-merges map keys; arrays are replaced (not concatenated); null is preserved. On every reconcile the controller computes a content fingerprint over all referenced sources and folds it into the workflow revision; an external edit to a referenced ConfigMap/Secret triggers a `helm upgrade` on the next reconcile (default resync ~5 min). Sources are read from the control-plane cluster regardless of where the chart is deployed. Suppressed when the `app.oam.dev/publishVersion` annotation is set so explicit pins remain hard.").optional(),
			"healthStatus" => obj! {
				"description" => "Health status criteria - defines when the Helm deployment is considered healthy",
				"type" => list_type(obj! {
					"resource" => marked(obj! {
						"kind" => marked(string_type()).comment("Resource kind (e.g., \"Deployment\", \"StatefulSet\", \"Job\", \"Service\")"),
						optional("name") => marked(string_type()).comment("Optional: specific resource name (if not specified, checks first of kind)"),
					}).comment("Resource to check"),
					"condition" => marked(obj! {
						"type" => string_type(),
						optional("status") => marked(enum_type!("True", "False")).comment("Expected status (default: \"True\", use \"False\" for conditions like Progressing)"),
					}).comment("Health condition to verify.\nThe type must match an actual Kubernetes .status.conditions[].type value.\nCommon condition types by resource kind:\n  Deployment:  \"Available\", \"Progressing\"\n  StatefulSet: \"Available\"\n  Pod:         \"Ready\", \"ContainersReady\", \"Initialized\", \"PodScheduled\"\n  Job:         \"Complete\", \"Failed\"\n  Node:        \"Ready\"\nNote: resources without .status.conditions (e.g., Service, ConfigMap)\nwill always evaluate to unhealthy — do not use them as health criteria."),
				}),
			},
			"options" => obj! {
				"description" => "Rendering options",
				"type" => obj! {
					optional("includeCRDs") => bool_type().default(true),
					optional("skipTests") => marked(bool_type().default(true)).comment("+ui:advanced"),
					optional("skipHooks") => marked(bool_type().default(false)).comment("+ui:advanced"),
					optional("createNamespace") => bool_type().default(true),
					optional("timeout") => string_type().default("5m"),
					optional("maxHistory") => marked(int_type().default(10)).comment("+ui:advanced"),
					optional("atomic") => bool_type().default(false),
					optional("wait") => bool_type().default(false),
					optional("force") => marked(bool_type().default(false)).comment("+ui:advanced"),
					optional("recreatePods") => marked(bool_type().default(false)).comment("+ui:advanced"),
					optional("cleanupOnFail") => marked(bool_type().default(false)).comment("+ui:advanced"),
					optional("cache") => marked(obj! {
						optional("key") => marked(string_type()).comment("Cache key prefix (defaults to \"{context.appName}-{context.name}\")\nExamples: \"shared\", \"dev-cluster\", \"prod-env\""),
						optional("ttl") => marked(string_type()).comment("TTL for this specific chart (overrides automatic detection)\nExamples: \"24h\", \"5m\", \"30s\", \"0\" (disable cache)"),
						optional("immutableTTL") => marked(string_type()).comment("Or specify different TTLs for immutable vs mutable versions.\nWhen omitted, the controller's cluster-wide defaults apply\n(--helm-cache-immutable-ttl default \"24h\",\n--helm-cache-mutable-ttl default \"5m\")."),
						optional("mutableTTL") => string_type(),
					}).comment("Cache configuration\n+ui:advanced"),
					optional("postRender") => marked(obj! {
						optional("cue") => marked(obj! {
							"template" => string_type(),
						}).usage("CUE template evaluated once per rendered resource, with that resource bound to context.resource. Its `patch` field is merged back into the resource with trait patch semantics. Producing no `patch` leaves the resource untouched."),
						optional("kustomize") => marked(obj! {
							optional("patches") => marked(list_type(obj! {
								optional("target") => obj! {
									optional("kind") => string_type(),
									optional("name") => string_type(),
									optional("namespace") => string_type(),
									optional("group") => marked(string_type()).comment("+ui:advanced"),
									optional("version") => marked(string_type()).comment("+ui:advanced"),
									optional("annotationSelector") => marked(string_type()).comment("+ui:advanced"),
									optional("labelSelector") => marked(string_type()).comment("+ui:advanced"),
								},
								"patch" => string_type(),
							})).usage("JSON 6902 or strategic-merge patches (preferred). Each entry needs an inline patch string. target is optional, since a strategic-merge patch names its resource itself."),
							optional("patchesStrategicMerge") => marked(list_type(object_type())).usage("Strategic-merge patches, each shaped like the resource to patch (deprecated in kustomize; prefer patches)."),
							optional("patchesJson6902") => marked(list_type(obj! {
								"target" => obj! {
									optional("kind") => string_type(),
									optional("name") => string_type(),
									optional("namespace") => string_type(),
									optional("group") => string_type(),
									optional("version") => string_type(),
								},
								"patch" => string_type(),
							})).usage("RFC 6902 JSON Patch operations (deprecated; prefer `patches`)."),
							optional("images") => marked(list_type(obj! {
								"name" => string_type(),
								optional("newName") => string_type(),
								optional("newTag") => string_type(),
								optional("digest") => string_type(),
							})).usage("Image tag and/or digest replacements."),
							optional("replicas") => marked(list_type(obj! {
								"name" => string_type(),
								"count" => int_type().min(0),
							})).usage("Override replica counts by workload name."),
						}).usage("Kustomize patches applied to rendered manifests. All sub-fields are optional."),
					}).comment("Post-rendering transformations applied after Helm renders manifests\nbut before KubeVela stamps its ownership labels. kustomize runs first,\nthen cue, then KubeVela's labels, so neither can patch the labels away."),
				},
			},
		}).into(),
		// Every rendered resource is an output, keyed by its position.
		outputs: obj! {
			..only_if(rendered.returns().resources().is_set(), obj_for_kv(rendered.returns().resources(), |key_, resource| obj! {
					key(fmt!("helm-resource-{}", key_.clone())) => obj! {
						"resource" => resource.clone(),
					},
				})),
		}.into(),
		// Healthy when every healthStatus criterion holds: the first output of the
		// kind (and name, if given) carries the condition with the expected status.
		status: obj! {
			Let("criteria") => or_else(p("healthStatus"), arr![]),
			Let("failed") => list_for(criteria.clone(), |criteria2| let_in(or_else(criteria2.get(["resource", "name"]), ""), |value| let_in(or_else(criteria2.get(["condition", "status"]), "True"), |value2| let_in(list_for_kv(ctx().get("outputs"), |key_, output| only_if(and(eq(output.get("kind"), criteria2.get(["resource", "kind"])), or(eq(value.clone(), ""), eq(output.get(["metadata", "name"]), value.clone()))), output.clone())), |value3| let_in(first_of!(only_if(gt(len(value3.clone()), 0), only_if(field!(at(value3.clone(), 0), "status", "conditions").is_set(), gt(len(list_for(field!(at(value3.clone(), 0), "status", "conditions"), |item| only_if(and(eq(item.get("type"), criteria2.get(["condition", "type"])), eq(item.get("status"), value2.clone())), item.clone()))), 0))), false), |value4| only_if(not(value4.clone()), criteria2.clone())))))),
			"healthy" => eq(len(failed.clone()), 0),
			"message" => first_of!(only_if(ctx().get(["status", "healthy"]), "Deployed"), "Deploying"),
		}.into(),
		// The output is a ConfigMap recording the release, a stable primary
		// resource whatever the chart holds and in whatever order it renders.
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => fmt!("{}-helm-release", rel.get("name")),
					"namespace" => rel.get("namespace"),
					"labels" => obj! {
						LABEL_APP_NAME => ctx().get("appName"),
						LABEL_APP_NAMESPACE => ctx().get("namespace"),
						LABEL_APP_COMPONENT => ctx().get("name"),
						If(matches(p("chart").get("source"), "^[A-Za-z0-9]([A-Za-z0-9._-]{0,61}[A-Za-z0-9])?$")) => obj! {
							"helm.oam.dev/chart" => p("chart").get("source"),
						},
					},
					"annotations" => obj! {
						"helm.oam.dev/chart" => p("chart").get("source"),
					},
				},
				"data" => obj! {
					"chartSource" => p("chart").get("source"),
					"releaseName" => rel.get("name"),
					"releaseNamespace" => rel.get("namespace"),
					If(p("chart").get("repoURL").is_set()) => obj! {
						"repoURL" => p("chart").get("repoURL"),
					},
					If(p("chart").get("version").is_set()) => obj! {
						"chartVersion" => p("chart").get("version"),
					},
					"resourceCount" => fmt!("{}", len(rendered.returns().resources())),
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
