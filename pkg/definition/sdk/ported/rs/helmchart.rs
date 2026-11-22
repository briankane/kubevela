// helmchart, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// helmchart publishes helmchart.
pub fn helmchart() -> String {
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
			Let("opts") => cue(r#"{
	if params.options.value != _|_ {
		params.options.value
	}
	cache: key: *"\(context.appName)-\(context.name)" | string
}"#),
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
			"_rendered" => all!(cue("helm.#Render"), obj! {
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
			"chart" => t::cue(r#"{
	// Chart location - automatically detected based on format:
	// - OCI: "oci://ghcr.io/org/charts/app"
	// - Direct URL: "https://example.com/charts/app-1.0.0.tgz"
	// - Repo chart: "postgresql" (requires repoURL to be set)
	source: string

	// Repository URL for repository-based charts
	repoURL?: string

	// Version/tag for repository and OCI charts (ignored for direct URLs)
	version?: string | *"latest"

	// Authentication for private chart repositories.
	//
	// The referenced Secret MUST be one of:
	//   - kubernetes.io/basic-auth       (keys: username, password)
	//   - kubernetes.io/dockerconfigjson (key:  .dockerconfigjson)
	//   - kubernetes.io/tls              (keys: tls.crt, tls.key; optional ca.crt)
	//   - Opaque                         (keys: username+password OR token,
	//                                     optionally caFile/certFile/keyFile/insecureSkipTLS,
	//                                     plus insecurePlainHTTP for OCI sources only)
	//
	// Bearer tokens (RFC 6750) are honored on any HTTPS chart source
	// (Helm repositories and direct .tgz URLs).
	// They MUST NOT be combined with insecureSkipTLS (RFC 6750 mandates TLS),
	// MUST NOT be set alongside basic-auth keys in the same Secret, and
	// MUST NOT be used with OCI sources (the registry performs its own
	// Basic->Bearer exchange per the OCI Distribution Spec).
	//
	// Token values are passed opaquely per RFC 7519; KubeVela does not
	// decode, validate, or inspect JWT structure or claims. Token freshness,
	// audience, and revocation remain the user's responsibility.
	//
	// The Secret MUST live in the Application namespace. Any other is
	// rejected, the release namespace included (mirrors the valuesFrom
	// policy).
	auth?: {
		// Reference to a Kubernetes Secret containing credentials.
		secretRef?: {
			// Secret name.
			name: string
			// Secret namespace. MAY be omitted (defaults to the Application namespace).
			namespace?: string
		}
	}
}"#).describe("Chart source configuration"),
			"release" => raw_param(r#"{
	description: "Release configuration (optional - uses context defaults)"
} & {
	type: {
		// Release name (defaults to component name)
		name?: string | *context.name
		// Target namespace (defaults to Application namespace)
		namespace?: string | *context.namespace
	}
}"#),
			"values" => t::cue("{...}").describe("Inline values merged with the highest priority; override everything in valuesFrom.").optional(),
			"valuesFrom" => t::cue(r#"[...{
	// +usage=Source kind. Only Secret and ConfigMap are supported; OCIRepository is reserved for a future release.
	kind: "Secret" | "ConfigMap"
	// +usage=Name of the Secret or ConfigMap.
	name: string
	// +usage=Namespace of the Secret or ConfigMap. Defaults to, and MUST be, the Application's own namespace. Any other is rejected, the release namespace included, to prevent cross-tenant reads via the controller's cluster-wide RBAC.
	namespace?: string
	// +usage=Key inside .data whose value is parsed as YAML. Defaults to "values.yaml" (FluxCD / Helm convention). Only ConfigMap.data and Secret.data are read; ConfigMap.binaryData is rejected.
	key?: string
	// +usage=If true, a missing Secret/ConfigMap or missing key is skipped silently. Parse errors and permission errors still fail the render.
	optional?: bool | *false
}]"#).describe("Additional values sources merged in array order. Later entries override earlier ones on conflict, and inline `values` override everything in valuesFrom. Deep-merges map keys; arrays are replaced (not concatenated); null is preserved. On every reconcile the controller computes a content fingerprint over all referenced sources and folds it into the workflow revision; an external edit to a referenced ConfigMap/Secret triggers a `helm upgrade` on the next reconcile (default resync ~5 min). Sources are read from the control-plane cluster regardless of where the chart is deployed. Suppressed when the `app.oam.dev/publishVersion` annotation is set so explicit pins remain hard.").optional(),
			"healthStatus" => raw_param(r#"{
	description: "Health status criteria - defines when the Helm deployment is considered healthy"
} & {
	type: [...{
		// Resource to check
		resource: {
			// Resource kind (e.g., "Deployment", "StatefulSet", "Job", "Service")
			kind: string
			// Optional: specific resource name (if not specified, checks first of kind)
			name?: string
		}
		// Health condition to verify.
		// The type must match an actual Kubernetes .status.conditions[].type value.
		// Common condition types by resource kind:
		//   Deployment:  "Available", "Progressing"
		//   StatefulSet: "Available"
		//   Pod:         "Ready", "ContainersReady", "Initialized", "PodScheduled"
		//   Job:         "Complete", "Failed"
		//   Node:        "Ready"
		// Note: resources without .status.conditions (e.g., Service, ConfigMap)
		// will always evaluate to unhealthy — do not use them as health criteria.
		condition: {
			type: string
			// Expected status (default: "True", use "False" for conditions like Progressing)
			status?: "True" | "False"
		}
	}]
}"#),
			"options" => raw_param(r#"{
	description: "Rendering options"
} & {
	type: {
		includeCRDs?:     bool | *true   // Install CRDs from the chart's crds/ directory
		skipTests?:       bool | *true   // Skip test resources
		skipHooks?:       bool | *false  // Skip hook resources
		createNamespace?: bool | *true   // Create namespace if it doesn't exist
		timeout?:         string | *"5m" // Rendering and wait timeout (Helm SDK uses one value for both)
		maxHistory?:      int | *10      // Revisions to keep (upgrade-only; ignored on first install)
		atomic?:          bool | *false  // Rollback on failure
		wait?:            bool | *false  // Wait for resources to become ready
		force?:           bool | *false  // Force resource updates
		recreatePods?:    bool | *false  // Recreate pods (upgrade-only; ignored on first install)
		cleanupOnFail?:   bool | *false  // Cleanup on failure (upgrade-only; ignored on first install)

		// Cache configuration
		cache?: {
			// Cache key prefix (defaults to "{context.appName}-{context.name}")
			// Examples: "shared", "dev-cluster", "prod-env"
			key?: string
			// TTL for this specific chart (overrides automatic detection)
			// Examples: "24h", "5m", "30s", "0" (disable cache)
			ttl?: string
			// Or specify different TTLs for immutable vs mutable versions.
			// When omitted, the controller's cluster-wide defaults apply
			// (--helm-cache-immutable-ttl default "24h",
			// --helm-cache-mutable-ttl default "5m").
			immutableTTL?: string // TTL for semantic versions (1.2.3, v2.0.0)
			mutableTTL?:   string // TTL for mutable tags (latest, dev, main)
		}

		// Post-rendering - Future enhancement
		// Planned: CUE-based post-rendering for resource transformation
		// Would allow users to write CUE templates to modify rendered resources
		// with full access to KubeVela context (appName, namespace, etc.)
		// Requires CUE-in-CUE runtime execution capability
		// postRender?: {
		// 	template: string  // CUE template for transforming resources
		// }
	}
}"#),
		}).into(),
		// The output is a ConfigMap recording the release, a stable primary
		// resource whatever the chart holds and in whatever order it renders.
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => obj! {
				"apiVersion" => "v1",
				"kind" => "ConfigMap",
				"metadata" => obj! {
					"name" => cue("\"\\(rel.name)-helm-release\""),
					"namespace" => rel.get("namespace"),
					"labels" => obj! {
						"app.oam.dev/name" => ctx().get("appName"),
						"app.oam.dev/namespace" => ctx().get("namespace"),
						"app.oam.dev/component" => ctx().get("name"),
						If(cue("params.chart.value.source =~ \"^[A-Za-z0-9]([A-Za-z0-9._-]{0,61}[A-Za-z0-9])?$\"")) => obj! {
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
					"resourceCount" => cue("\"\\(len(_rendered.$returns.resources))\""),
				},
			},
		}.into(),
		// Every rendered resource is an output, keyed by its position.
		outputs: cue(r#"{
	if _rendered.$returns.resources != _|_ for i, res in _rendered.$returns.resources {
		"helm-resource-\(i)": resource: res
	}
}"#).into(),
		// Healthy when every healthStatus criterion holds: the first output of the
		// kind (and name, if given) carries the condition with the expected status.
		status: obj! {
			Let("criteria") => or_else(p("healthStatus"), arr![]),
			Let("failed") => cue(r#"[for c in criteria
	let name = [if c.resource.name != _|_ {c.resource.name}, ""][0]
	let want = [if c.condition.status != _|_ {c.condition.status}, "True"][0]
	let matching = [for _, r in context.outputs if r.kind == c.resource.kind && (name == "" || r.metadata.name == name) {r}]
	let met = [
		if len(matching) > 0 if matching[0].status.conditions != _|_ {
			len([for cond in matching[0].status.conditions if cond.type == c.condition.type && cond.status == want {cond}]) > 0
		},
		false,
	][0]
	if !met {c}]"#),
			"healthy" => eq(cue("len(failed)"), 0),
			"message" => cue("[if context.status.healthy {\"Deployed\"}, \"Deploying\"][0]"),
		}.into(),
		..Default::default()
	}
	.publish()
}
