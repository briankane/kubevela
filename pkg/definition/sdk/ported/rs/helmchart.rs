// helmchart, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::workload::*;

/// helmchart publishes helmchart.
pub fn helmchart() -> String {
	let rendered = hidden("rendered");
	let c = local("c");
	let cond = local("cond");
	let criteria = local("criteria");
	let failed = local("failed");
	let i = local("i");
	let matching = local("matching");
	let met = local("met");
	let name = local("name");
	let opts = local("opts");
	let r = local("r");
	let rel = local("rel");
	let res = local("res");
	let velaContext = local("velaContext");
	let want = local("want");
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
					embed() => p("options"),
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
			rendered => all!(HELM_RENDER, obj! {
				"$params" => obj! {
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
				},
			}),
		},
		description: "Deploy Helm charts natively in KubeVela without FluxCD".into(),
		labels: obj! {
			"custom.definition.oam.dev/category" => "helm",
		}.into(),
		params: decl(obj! {
			"chart" => param_of(obj! {
			Doc("source") => "Chart location - automatically detected based on format:\n- OCI: \"oci://ghcr.io/org/charts/app\"\n- Direct URL: \"https://example.com/charts/app-1.0.0.tgz\"\n- Repo chart: \"postgresql\" (requires repoURL to be set)",
			"source" => string_type(),
			Doc(optional("repoURL")) => "Repository URL for repository-based charts",
			optional("repoURL") => string_type(),
			Doc(optional("version")) => "Version/tag for repository and OCI charts (ignored for direct URLs)",
			optional("version") => string_type().default("latest"),
			Doc(optional("auth")) => "Authentication for private chart repositories.\n\nThe referenced Secret MUST be one of:\n  - kubernetes.io/basic-auth       (keys: username, password)\n  - kubernetes.io/dockerconfigjson (key:  .dockerconfigjson)\n  - kubernetes.io/tls              (keys: tls.crt, tls.key; optional ca.crt)\n  - Opaque                         (keys: username+password OR token,\n                                    optionally caFile/certFile/keyFile/insecureSkipTLS,\n                                    plus insecurePlainHTTP for OCI sources only)\n\nBearer tokens (RFC 6750) are honored on any HTTPS chart source\n(Helm repositories and direct .tgz URLs).\nThey MUST NOT be combined with insecureSkipTLS (RFC 6750 mandates TLS),\nMUST NOT be set alongside basic-auth keys in the same Secret, and\nMUST NOT be used with OCI sources (the registry performs its own\nBasic->Bearer exchange per the OCI Distribution Spec).\n\nToken values are passed opaquely per RFC 7519; KubeVela does not\ndecode, validate, or inspect JWT structure or claims. Token freshness,\naudience, and revocation remain the user's responsibility.\n\nThe Secret MUST live in the Application namespace. Any other is\nrejected, the release namespace included (mirrors the valuesFrom\npolicy).",
			optional("auth") => obj! {
				Doc(optional("secretRef")) => "Reference to a Kubernetes Secret containing credentials.",
				optional("secretRef") => obj! {
					Doc("name") => "Secret name.",
					"name" => string_type(),
					Doc(optional("namespace")) => "Secret namespace. MAY be omitted (defaults to the Application namespace).",
					optional("namespace") => string_type(),
				},
			},
		}).describe("Chart source configuration"),
			"release" => all!(obj! {
				"description" => "Release configuration (optional - uses context defaults)",
			}, obj! {
				"type" => obj! {
					Doc(optional("name")) => "Release name (defaults to component name)",
					optional("name") => string_type().default(ctx().get("name")),
					Doc(optional("namespace")) => "Target namespace (defaults to Application namespace)",
					optional("namespace") => string_type().default(ctx().get("namespace")),
				},
			}),
			"values" => param_of(object_type()).describe("Inline values merged with the highest priority; override everything in valuesFrom.").optional(),
			"valuesFrom" => param_of(list_type(obj! {
			Doc("kind") => usage("Source kind. Only Secret and ConfigMap are supported; OCIRepository is reserved for a future release."),
			"kind" => enum_type!("Secret", "ConfigMap"),
			Doc("name") => usage("Name of the Secret or ConfigMap."),
			"name" => string_type(),
			Doc(optional("namespace")) => usage("Namespace of the Secret or ConfigMap. Defaults to, and MUST be, the Application's own namespace. Any other is rejected, the release namespace included, to prevent cross-tenant reads via the controller's cluster-wide RBAC."),
			optional("namespace") => string_type(),
			Doc(optional("key")) => usage("Key inside .data whose value is parsed as YAML. Defaults to \"values.yaml\" (FluxCD / Helm convention). Only ConfigMap.data and Secret.data are read; ConfigMap.binaryData is rejected."),
			optional("key") => string_type(),
			Doc(optional("optional")) => usage("If true, a missing Secret/ConfigMap or missing key is skipped silently. Parse errors and permission errors still fail the render."),
			optional("optional") => bool_type().default(false),
		})).describe("Additional values sources merged in array order. Later entries override earlier ones on conflict, and inline `values` override everything in valuesFrom. Deep-merges map keys; arrays are replaced (not concatenated); null is preserved. On every reconcile the controller computes a content fingerprint over all referenced sources and folds it into the workflow revision; an external edit to a referenced ConfigMap/Secret triggers a `helm upgrade` on the next reconcile (default resync ~5 min). Sources are read from the control-plane cluster regardless of where the chart is deployed. Suppressed when the `app.oam.dev/publishVersion` annotation is set so explicit pins remain hard.").optional(),
			"healthStatus" => all!(obj! {
				"description" => "Health status criteria - defines when the Helm deployment is considered healthy",
			}, obj! {
				"type" => list_type(obj! {
					Doc("resource") => "Resource to check",
					"resource" => obj! {
						Doc("kind") => "Resource kind (e.g., \"Deployment\", \"StatefulSet\", \"Job\", \"Service\")",
						"kind" => string_type(),
						Doc(optional("name")) => "Optional: specific resource name (if not specified, checks first of kind)",
						optional("name") => string_type(),
					},
					Doc("condition") => "Health condition to verify.\nThe type must match an actual Kubernetes .status.conditions[].type value.\nCommon condition types by resource kind:\n  Deployment:  \"Available\", \"Progressing\"\n  StatefulSet: \"Available\"\n  Pod:         \"Ready\", \"ContainersReady\", \"Initialized\", \"PodScheduled\"\n  Job:         \"Complete\", \"Failed\"\n  Node:        \"Ready\"\nNote: resources without .status.conditions (e.g., Service, ConfigMap)\nwill always evaluate to unhealthy — do not use them as health criteria.",
					"condition" => obj! {
						"type" => string_type(),
						Doc(optional("status")) => "Expected status (default: \"True\", use \"False\" for conditions like Progressing)",
						optional("status") => enum_type!("True", "False"),
					},
				}),
			}),
			"options" => all!(obj! {
				"description" => "Rendering options",
			}, obj! {
				"type" => obj! {
					optional("includeCRDs") => bool_type().default(true),
					optional("skipTests") => bool_type().default(true),
					optional("skipHooks") => bool_type().default(false),
					optional("createNamespace") => bool_type().default(true),
					optional("timeout") => string_type().default("5m"),
					optional("maxHistory") => int_type().default(10),
					optional("atomic") => bool_type().default(false),
					optional("wait") => bool_type().default(false),
					optional("force") => bool_type().default(false),
					optional("recreatePods") => bool_type().default(false),
					optional("cleanupOnFail") => bool_type().default(false),
					// Post-rendering - Future enhancement
					// Planned: CUE-based post-rendering for resource transformation
					// Would allow users to write CUE templates to modify rendered resources
					// with full access to KubeVela context (appName, namespace, etc.)
					// Requires CUE-in-CUE runtime execution capability
					// postRender?: {
					// 	template: string  // CUE template for transforming resources
					// }
					Doc(optional("cache")) => "Cache configuration",
					optional("cache") => obj! {
						Doc(optional("key")) => "Cache key prefix (defaults to \"{context.appName}-{context.name}\")\nExamples: \"shared\", \"dev-cluster\", \"prod-env\"",
						optional("key") => string_type(),
						Doc(optional("ttl")) => "TTL for this specific chart (overrides automatic detection)\nExamples: \"24h\", \"5m\", \"30s\", \"0\" (disable cache)",
						optional("ttl") => string_type(),
						Doc(optional("immutableTTL")) => "Or specify different TTLs for immutable vs mutable versions.\nWhen omitted, the controller's cluster-wide defaults apply\n(--helm-cache-immutable-ttl default \"24h\",\n--helm-cache-mutable-ttl default \"5m\").",
						optional("immutableTTL") => string_type(),
						optional("mutableTTL") => string_type(),
					},
				},
			}),
		}).into(),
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
					"resourceCount" => fmt!("{}", len(rendered.get("$returns").get("resources"))),
				},
			}),
		}.into(),
		// Every rendered resource is an output, keyed by its position.
		outputs: obj! {
			clauses!(If(rendered.get("$returns").get("resources").is_set()), For("i, res", rendered.get("$returns").get("resources"))) => obj! {
				key(fmt!("helm-resource-{}", i.clone())) => obj! {
					"resource" => res.clone(),
				},
			},
		}.into(),
		// Healthy when every healthStatus criterion holds: the first output of the
		// kind (and name, if given) carries the condition with the expected status.
		status: obj! {
			Let("criteria") => or_else(p("healthStatus"), arr![]),
			Let("failed") => arr![
				each(clauses!(For("c", criteria.clone()), let_in("name", or_else(c.get("resource").get("name"), "")), let_in("want", or_else(c.get("condition").get("status"), "True")), let_in("matching", arr![
					each(clauses!(For("_, r", ctx().get("outputs")), If(and(eq(r.get("kind"), c.get("resource").get("kind")), or(eq(name.clone(), ""), eq(r.get("metadata").get("name"), name.clone()))))), r.clone()),
				]), let_in("met", first_of!(each(clauses!(If(gt(len(matching.clone()), 0)), If(field!(at(matching.clone(), 0), "status", "conditions").is_set())), gt(len(arr![
					each(clauses!(For("cond", field!(at(matching.clone(), 0), "status", "conditions")), If(and(eq(cond.get("type"), c.get("condition").get("type")), eq(cond.get("status"), want.clone())))), cond.clone()),
				]), 0)), false)), If(not(met.clone()))), c.clone()),
			],
			"healthy" => eq(len(failed.clone()), 0),
			"message" => first_of!(each(If(ctx().get("status").get("healthy")), "Deployed"), "Deploying"),
		}.into(),
		..Default::default()
	}
	.publish()
}
