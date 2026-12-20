import (
	"vela/definition"
	"vela/helm"
)

"helmchart": definition.#Component & {
	description: "Deploy Helm charts natively in KubeVela without FluxCD"
	labels: "custom.definition.oam.dev/category": "helm"

	params: {
		chart: {
			required:    true
			description: "Chart source configuration"
			type: {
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
				//
				// Leave auth.secretRef out to use a Helm registry added with
				// `vela helm registry add`: a registry whose URL serves the chart and
				// that allows the Application's namespace supplies its credentials.
				// auth.secretRef, when set, always wins.
				auth?: {
					// Reference to a Kubernetes Secret containing credentials.
					secretRef?: {
						// Secret name.
						name: string
						// Secret namespace. MAY be omitted (defaults to the Application namespace).
						namespace?: string
					}
				}
			}
		}

		release: description: "Release configuration (optional - uses context defaults)"
		release: type: {
			// Release name (defaults to component name)
			name?: string | *context.name
			// Target namespace (defaults to Application namespace)
			namespace?: string | *context.namespace
		}

		values: {type: {...}, description: "Inline values merged with the highest priority; override everything in valuesFrom."}

		valuesFrom: {
			description: "Additional values sources merged in array order. Later entries override earlier ones on conflict, and inline `values` override everything in valuesFrom. Deep-merges map keys; arrays are replaced (not concatenated); null is preserved. On every reconcile the controller computes a content fingerprint over all referenced sources and folds it into the workflow revision; an external edit to a referenced ConfigMap/Secret triggers a `helm upgrade` on the next reconcile (default resync ~5 min). Sources are read from the control-plane cluster regardless of where the chart is deployed. Suppressed when the `app.oam.dev/publishVersion` annotation is set so explicit pins remain hard."
			type: [...{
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
			}]
		}

		healthStatus: description: "Health status criteria - defines when the Helm deployment is considered healthy"
		healthStatus: type: [...{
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

		options: description: "Rendering options"
		options: type: {
			includeCRDs?: bool | *true // Install CRDs from the chart's crds/ directory
			// +ui:advanced
			skipTests?: bool | *true // Skip test resources
			// +ui:advanced
			skipHooks?:       bool | *false  // Skip hook resources
			createNamespace?: bool | *true   // Create namespace if it doesn't exist
			timeout?:         string | *"5m" // Rendering and wait timeout (Helm SDK uses one value for both)
			// +ui:advanced
			maxHistory?: int | *10     // Revisions to keep (upgrade-only; ignored on first install)
			atomic?:     bool | *false // Rollback on failure
			wait?:       bool | *false // Wait for resources to become ready
			// +ui:advanced
			force?: bool | *false // Force resource updates
			// +ui:advanced
			recreatePods?: bool | *false // Recreate pods (upgrade-only; ignored on first install)
			// +ui:advanced
			cleanupOnFail?: bool | *false // Cleanup on failure (upgrade-only; ignored on first install)

			// Cache configuration
			// +ui:advanced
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

			// Post-rendering transformations applied after Helm renders manifests
			// but before KubeVela stamps its ownership labels. kustomize runs first,
			// then cue, then KubeVela's labels, so neither can patch the labels away.
			postRender?: {
				// +usage=CUE template evaluated once per rendered resource, with that resource bound to context.resource. Its `patch` field is merged back into the resource with trait patch semantics. Producing no `patch` leaves the resource untouched.
				cue?: {
					template: string
				}
				// +usage=Kustomize patches applied to rendered manifests. All sub-fields are optional.
				kustomize?: {
					// +usage=JSON 6902 or strategic-merge patches (preferred). Each entry needs an inline patch string. target is optional, since a strategic-merge patch names its resource itself.
					patches?: [...{
						target?: {
							kind?:      string
							name?:      string
							namespace?: string
							// +ui:advanced
							group?: string
							// +ui:advanced
							version?: string
							// +ui:advanced
							annotationSelector?: string
							// +ui:advanced
							labelSelector?: string
						}
						patch: string
					}]
					// +usage=Strategic-merge patches, each shaped like the resource to patch (deprecated in kustomize; prefer patches).
					patchesStrategicMerge?: [...{...}]
					// +usage=RFC 6902 JSON Patch operations (deprecated; prefer `patches`).
					patchesJson6902?: [...{
						target: {
							kind?:      string
							name?:      string
							namespace?: string
							group?:     string
							version?:   string
						}
						patch: string
					}]
					// +usage=Image tag and/or digest replacements.
					images?: [...{
						name:     string
						newName?: string
						newTag?:  string
						digest?:  string
					}]
					// +usage=Override replica counts by workload name.
					replicas?: [...{
						name:  string
						count: int & >=0
					}]
				}
			}
		}
	}

	// The release name and namespace default independently.
	let rel = {
		name:      *context.name | string
		namespace: *context.namespace | string
		if params.release.value != _|_ {
			if params.release.value.name != _|_ {
				name: params.release.value.name
			}
			if params.release.value.namespace != _|_ {
				namespace: params.release.value.namespace
			}
		}
	}

	// The cache key defaults to the Application and component.
	let opts = {
		if params.options.value != _|_ {
			params.options.value
		}
		cache: key: *"\(context.appName)-\(context.name)" | string
	}

	// Taken outside $params, whose own context field would otherwise be what
	// context reads there.
	let velaContext = {
		appName:      context.appName
		appNamespace: context.appNamespace
		name:         context.name
		namespace:    context.namespace
		if context.cluster != _|_ {
			cluster: context.cluster
		}
	}

	_rendered: helm.#Render & {
		$params: {
			chart:   params.chart.value
			release: rel
			if params.values.value != _|_ {
				values: params.values.value
			}
			if params.valuesFrom.value != _|_ {
				valuesFrom: params.valuesFrom.value
			}
			options: opts
			// The ownership context the provider labels the resources with.
			"context": velaContext
		}
	}

	// The output is a ConfigMap recording the release, a stable primary
	// resource whatever the chart holds and in whatever order it renders.
	workload: type: "autodetects.core.oam.dev"
	workload: resource: {
		apiVersion: "v1"
		kind:       "ConfigMap"
		metadata: {
			name:      "\(rel.name)-helm-release"
			namespace: rel.namespace
			labels: {
				"app.oam.dev/name":      context.appName
				"app.oam.dev/namespace": context.namespace
				"app.oam.dev/component": context.name
				// Only a source that is a valid label value (1-63 chars,
				// alphanumeric and `.-_`, starting and ending alphanumeric) is a
				// label; the annotation always carries it.
				if params.chart.value.source =~ "^[A-Za-z0-9]([A-Za-z0-9._-]{0,61}[A-Za-z0-9])?$" {
					"helm.oam.dev/chart": params.chart.value.source
				}
			}
			annotations: "helm.oam.dev/chart": params.chart.value.source
		}
		data: {
			chartSource:      params.chart.value.source
			releaseName:      rel.name
			releaseNamespace: rel.namespace
			if params.chart.value.repoURL != _|_ {
				repoURL: params.chart.value.repoURL
			}
			if params.chart.value.version != _|_ {
				chartVersion: params.chart.value.version
			}
			resourceCount: "\(len(_rendered.$returns.resources))"
		}
	}

	// Every rendered resource is an output, keyed by its position.
	outputs: {
		if _rendered.$returns.resources != _|_ for i, res in _rendered.$returns.resources {
			"helm-resource-\(i)": resource: res
		}
	}

	// Healthy when every healthStatus criterion holds: the first output of the
	// kind (and name, if given) carries the condition with the expected status.
	status: {
		let criteria = [if params.healthStatus.value != _|_ {params.healthStatus.value}, []][0]
		let failed = [for c in criteria
			let name = [if c.resource.name != _|_ {c.resource.name}, ""][0]
			let want = [if c.condition.status != _|_ {c.condition.status}, "True"][0]
			let matching = [for _, r in context.outputs if r.kind == c.resource.kind && (name == "" || r.metadata.name == name) {r}]
			let met = [
				if len(matching) > 0 if matching[0].status.conditions != _|_ {
					len([for cond in matching[0].status.conditions if cond.type == c.condition.type && cond.status == want {cond}]) > 0
				},
				false,
			][0]
			if !met {c}]
		healthy: len(failed) == 0
		message: [if context.status.healthy {"Deployed"}, "Deploying"][0]
	}
}
