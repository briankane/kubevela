"""helmchart, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt
from vela_definitions.define import (If, LABEL_APP_COMPONENT, LABEL_APP_NAME, LABEL_APP_NAMESPACE, Let, and_, at,
                                     bool_type, context, cue, decl, enum_type, eq, field, first_of, gt, hidden,
                                     int_type, key, len_, let_in, list_for, list_for_kv, list_type, local, marked,
                                     matches, not_, obj_for_kv, object_type, only_if, optional, or_, or_else, param_of,
                                     param_refs, spread, string_type)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map
from vela_definitions.workload import HelmRender

p = param_refs()
ctx = context()
rendered = HelmRender.hidden("rendered")
criteria = local("criteria")
failed = local("failed")
opts = local("opts")
rel = local("rel")
velaContext = local("velaContext")

print(define_component(
	"helmchart",
	imports=["vela/helm"],
	more={
		# The release name and namespace default independently.
		Let("rel"): {
			"name": string_type.default(ctx.name),
			"namespace": string_type.default(ctx.namespace),
			If(p.release.is_set()): {
				If(p.release.name.is_set()): {
					"name": p.release.name,
				},
				If(p.release.namespace.is_set()): {
					"namespace": p.release.namespace,
				},
			},
		},
		# The cache key defaults to the Application and component.
		Let("opts"): {
			If(p.options.is_set()): {
				**spread(p.options),
			},
			"cache": {
				"key": string_type.default(fmt("{}-{}", ctx.appName, ctx.name)),
			},
		},
		# Taken outside $params, whose own context field would otherwise be what
		# context reads there.
		Let("velaContext"): {
			"appName": ctx.appName,
			"appNamespace": ctx.appNamespace,
			"name": ctx.name,
			"namespace": ctx.namespace,
			If(ctx.cluster.is_set()): {
				"cluster": ctx.cluster,
			},
		},
		rendered: HelmRender.call_with({
			"chart": p.chart,
			"release": rel,
			If(p.values.is_set()): {
				"values": p.values,
			},
			If(p.valuesFrom.is_set()): {
				"valuesFrom": p.valuesFrom,
			},
			"options": opts,
			# The ownership context the provider labels the resources with.
			"context": velaContext,
		}),
	},
	description="Deploy Helm charts natively in KubeVela without FluxCD",
	labels={
		"custom.definition.oam.dev/category": "helm",
	},
	params=decl({
		"chart": param_of({
	"source": marked(string_type).comment("Chart location - automatically detected based on format:\n- OCI: \"oci://ghcr.io/org/charts/app\"\n- Direct URL: \"https://example.com/charts/app-1.0.0.tgz\"\n- Repo chart: \"postgresql\" (requires repoURL to be set)"),
	optional("repoURL"): marked(string_type).comment("Repository URL for repository-based charts"),
	optional("version"): marked(string_type.default("latest")).comment("Version/tag for repository and OCI charts (ignored for direct URLs)"),
	optional("auth"): marked({
		optional("secretRef"): marked({
			"name": marked(string_type).comment("Secret name."),
			optional("namespace"): marked(string_type).comment("Secret namespace. MAY be omitted (defaults to the Application namespace)."),
		}).comment("Reference to a Kubernetes Secret containing credentials."),
	}).comment("Authentication for private chart repositories.\n\nThe referenced Secret MUST be one of:\n  - kubernetes.io/basic-auth       (keys: username, password)\n  - kubernetes.io/dockerconfigjson (key:  .dockerconfigjson)\n  - kubernetes.io/tls              (keys: tls.crt, tls.key; optional ca.crt)\n  - Opaque                         (keys: username+password OR token,\n                                    optionally caFile/certFile/keyFile/insecureSkipTLS,\n                                    plus insecurePlainHTTP for OCI sources only)\n\nBearer tokens (RFC 6750) are honored on any HTTPS chart source\n(Helm repositories and direct .tgz URLs).\nThey MUST NOT be combined with insecureSkipTLS (RFC 6750 mandates TLS),\nMUST NOT be set alongside basic-auth keys in the same Secret, and\nMUST NOT be used with OCI sources (the registry performs its own\nBasic-\u003eBearer exchange per the OCI Distribution Spec).\n\nToken values are passed opaquely per RFC 7519; KubeVela does not\ndecode, validate, or inspect JWT structure or claims. Token freshness,\naudience, and revocation remain the user's responsibility.\n\nThe Secret MUST live in the Application namespace. Any other is\nrejected, the release namespace included (mirrors the valuesFrom\npolicy).\n\nLeave auth.secretRef out to use a Helm registry added with\n`vela helm registry add`: a registry whose URL serves the chart and\nthat allows the Application's namespace supplies its credentials.\nauth.secretRef, when set, always wins."),
}).describe("Chart source configuration"),
		"release": {
			"description": "Release configuration (optional - uses context defaults)",
			"type": {
				optional("name"): marked(string_type.default(ctx.name)).comment("Release name (defaults to component name)"),
				optional("namespace"): marked(string_type.default(ctx.namespace)).comment("Target namespace (defaults to Application namespace)"),
			},
		},
		"values": param_of(object_type).describe("Inline values merged with the highest priority; override everything in valuesFrom.").optional(),
		"valuesFrom": param_of(list_type({
	"kind": marked(enum_type("Secret", "ConfigMap")).usage("Source kind. Only Secret and ConfigMap are supported; OCIRepository is reserved for a future release."),
	"name": marked(string_type).usage("Name of the Secret or ConfigMap."),
	optional("namespace"): marked(string_type).usage("Namespace of the Secret or ConfigMap. Defaults to, and MUST be, the Application's own namespace. Any other is rejected, the release namespace included, to prevent cross-tenant reads via the controller's cluster-wide RBAC."),
	optional("key"): marked(string_type).usage("Key inside .data whose value is parsed as YAML. Defaults to \"values.yaml\" (FluxCD / Helm convention). Only ConfigMap.data and Secret.data are read; ConfigMap.binaryData is rejected."),
	optional("optional"): marked(bool_type.default(False)).usage("If true, a missing Secret/ConfigMap or missing key is skipped silently. Parse errors and permission errors still fail the render."),
})).describe("Additional values sources merged in array order. Later entries override earlier ones on conflict, and inline `values` override everything in valuesFrom. Deep-merges map keys; arrays are replaced (not concatenated); null is preserved. On every reconcile the controller computes a content fingerprint over all referenced sources and folds it into the workflow revision; an external edit to a referenced ConfigMap/Secret triggers a `helm upgrade` on the next reconcile (default resync ~5 min). Sources are read from the control-plane cluster regardless of where the chart is deployed. Suppressed when the `app.oam.dev/publishVersion` annotation is set so explicit pins remain hard.").optional(),
		"healthStatus": {
			"description": "Health status criteria - defines when the Helm deployment is considered healthy",
			"type": list_type({
				"resource": marked({
					"kind": marked(string_type).comment("Resource kind (e.g., \"Deployment\", \"StatefulSet\", \"Job\", \"Service\")"),
					optional("name"): marked(string_type).comment("Optional: specific resource name (if not specified, checks first of kind)"),
				}).comment("Resource to check"),
				"condition": marked({
					"type": string_type,
					optional("status"): marked(enum_type("True", "False")).comment("Expected status (default: \"True\", use \"False\" for conditions like Progressing)"),
				}).comment("Health condition to verify.\nThe type must match an actual Kubernetes .status.conditions[].type value.\nCommon condition types by resource kind:\n  Deployment:  \"Available\", \"Progressing\"\n  StatefulSet: \"Available\"\n  Pod:         \"Ready\", \"ContainersReady\", \"Initialized\", \"PodScheduled\"\n  Job:         \"Complete\", \"Failed\"\n  Node:        \"Ready\"\nNote: resources without .status.conditions (e.g., Service, ConfigMap)\nwill always evaluate to unhealthy — do not use them as health criteria."),
			}),
		},
		"options": {
			"description": "Rendering options",
			"type": {
				optional("includeCRDs"): bool_type.default(True),
				optional("skipTests"): marked(bool_type.default(True)).comment("+ui:advanced"),
				optional("skipHooks"): marked(bool_type.default(False)).comment("+ui:advanced"),
				optional("createNamespace"): bool_type.default(True),
				optional("timeout"): string_type.default("5m"),
				optional("maxHistory"): marked(int_type.default(10)).comment("+ui:advanced"),
				optional("atomic"): bool_type.default(False),
				optional("wait"): bool_type.default(False),
				optional("force"): marked(bool_type.default(False)).comment("+ui:advanced"),
				optional("recreatePods"): marked(bool_type.default(False)).comment("+ui:advanced"),
				optional("cleanupOnFail"): marked(bool_type.default(False)).comment("+ui:advanced"),
				optional("cache"): marked({
					optional("key"): marked(string_type).comment("Cache key prefix (defaults to \"{context.appName}-{context.name}\")\nExamples: \"shared\", \"dev-cluster\", \"prod-env\""),
					optional("ttl"): marked(string_type).comment("TTL for this specific chart (overrides automatic detection)\nExamples: \"24h\", \"5m\", \"30s\", \"0\" (disable cache)"),
					optional("immutableTTL"): marked(string_type).comment("Or specify different TTLs for immutable vs mutable versions.\nWhen omitted, the controller's cluster-wide defaults apply\n(--helm-cache-immutable-ttl default \"24h\",\n--helm-cache-mutable-ttl default \"5m\")."),
					optional("mutableTTL"): string_type,
				}).comment("Cache configuration\n+ui:advanced"),
				optional("postRender"): marked({
					optional("cue"): marked({
						"template": string_type,
					}).usage("CUE template evaluated once per rendered resource, with that resource bound to context.resource. Its `patch` field is merged back into the resource with trait patch semantics. Producing no `patch` leaves the resource untouched."),
					optional("kustomize"): marked({
						optional("patches"): marked(list_type({
							optional("target"): {
								optional("kind"): string_type,
								optional("name"): string_type,
								optional("namespace"): string_type,
								optional("group"): marked(string_type).comment("+ui:advanced"),
								optional("version"): marked(string_type).comment("+ui:advanced"),
								optional("annotationSelector"): marked(string_type).comment("+ui:advanced"),
								optional("labelSelector"): marked(string_type).comment("+ui:advanced"),
							},
							"patch": string_type,
						})).usage("JSON 6902 or strategic-merge patches (preferred). Each entry needs an inline patch string. target is optional, since a strategic-merge patch names its resource itself."),
						optional("patchesStrategicMerge"): marked(list_type(object_type)).usage("Strategic-merge patches, each shaped like the resource to patch (deprecated in kustomize; prefer patches)."),
						optional("patchesJson6902"): marked(list_type({
							"target": {
								optional("kind"): string_type,
								optional("name"): string_type,
								optional("namespace"): string_type,
								optional("group"): string_type,
								optional("version"): string_type,
							},
							"patch": string_type,
						})).usage("RFC 6902 JSON Patch operations (deprecated; prefer `patches`)."),
						optional("images"): marked(list_type({
							"name": string_type,
							optional("newName"): string_type,
							optional("newTag"): string_type,
							optional("digest"): string_type,
						})).usage("Image tag and/or digest replacements."),
						optional("replicas"): marked(list_type({
							"name": string_type,
							"count": int_type.min(0),
						})).usage("Override replica counts by workload name."),
					}).usage("Kustomize patches applied to rendered manifests. All sub-fields are optional."),
				}).comment("Post-rendering transformations applied after Helm renders manifests\nbut before KubeVela stamps its ownership labels. kustomize runs first,\nthen cue, then KubeVela's labels, so neither can patch the labels away."),
			},
		},
	}),
	# Every rendered resource is an output, keyed by its position.
	outputs={
		**spread(only_if(rendered.returns().resources.is_set(), obj_for_kv(rendered.returns().resources, lambda key_, resource: {
				key(fmt("helm-resource-{}", key_)): {
					"resource": resource,
				},
			}))),
	},
	# Healthy when every healthStatus criterion holds: the first output of the
	# kind (and name, if given) carries the condition with the expected status.
	status={
		Let("criteria"): or_else(p.healthStatus, []),
		Let("failed"): list_for(criteria, lambda criteria2: let_in(or_else(criteria2.resource.name, ""), lambda value: let_in(or_else(criteria2.condition.status, "True"), lambda value2: let_in(list_for_kv(ctx.outputs, lambda key_, output: only_if(and_(eq(output.kind, criteria2.resource.kind), or_(eq(value, ""), eq(output.metadata.name, value))), output)), lambda value3: let_in(first_of(only_if(gt(len_(value3), 0), only_if(field(at(value3, 0), "status", "conditions").is_set(), gt(len_(list_for(field(at(value3, 0), "status", "conditions"), lambda item: only_if(and_(eq(item.type, criteria2.condition.type), eq(item.status, value2)), item))), 0))), False), lambda value4: only_if(not_(value4), criteria2)))))),
		"healthy": eq(len_(failed), 0),
		"message": first_of(only_if(ctx.status.healthy, "Deployed"), "Deploying"),
	},
	# The output is a ConfigMap recording the release, a stable primary
	# resource whatever the chart holds and in whatever order it renders.
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": config_map({
			"metadata": {
				"name": fmt("{}-helm-release", rel.name),
				"namespace": rel.namespace,
				"labels": {
					LABEL_APP_NAME: ctx.appName,
					LABEL_APP_NAMESPACE: ctx.namespace,
					LABEL_APP_COMPONENT: ctx.name,
					If(matches(p.chart.source, "^[A-Za-z0-9]([A-Za-z0-9._-]{0,61}[A-Za-z0-9])?$")): {
						"helm.oam.dev/chart": p.chart.source,
					},
				},
				"annotations": {
					"helm.oam.dev/chart": p.chart.source,
				},
			},
			"data": {
				"chartSource": p.chart.source,
				"releaseName": rel.name,
				"releaseNamespace": rel.namespace,
				If(p.chart.repoURL.is_set()): {
					"repoURL": p.chart.repoURL,
				},
				If(p.chart.version.is_set()): {
					"chartVersion": p.chart.version,
				},
				"resourceCount": fmt("{}", len_(rendered.returns().resources)),
			},
		}),
	},
))
