// helmchart, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.workload.*

private val rendered = hidden("rendered")
private val c = local("c")
private val cond = local("cond")
private val criteria = local("criteria")
private val failed = local("failed")
private val i = local("i")
private val matching = local("matching")
private val met = local("met")
private val name = local("name")
private val opts = local("opts")
private val r = local("r")
private val rel = local("rel")
private val res = local("res")
private val velaContext = local("velaContext")
private val want = local("want")

/** helmchart publishes helmchart. */
fun helmchart(): String = defineComponent(
	name = "helmchart",
	imports = listOf("vela/helm"),
	more = obj(
		// The release name and namespace default independently.
		Let("rel") to obj(
			"name" to stringType.default(ctx["name"]),
			"namespace" to stringType.default(ctx["namespace"]),
			If(p("release").isSet()) to obj(
				If(p("release")["name"].isSet()) to obj(
					"name" to p("release")["name"],
				),
				If(p("release")["namespace"].isSet()) to obj(
					"namespace" to p("release")["namespace"],
				),
			),
		),
		// The cache key defaults to the Application and component.
		Let("opts") to obj(
			If(p("options").isSet()) to obj(
				embed() to p("options"),
			),
			"cache" to obj(
				"key" to stringType.default(fmt("{}-{}", ctx["appName"], ctx["name"])),
			),
		),
		// Taken outside $params, whose own context field would otherwise be what
		// context reads there.
		Let("velaContext") to obj(
			"appName" to ctx["appName"],
			"appNamespace" to ctx["appNamespace"],
			"name" to ctx["name"],
			"namespace" to ctx["namespace"],
			If(ctx["cluster"].isSet()) to obj(
				"cluster" to ctx["cluster"],
			),
		),
		rendered to all(HelmRender, obj(
			"\$params" to obj(
				"chart" to p("chart"),
				"release" to rel,
				If(p("values").isSet()) to obj(
					"values" to p("values"),
				),
				If(p("valuesFrom").isSet()) to obj(
					"valuesFrom" to p("valuesFrom"),
				),
				"options" to opts,
				// The ownership context the provider labels the resources with.
				"context" to velaContext,
			),
		)),
	),
	description = "Deploy Helm charts natively in KubeVela without FluxCD",
	labels = obj(
		"custom.definition.oam.dev/category" to "helm",
	),
	params = decl(obj(
		"chart" to paramOf(obj(
			Doc("source") to "Chart location - automatically detected based on format:\n- OCI: \"oci://ghcr.io/org/charts/app\"\n- Direct URL: \"https://example.com/charts/app-1.0.0.tgz\"\n- Repo chart: \"postgresql\" (requires repoURL to be set)",
			"source" to stringType,
			Doc(optional("repoURL")) to "Repository URL for repository-based charts",
			optional("repoURL") to stringType,
			Doc(optional("version")) to "Version/tag for repository and OCI charts (ignored for direct URLs)",
			optional("version") to stringType.default("latest"),
			Doc(optional("auth")) to "Authentication for private chart repositories.\n\nThe referenced Secret MUST be one of:\n  - kubernetes.io/basic-auth       (keys: username, password)\n  - kubernetes.io/dockerconfigjson (key:  .dockerconfigjson)\n  - kubernetes.io/tls              (keys: tls.crt, tls.key; optional ca.crt)\n  - Opaque                         (keys: username+password OR token,\n                                    optionally caFile/certFile/keyFile/insecureSkipTLS,\n                                    plus insecurePlainHTTP for OCI sources only)\n\nBearer tokens (RFC 6750) are honored on any HTTPS chart source\n(Helm repositories and direct .tgz URLs).\nThey MUST NOT be combined with insecureSkipTLS (RFC 6750 mandates TLS),\nMUST NOT be set alongside basic-auth keys in the same Secret, and\nMUST NOT be used with OCI sources (the registry performs its own\nBasic->Bearer exchange per the OCI Distribution Spec).\n\nToken values are passed opaquely per RFC 7519; KubeVela does not\ndecode, validate, or inspect JWT structure or claims. Token freshness,\naudience, and revocation remain the user's responsibility.\n\nThe Secret MUST live in the Application namespace. Any other is\nrejected, the release namespace included (mirrors the valuesFrom\npolicy).",
			optional("auth") to obj(
				Doc(optional("secretRef")) to "Reference to a Kubernetes Secret containing credentials.",
				optional("secretRef") to obj(
					Doc("name") to "Secret name.",
					"name" to stringType,
					Doc(optional("namespace")) to "Secret namespace. MAY be omitted (defaults to the Application namespace).",
					optional("namespace") to stringType,
				),
			),
		)).describe("Chart source configuration"),
		"release" to all(obj(
			"description" to "Release configuration (optional - uses context defaults)",
		), obj(
			"type" to obj(
				Doc(optional("name")) to "Release name (defaults to component name)",
				optional("name") to stringType.default(ctx["name"]),
				Doc(optional("namespace")) to "Target namespace (defaults to Application namespace)",
				optional("namespace") to stringType.default(ctx["namespace"]),
			),
		)),
		"values" to paramOf(objectType).describe("Inline values merged with the highest priority; override everything in valuesFrom.").optional(),
		"valuesFrom" to paramOf(listType(obj(
			Doc("kind") to usage("Source kind. Only Secret and ConfigMap are supported; OCIRepository is reserved for a future release."),
			"kind" to enumType("Secret", "ConfigMap"),
			Doc("name") to usage("Name of the Secret or ConfigMap."),
			"name" to stringType,
			Doc(optional("namespace")) to usage("Namespace of the Secret or ConfigMap. Defaults to, and MUST be, the Application's own namespace. Any other is rejected, the release namespace included, to prevent cross-tenant reads via the controller's cluster-wide RBAC."),
			optional("namespace") to stringType,
			Doc(optional("key")) to usage("Key inside .data whose value is parsed as YAML. Defaults to \"values.yaml\" (FluxCD / Helm convention). Only ConfigMap.data and Secret.data are read; ConfigMap.binaryData is rejected."),
			optional("key") to stringType,
			Doc(optional("optional")) to usage("If true, a missing Secret/ConfigMap or missing key is skipped silently. Parse errors and permission errors still fail the render."),
			optional("optional") to boolType.default(false),
		))).describe("Additional values sources merged in array order. Later entries override earlier ones on conflict, and inline `values` override everything in valuesFrom. Deep-merges map keys; arrays are replaced (not concatenated); null is preserved. On every reconcile the controller computes a content fingerprint over all referenced sources and folds it into the workflow revision; an external edit to a referenced ConfigMap/Secret triggers a `helm upgrade` on the next reconcile (default resync ~5 min). Sources are read from the control-plane cluster regardless of where the chart is deployed. Suppressed when the `app.oam.dev/publishVersion` annotation is set so explicit pins remain hard.").optional(),
		"healthStatus" to all(obj(
			"description" to "Health status criteria - defines when the Helm deployment is considered healthy",
		), obj(
			"type" to listType(obj(
				Doc("resource") to "Resource to check",
				"resource" to obj(
					Doc("kind") to "Resource kind (e.g., \"Deployment\", \"StatefulSet\", \"Job\", \"Service\")",
					"kind" to stringType,
					Doc(optional("name")) to "Optional: specific resource name (if not specified, checks first of kind)",
					optional("name") to stringType,
				),
				Doc("condition") to "Health condition to verify.\nThe type must match an actual Kubernetes .status.conditions[].type value.\nCommon condition types by resource kind:\n  Deployment:  \"Available\", \"Progressing\"\n  StatefulSet: \"Available\"\n  Pod:         \"Ready\", \"ContainersReady\", \"Initialized\", \"PodScheduled\"\n  Job:         \"Complete\", \"Failed\"\n  Node:        \"Ready\"\nNote: resources without .status.conditions (e.g., Service, ConfigMap)\nwill always evaluate to unhealthy — do not use them as health criteria.",
				"condition" to obj(
					"type" to stringType,
					Doc(optional("status")) to "Expected status (default: \"True\", use \"False\" for conditions like Progressing)",
					optional("status") to enumType("True", "False"),
				),
			)),
		)),
		"options" to all(obj(
			"description" to "Rendering options",
		), obj(
			"type" to obj(
				optional("includeCRDs") to boolType.default(true),
				optional("skipTests") to boolType.default(true),
				optional("skipHooks") to boolType.default(false),
				optional("createNamespace") to boolType.default(true),
				optional("timeout") to stringType.default("5m"),
				optional("maxHistory") to intType.default(10),
				optional("atomic") to boolType.default(false),
				optional("wait") to boolType.default(false),
				optional("force") to boolType.default(false),
				optional("recreatePods") to boolType.default(false),
				optional("cleanupOnFail") to boolType.default(false),
				// Post-rendering - Future enhancement
				// Planned: CUE-based post-rendering for resource transformation
				// Would allow users to write CUE templates to modify rendered resources
				// with full access to KubeVela context (appName, namespace, etc.)
				// Requires CUE-in-CUE runtime execution capability
				// postRender?: {
				// 	template: string  // CUE template for transforming resources
				// }
				Doc(optional("cache")) to "Cache configuration",
				optional("cache") to obj(
					Doc(optional("key")) to "Cache key prefix (defaults to \"{context.appName}-{context.name}\")\nExamples: \"shared\", \"dev-cluster\", \"prod-env\"",
					optional("key") to stringType,
					Doc(optional("ttl")) to "TTL for this specific chart (overrides automatic detection)\nExamples: \"24h\", \"5m\", \"30s\", \"0\" (disable cache)",
					optional("ttl") to stringType,
					Doc(optional("immutableTTL")) to "Or specify different TTLs for immutable vs mutable versions.\nWhen omitted, the controller's cluster-wide defaults apply\n(--helm-cache-immutable-ttl default \"24h\",\n--helm-cache-mutable-ttl default \"5m\").",
					optional("immutableTTL") to stringType,
					optional("mutableTTL") to stringType,
				),
			),
		)),
	)),
	// The output is a ConfigMap recording the release, a stable primary
	// resource whatever the chart holds and in whatever order it renders.
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to fmt("{}-helm-release", rel["name"]),
				"namespace" to rel["namespace"],
				"labels" to obj(
					labelAppName to ctx["appName"],
					labelAppNamespace to ctx["namespace"],
					labelAppComponent to ctx["name"],
					If(matches(p("chart")["source"], "^[A-Za-z0-9]([A-Za-z0-9._-]{0,61}[A-Za-z0-9])?\$")) to obj(
						"helm.oam.dev/chart" to p("chart")["source"],
					),
				),
				"annotations" to obj(
					"helm.oam.dev/chart" to p("chart")["source"],
				),
			),
			"data" to obj(
				"chartSource" to p("chart")["source"],
				"releaseName" to rel["name"],
				"releaseNamespace" to rel["namespace"],
				If(p("chart")["repoURL"].isSet()) to obj(
					"repoURL" to p("chart")["repoURL"],
				),
				If(p("chart")["version"].isSet()) to obj(
					"chartVersion" to p("chart")["version"],
				),
				"resourceCount" to fmt("{}", len(rendered["\$returns"]["resources"])),
			),
		)),
	),
	// Every rendered resource is an output, keyed by its position.
	outputs = obj(
		clauses(If(rendered["\$returns"]["resources"].isSet()), For("i, res", rendered["\$returns"]["resources"])) to obj(
			key(fmt("helm-resource-{}", i)) to obj(
				"resource" to res,
			),
		),
	),
	// Healthy when every healthStatus criterion holds: the first output of the
	// kind (and name, if given) carries the condition with the expected status.
	status = obj(
		Let("criteria") to orElse(p("healthStatus"), arr()),
		Let("failed") to arr(
			each(clauses(For("c", criteria), letIn("name", orElse(c["resource"]["name"], "")), letIn("want", orElse(c["condition"]["status"], "True")), letIn("matching", arr(
				each(clauses(For("_, r", ctx["outputs"]), If(and(eq(r["kind"], c["resource"]["kind"]), or(eq(name, ""), eq(r["metadata"]["name"], name))))), r),
			)), letIn("met", firstOf(each(clauses(If(gt(len(matching), 0)), If(field(at(matching, 0), "status", "conditions").isSet())), gt(len(arr(
				each(clauses(For("cond", field(at(matching, 0), "status", "conditions")), If(and(eq(cond["type"], c["condition"]["type"]), eq(cond["status"], want)))), cond),
			)), 0)), false)), If(not(met))), c),
		),
		"healthy" to eq(len(failed), 0),
		"message" to firstOf(each(If(ctx["status"]["healthy"]), "Deployed"), "Deploying"),
	),
)
