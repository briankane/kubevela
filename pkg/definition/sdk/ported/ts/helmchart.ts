// helmchart, generated from its CUE by structured.GenerateSDK.
import { all, and, at, boolType, call, Clause, clauses, context, cue, decl, Doc, each, embed, enumType, eq, field, firstOf, fmt, For, gt, hidden, If, intType, key, labelAppComponent, labelAppName, labelAppNamespace, len, Let, letIn, listType, local, matches, ne, not, objectType, optional, or, orElse, paramOf, paramRefs, rawParam, stringType, t, usage } from "../../ts/typed";
import { defineComponent } from "../../ts/roles";
import { configMap } from "../../ts/kinds";
import { helm } from "../../ts/workload";

const p = paramRefs();
const ctx = context();
const rendered = hidden("rendered");
const c = local("c");
const cond = local("cond");
const criteria = local("criteria");
const failed = local("failed");
const i = local("i");
const matching = local("matching");
const met = local("met");
const name = local("name");
const opts = local("opts");
const r = local("r");
const rel = local("rel");
const res = local("res");
const velaContext = local("velaContext");
const want = local("want");

console.log(defineComponent({
	name: "helmchart",
	imports: ["vela/helm"],
	more: {
		// The release name and namespace default independently.
		[Let("rel")]: {
			name: stringType.default(ctx.name),
			namespace: stringType.default(ctx.namespace),
			[If(p.release.isSet())]: {
				[If(p.release.name.isSet())]: {
					name: p.release.name,
				},
				[If(p.release.namespace.isSet())]: {
					namespace: p.release.namespace,
				},
			},
		},
		// The cache key defaults to the Application and component.
		[Let("opts")]: {
			[If(p.options.isSet())]: {
				[embed()]: p.options,
			},
			cache: {
				key: stringType.default(fmt`${ctx.appName}-${ctx.name}`),
			},
		},
		// Taken outside $params, whose own context field would otherwise be what
		// context reads there.
		[Let("velaContext")]: {
			appName: ctx.appName,
			appNamespace: ctx.appNamespace,
			name: ctx.name,
			namespace: ctx.namespace,
			[If(ctx.cluster.isSet())]: {
				cluster: ctx.cluster,
			},
		},
		[rendered]: all(helm.Render, {
			$params: {
				chart: p.chart,
				release: rel,
				[If(p.values.isSet())]: {
					values: p.values,
				},
				[If(p.valuesFrom.isSet())]: {
					valuesFrom: p.valuesFrom,
				},
				options: opts,
				// The ownership context the provider labels the resources with.
				context: velaContext,
			},
		}),
	},
	description: "Deploy Helm charts natively in KubeVela without FluxCD",
	labels: {
		"custom.definition.oam.dev/category": "helm",
	},
	params: decl({
		"chart": paramOf({
	[Doc("source")]: "Chart location - automatically detected based on format:\n- OCI: \"oci://ghcr.io/org/charts/app\"\n- Direct URL: \"https://example.com/charts/app-1.0.0.tgz\"\n- Repo chart: \"postgresql\" (requires repoURL to be set)",
	source: stringType,
	[Doc(optional("repoURL"))]: "Repository URL for repository-based charts",
	[optional("repoURL")]: stringType,
	[Doc(optional("version"))]: "Version/tag for repository and OCI charts (ignored for direct URLs)",
	[optional("version")]: stringType.default("latest"),
	[Doc(optional("auth"))]: "Authentication for private chart repositories.\n\nThe referenced Secret MUST be one of:\n  - kubernetes.io/basic-auth       (keys: username, password)\n  - kubernetes.io/dockerconfigjson (key:  .dockerconfigjson)\n  - kubernetes.io/tls              (keys: tls.crt, tls.key; optional ca.crt)\n  - Opaque                         (keys: username+password OR token,\n                                    optionally caFile/certFile/keyFile/insecureSkipTLS,\n                                    plus insecurePlainHTTP for OCI sources only)\n\nBearer tokens (RFC 6750) are honored on any HTTPS chart source\n(Helm repositories and direct .tgz URLs).\nThey MUST NOT be combined with insecureSkipTLS (RFC 6750 mandates TLS),\nMUST NOT be set alongside basic-auth keys in the same Secret, and\nMUST NOT be used with OCI sources (the registry performs its own\nBasic-\u003eBearer exchange per the OCI Distribution Spec).\n\nToken values are passed opaquely per RFC 7519; KubeVela does not\ndecode, validate, or inspect JWT structure or claims. Token freshness,\naudience, and revocation remain the user's responsibility.\n\nThe Secret MUST live in the Application namespace. Any other is\nrejected, the release namespace included (mirrors the valuesFrom\npolicy).",
	[optional("auth")]: {
		[Doc(optional("secretRef"))]: "Reference to a Kubernetes Secret containing credentials.",
		[optional("secretRef")]: {
			[Doc("name")]: "Secret name.",
			name: stringType,
			[Doc(optional("namespace"))]: "Secret namespace. MAY be omitted (defaults to the Application namespace).",
			[optional("namespace")]: stringType,
		},
	},
}).describe("Chart source configuration"),
		"release": all({
			description: "Release configuration (optional - uses context defaults)",
		}, {
			type: {
				[Doc(optional("name"))]: "Release name (defaults to component name)",
				[optional("name")]: stringType.default(ctx.name),
				[Doc(optional("namespace"))]: "Target namespace (defaults to Application namespace)",
				[optional("namespace")]: stringType.default(ctx.namespace),
			},
		}),
		"values": paramOf(objectType).describe("Inline values merged with the highest priority; override everything in valuesFrom.").optional(),
		"valuesFrom": paramOf(listType({
	[Doc("kind")]: usage("Source kind. Only Secret and ConfigMap are supported; OCIRepository is reserved for a future release."),
	kind: enumType("Secret", "ConfigMap"),
	[Doc("name")]: usage("Name of the Secret or ConfigMap."),
	name: stringType,
	[Doc(optional("namespace"))]: usage("Namespace of the Secret or ConfigMap. Defaults to, and MUST be, the Application's own namespace. Any other is rejected, the release namespace included, to prevent cross-tenant reads via the controller's cluster-wide RBAC."),
	[optional("namespace")]: stringType,
	[Doc(optional("key"))]: usage("Key inside .data whose value is parsed as YAML. Defaults to \"values.yaml\" (FluxCD / Helm convention). Only ConfigMap.data and Secret.data are read; ConfigMap.binaryData is rejected."),
	[optional("key")]: stringType,
	[Doc(optional("optional"))]: usage("If true, a missing Secret/ConfigMap or missing key is skipped silently. Parse errors and permission errors still fail the render."),
	[optional("optional")]: boolType.default(false),
})).describe("Additional values sources merged in array order. Later entries override earlier ones on conflict, and inline `values` override everything in valuesFrom. Deep-merges map keys; arrays are replaced (not concatenated); null is preserved. On every reconcile the controller computes a content fingerprint over all referenced sources and folds it into the workflow revision; an external edit to a referenced ConfigMap/Secret triggers a `helm upgrade` on the next reconcile (default resync ~5 min). Sources are read from the control-plane cluster regardless of where the chart is deployed. Suppressed when the `app.oam.dev/publishVersion` annotation is set so explicit pins remain hard.").optional(),
		"healthStatus": all({
			description: "Health status criteria - defines when the Helm deployment is considered healthy",
		}, {
			type: listType({
				[Doc("resource")]: "Resource to check",
				resource: {
					[Doc("kind")]: "Resource kind (e.g., \"Deployment\", \"StatefulSet\", \"Job\", \"Service\")",
					kind: stringType,
					[Doc(optional("name"))]: "Optional: specific resource name (if not specified, checks first of kind)",
					[optional("name")]: stringType,
				},
				[Doc("condition")]: "Health condition to verify.\nThe type must match an actual Kubernetes .status.conditions[].type value.\nCommon condition types by resource kind:\n  Deployment:  \"Available\", \"Progressing\"\n  StatefulSet: \"Available\"\n  Pod:         \"Ready\", \"ContainersReady\", \"Initialized\", \"PodScheduled\"\n  Job:         \"Complete\", \"Failed\"\n  Node:        \"Ready\"\nNote: resources without .status.conditions (e.g., Service, ConfigMap)\nwill always evaluate to unhealthy — do not use them as health criteria.",
				condition: {
					type: stringType,
					[Doc(optional("status"))]: "Expected status (default: \"True\", use \"False\" for conditions like Progressing)",
					[optional("status")]: enumType("True", "False"),
				},
			}),
		}),
		"options": all({
			description: "Rendering options",
		}, {
			type: {
				[optional("includeCRDs")]: boolType.default(true),
				[optional("skipTests")]: boolType.default(true),
				[optional("skipHooks")]: boolType.default(false),
				[optional("createNamespace")]: boolType.default(true),
				[optional("timeout")]: stringType.default("5m"),
				[optional("maxHistory")]: intType.default(10),
				[optional("atomic")]: boolType.default(false),
				[optional("wait")]: boolType.default(false),
				[optional("force")]: boolType.default(false),
				[optional("recreatePods")]: boolType.default(false),
				[optional("cleanupOnFail")]: boolType.default(false),
				// Post-rendering - Future enhancement
				// Planned: CUE-based post-rendering for resource transformation
				// Would allow users to write CUE templates to modify rendered resources
				// with full access to KubeVela context (appName, namespace, etc.)
				// Requires CUE-in-CUE runtime execution capability
				// postRender?: {
				// 	template: string  // CUE template for transforming resources
				// }
				[Doc(optional("cache"))]: "Cache configuration",
				[optional("cache")]: {
					[Doc(optional("key"))]: "Cache key prefix (defaults to \"{context.appName}-{context.name}\")\nExamples: \"shared\", \"dev-cluster\", \"prod-env\"",
					[optional("key")]: stringType,
					[Doc(optional("ttl"))]: "TTL for this specific chart (overrides automatic detection)\nExamples: \"24h\", \"5m\", \"30s\", \"0\" (disable cache)",
					[optional("ttl")]: stringType,
					[Doc(optional("immutableTTL"))]: "Or specify different TTLs for immutable vs mutable versions.\nWhen omitted, the controller's cluster-wide defaults apply\n(--helm-cache-immutable-ttl default \"24h\",\n--helm-cache-mutable-ttl default \"5m\").",
					[optional("immutableTTL")]: stringType,
					[optional("mutableTTL")]: stringType,
				},
			},
		}),
	}),
	// The output is a ConfigMap recording the release, a stable primary
	// resource whatever the chart holds and in whatever order it renders.
	workload: {
		type: "autodetects.core.oam.dev",
		resource: configMap({
			metadata: {
				name: fmt`${rel.name}-helm-release`,
				namespace: rel.namespace,
				labels: {
					[labelAppName]: ctx.appName,
					[labelAppNamespace]: ctx.namespace,
					[labelAppComponent]: ctx.name,
					[If(matches(p.chart.source, "^[A-Za-z0-9]([A-Za-z0-9._-]{0,61}[A-Za-z0-9])?$"))]: {
						"helm.oam.dev/chart": p.chart.source,
					},
				},
				annotations: {
					"helm.oam.dev/chart": p.chart.source,
				},
			},
			data: {
				chartSource: p.chart.source,
				releaseName: rel.name,
				releaseNamespace: rel.namespace,
				[If(p.chart.repoURL.isSet())]: {
					repoURL: p.chart.repoURL,
				},
				[If(p.chart.version.isSet())]: {
					chartVersion: p.chart.version,
				},
				resourceCount: fmt`${len(rendered.$returns.resources)}`,
			},
		}),
	},
	// Every rendered resource is an output, keyed by its position.
	outputs: {
		[clauses(If(rendered.$returns.resources.isSet()), For("i, res", rendered.$returns.resources))]: {
			[key(fmt`helm-resource-${i}`)]: {
				resource: res,
			},
		},
	},
	// Healthy when every healthStatus criterion holds: the first output of the
	// kind (and name, if given) carries the condition with the expected status.
	status: {
		[Let("criteria")]: orElse(p.healthStatus, []),
		[Let("failed")]: [
			each(clauses(For("c", criteria), letIn("name", orElse(c.resource.name, "")), letIn("want", orElse(c.condition.status, "True")), letIn("matching", [
				each(clauses(For("_, r", ctx.outputs), If(and(eq(r.kind, c.resource.kind), or(eq(name, ""), eq(r.metadata.name, name))))), r),
			]), letIn("met", firstOf(each(clauses(If(gt(len(matching), 0)), If(field(at(matching, 0), "status", "conditions").isSet())), gt(len([
				each(clauses(For("cond", field(at(matching, 0), "status", "conditions")), If(and(eq(cond.type, c.condition.type), eq(cond.status, want)))), cond),
			]), 0)), false)), If(not(met))), c),
		],
		healthy: eq(len(failed), 0),
		message: firstOf(each(If(ctx.status.healthy), "Deployed"), "Deploying"),
	},
}));
