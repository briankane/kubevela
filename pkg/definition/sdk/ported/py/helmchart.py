"""helmchart, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, LABEL_APP_COMPONENT, LABEL_APP_NAME, LABEL_APP_NAMESPACE,
                                     Let, NULL, all_of, and_, at, bool_type, call, clauses, context, cue, decl, each,
                                     embed, enum_type, eq, field, first_of, gt, hidden, int_type, key, len_, let_in,
                                     list_type, local, matches, ne, not_, object_type, optional, or_, or_else, param_of,
                                     param_refs, raw_param, string_type, usage)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map
from vela_definitions.workload import HelmRender

p = param_refs()
ctx = context()
rendered = hidden("rendered")
c = local("c")
cond = local("cond")
criteria = local("criteria")
failed = local("failed")
i = local("i")
matching = local("matching")
met = local("met")
name = local("name")
opts = local("opts")
r = local("r")
rel = local("rel")
res = local("res")
velaContext = local("velaContext")
want = local("want")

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
				embed(): p.options,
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
		rendered: all_of(HelmRender, {
			"$params": {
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
			},
		}),
	},
	description="Deploy Helm charts natively in KubeVela without FluxCD",
	labels={
		"custom.definition.oam.dev/category": "helm",
	},
	params=decl({
		"chart": param_of({
	Doc("source"): "Chart location - automatically detected based on format:\n- OCI: \"oci://ghcr.io/org/charts/app\"\n- Direct URL: \"https://example.com/charts/app-1.0.0.tgz\"\n- Repo chart: \"postgresql\" (requires repoURL to be set)",
	"source": string_type,
	Doc(optional("repoURL")): "Repository URL for repository-based charts",
	optional("repoURL"): string_type,
	Doc(optional("version")): "Version/tag for repository and OCI charts (ignored for direct URLs)",
	optional("version"): string_type.default("latest"),
	Doc(optional("auth")): "Authentication for private chart repositories.\n\nThe referenced Secret MUST be one of:\n  - kubernetes.io/basic-auth       (keys: username, password)\n  - kubernetes.io/dockerconfigjson (key:  .dockerconfigjson)\n  - kubernetes.io/tls              (keys: tls.crt, tls.key; optional ca.crt)\n  - Opaque                         (keys: username+password OR token,\n                                    optionally caFile/certFile/keyFile/insecureSkipTLS,\n                                    plus insecurePlainHTTP for OCI sources only)\n\nBearer tokens (RFC 6750) are honored on any HTTPS chart source\n(Helm repositories and direct .tgz URLs).\nThey MUST NOT be combined with insecureSkipTLS (RFC 6750 mandates TLS),\nMUST NOT be set alongside basic-auth keys in the same Secret, and\nMUST NOT be used with OCI sources (the registry performs its own\nBasic-\u003eBearer exchange per the OCI Distribution Spec).\n\nToken values are passed opaquely per RFC 7519; KubeVela does not\ndecode, validate, or inspect JWT structure or claims. Token freshness,\naudience, and revocation remain the user's responsibility.\n\nThe Secret MUST live in the Application namespace. Any other is\nrejected, the release namespace included (mirrors the valuesFrom\npolicy).",
	optional("auth"): {
		Doc(optional("secretRef")): "Reference to a Kubernetes Secret containing credentials.",
		optional("secretRef"): {
			Doc("name"): "Secret name.",
			"name": string_type,
			Doc(optional("namespace")): "Secret namespace. MAY be omitted (defaults to the Application namespace).",
			optional("namespace"): string_type,
		},
	},
}).describe("Chart source configuration"),
		"release": all_of({
			"description": "Release configuration (optional - uses context defaults)",
		}, {
			"type": {
				Doc(optional("name")): "Release name (defaults to component name)",
				optional("name"): string_type.default(ctx.name),
				Doc(optional("namespace")): "Target namespace (defaults to Application namespace)",
				optional("namespace"): string_type.default(ctx.namespace),
			},
		}),
		"values": param_of(object_type).describe("Inline values merged with the highest priority; override everything in valuesFrom.").optional(),
		"valuesFrom": param_of(list_type({
	Doc("kind"): usage("Source kind. Only Secret and ConfigMap are supported; OCIRepository is reserved for a future release."),
	"kind": enum_type("Secret", "ConfigMap"),
	Doc("name"): usage("Name of the Secret or ConfigMap."),
	"name": string_type,
	Doc(optional("namespace")): usage("Namespace of the Secret or ConfigMap. Defaults to, and MUST be, the Application's own namespace. Any other is rejected, the release namespace included, to prevent cross-tenant reads via the controller's cluster-wide RBAC."),
	optional("namespace"): string_type,
	Doc(optional("key")): usage("Key inside .data whose value is parsed as YAML. Defaults to \"values.yaml\" (FluxCD / Helm convention). Only ConfigMap.data and Secret.data are read; ConfigMap.binaryData is rejected."),
	optional("key"): string_type,
	Doc(optional("optional")): usage("If true, a missing Secret/ConfigMap or missing key is skipped silently. Parse errors and permission errors still fail the render."),
	optional("optional"): bool_type.default(False),
})).describe("Additional values sources merged in array order. Later entries override earlier ones on conflict, and inline `values` override everything in valuesFrom. Deep-merges map keys; arrays are replaced (not concatenated); null is preserved. On every reconcile the controller computes a content fingerprint over all referenced sources and folds it into the workflow revision; an external edit to a referenced ConfigMap/Secret triggers a `helm upgrade` on the next reconcile (default resync ~5 min). Sources are read from the control-plane cluster regardless of where the chart is deployed. Suppressed when the `app.oam.dev/publishVersion` annotation is set so explicit pins remain hard.").optional(),
		"healthStatus": all_of({
			"description": "Health status criteria - defines when the Helm deployment is considered healthy",
		}, {
			"type": list_type({
				Doc("resource"): "Resource to check",
				"resource": {
					Doc("kind"): "Resource kind (e.g., \"Deployment\", \"StatefulSet\", \"Job\", \"Service\")",
					"kind": string_type,
					Doc(optional("name")): "Optional: specific resource name (if not specified, checks first of kind)",
					optional("name"): string_type,
				},
				Doc("condition"): "Health condition to verify.\nThe type must match an actual Kubernetes .status.conditions[].type value.\nCommon condition types by resource kind:\n  Deployment:  \"Available\", \"Progressing\"\n  StatefulSet: \"Available\"\n  Pod:         \"Ready\", \"ContainersReady\", \"Initialized\", \"PodScheduled\"\n  Job:         \"Complete\", \"Failed\"\n  Node:        \"Ready\"\nNote: resources without .status.conditions (e.g., Service, ConfigMap)\nwill always evaluate to unhealthy — do not use them as health criteria.",
				"condition": {
					"type": string_type,
					Doc(optional("status")): "Expected status (default: \"True\", use \"False\" for conditions like Progressing)",
					optional("status"): enum_type("True", "False"),
				},
			}),
		}),
		"options": all_of({
			"description": "Rendering options",
		}, {
			"type": {
				optional("includeCRDs"): bool_type.default(True),
				optional("skipTests"): bool_type.default(True),
				optional("skipHooks"): bool_type.default(False),
				optional("createNamespace"): bool_type.default(True),
				optional("timeout"): string_type.default("5m"),
				optional("maxHistory"): int_type.default(10),
				optional("atomic"): bool_type.default(False),
				optional("wait"): bool_type.default(False),
				optional("force"): bool_type.default(False),
				optional("recreatePods"): bool_type.default(False),
				optional("cleanupOnFail"): bool_type.default(False),
				# Post-rendering - Future enhancement
				# Planned: CUE-based post-rendering for resource transformation
				# Would allow users to write CUE templates to modify rendered resources
				# with full access to KubeVela context (appName, namespace, etc.)
				# Requires CUE-in-CUE runtime execution capability
				# postRender?: {
				# 	template: string  // CUE template for transforming resources
				# }
				Doc(optional("cache")): "Cache configuration",
				optional("cache"): {
					Doc(optional("key")): "Cache key prefix (defaults to \"{context.appName}-{context.name}\")\nExamples: \"shared\", \"dev-cluster\", \"prod-env\"",
					optional("key"): string_type,
					Doc(optional("ttl")): "TTL for this specific chart (overrides automatic detection)\nExamples: \"24h\", \"5m\", \"30s\", \"0\" (disable cache)",
					optional("ttl"): string_type,
					Doc(optional("immutableTTL")): "Or specify different TTLs for immutable vs mutable versions.\nWhen omitted, the controller's cluster-wide defaults apply\n(--helm-cache-immutable-ttl default \"24h\",\n--helm-cache-mutable-ttl default \"5m\").",
					optional("immutableTTL"): string_type,
					optional("mutableTTL"): string_type,
				},
			},
		}),
	}),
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
				"resourceCount": fmt("{}", len_(rendered["$returns"].resources)),
			},
		}),
	},
	# Every rendered resource is an output, keyed by its position.
	outputs={
		clauses(If(rendered["$returns"].resources.is_set()), For("i, res", rendered["$returns"].resources)): {
			key(fmt("helm-resource-{}", i)): {
				"resource": res,
			},
		},
	},
	# Healthy when every healthStatus criterion holds: the first output of the
	# kind (and name, if given) carries the condition with the expected status.
	status={
		Let("criteria"): or_else(p.healthStatus, []),
		Let("failed"): [
			each(clauses(For("c", criteria), let_in("name", or_else(c.resource.name, "")), let_in("want", or_else(c.condition.status, "True")), let_in("matching", [
				each(clauses(For("_, r", ctx.outputs), If(and_(eq(r.kind, c.resource.kind), or_(eq(name, ""), eq(r.metadata.name, name))))), r),
			]), let_in("met", first_of(each(clauses(If(gt(len_(matching), 0)), If(field(at(matching, 0), "status", "conditions").is_set())), gt(len_([
				each(clauses(For("cond", field(at(matching, 0), "status", "conditions")), If(and_(eq(cond.type, c.condition.type), eq(cond.status, want)))), cond),
			]), 0)), False)), If(not_(met))), c),
		],
		"healthy": eq(len_(failed), 0),
		"message": first_of(each(If(ctx.status.healthy), "Deployed"), "Deploying"),
	},
))
