// helmchart, generated from its CUE by structured.GenerateSDK.
import { and, at, boolType, context, decl, enumType, eq, field, firstOf, fmt, gt, hidden, If, intType, key, labelAppComponent, labelAppName, labelAppNamespace, len, Let, letIn, listFor, listForKV, listType, local, marked, matches, not, objectType, objForKV, onlyIf, optional, or, orElse, paramOf, paramRefs, spread, stringType } from "../../ts/typed";
import { defineComponent } from "../../ts/roles";
import { configMap } from "../../ts/kinds";
import { helm } from "../../ts/workload";

const p = paramRefs();
const ctx = context();
const rendered = helm.Render.hidden("rendered");
const criteria = local("criteria");
const failed = local("failed");
const opts = local("opts");
const rel = local("rel");
const velaContext = local("velaContext");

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
				...spread(p.options),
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
		[rendered]: helm.Render.callWith({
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
		}),
	},
	description: "Deploy Helm charts natively in KubeVela without FluxCD",
	labels: {
		"custom.definition.oam.dev/category": "helm",
	},
	params: decl({
		"chart": paramOf({
	source: marked(stringType).comment("Chart location - automatically detected based on format:\n- OCI: \"oci://ghcr.io/org/charts/app\"\n- Direct URL: \"https://example.com/charts/app-1.0.0.tgz\"\n- Repo chart: \"postgresql\" (requires repoURL to be set)"),
	[optional("repoURL")]: marked(stringType).comment("Repository URL for repository-based charts"),
	[optional("version")]: marked(stringType.default("latest")).comment("Version/tag for repository and OCI charts (ignored for direct URLs)"),
	[optional("auth")]: marked({
		[optional("secretRef")]: marked({
			name: marked(stringType).comment("Secret name."),
			[optional("namespace")]: marked(stringType).comment("Secret namespace. MAY be omitted (defaults to the Application namespace)."),
		}).comment("Reference to a Kubernetes Secret containing credentials."),
	}).comment("Authentication for private chart repositories.\n\nThe referenced Secret MUST be one of:\n  - kubernetes.io/basic-auth       (keys: username, password)\n  - kubernetes.io/dockerconfigjson (key:  .dockerconfigjson)\n  - kubernetes.io/tls              (keys: tls.crt, tls.key; optional ca.crt)\n  - Opaque                         (keys: username+password OR token,\n                                    optionally caFile/certFile/keyFile/insecureSkipTLS,\n                                    plus insecurePlainHTTP for OCI sources only)\n\nBearer tokens (RFC 6750) are honored on any HTTPS chart source\n(Helm repositories and direct .tgz URLs).\nThey MUST NOT be combined with insecureSkipTLS (RFC 6750 mandates TLS),\nMUST NOT be set alongside basic-auth keys in the same Secret, and\nMUST NOT be used with OCI sources (the registry performs its own\nBasic-\u003eBearer exchange per the OCI Distribution Spec).\n\nToken values are passed opaquely per RFC 7519; KubeVela does not\ndecode, validate, or inspect JWT structure or claims. Token freshness,\naudience, and revocation remain the user's responsibility.\n\nThe Secret MUST live in the Application namespace. Any other is\nrejected, the release namespace included (mirrors the valuesFrom\npolicy).\n\nLeave auth.secretRef out to use a Helm registry added with\n`vela helm registry add`: a registry whose URL serves the chart and\nthat allows the Application's namespace supplies its credentials.\nauth.secretRef, when set, always wins."),
}).describe("Chart source configuration"),
		"release": {
			description: "Release configuration (optional - uses context defaults)",
			type: {
				[optional("name")]: marked(stringType.default(ctx.name)).comment("Release name (defaults to component name)"),
				[optional("namespace")]: marked(stringType.default(ctx.namespace)).comment("Target namespace (defaults to Application namespace)"),
			},
		},
		"values": paramOf(objectType).describe("Inline values merged with the highest priority; override everything in valuesFrom.").optional(),
		"valuesFrom": paramOf(listType({
	kind: marked(enumType("Secret", "ConfigMap")).usage("Source kind. Only Secret and ConfigMap are supported; OCIRepository is reserved for a future release."),
	name: marked(stringType).usage("Name of the Secret or ConfigMap."),
	[optional("namespace")]: marked(stringType).usage("Namespace of the Secret or ConfigMap. Defaults to, and MUST be, the Application's own namespace. Any other is rejected, the release namespace included, to prevent cross-tenant reads via the controller's cluster-wide RBAC."),
	[optional("key")]: marked(stringType).usage("Key inside .data whose value is parsed as YAML. Defaults to \"values.yaml\" (FluxCD / Helm convention). Only ConfigMap.data and Secret.data are read; ConfigMap.binaryData is rejected."),
	[optional("optional")]: marked(boolType.default(false)).usage("If true, a missing Secret/ConfigMap or missing key is skipped silently. Parse errors and permission errors still fail the render."),
})).describe("Additional values sources merged in array order. Later entries override earlier ones on conflict, and inline `values` override everything in valuesFrom. Deep-merges map keys; arrays are replaced (not concatenated); null is preserved. On every reconcile the controller computes a content fingerprint over all referenced sources and folds it into the workflow revision; an external edit to a referenced ConfigMap/Secret triggers a `helm upgrade` on the next reconcile (default resync ~5 min). Sources are read from the control-plane cluster regardless of where the chart is deployed. Suppressed when the `app.oam.dev/publishVersion` annotation is set so explicit pins remain hard.").optional(),
		"healthStatus": {
			description: "Health status criteria - defines when the Helm deployment is considered healthy",
			type: listType({
				resource: marked({
					kind: marked(stringType).comment("Resource kind (e.g., \"Deployment\", \"StatefulSet\", \"Job\", \"Service\")"),
					[optional("name")]: marked(stringType).comment("Optional: specific resource name (if not specified, checks first of kind)"),
				}).comment("Resource to check"),
				condition: marked({
					type: stringType,
					[optional("status")]: marked(enumType("True", "False")).comment("Expected status (default: \"True\", use \"False\" for conditions like Progressing)"),
				}).comment("Health condition to verify.\nThe type must match an actual Kubernetes .status.conditions[].type value.\nCommon condition types by resource kind:\n  Deployment:  \"Available\", \"Progressing\"\n  StatefulSet: \"Available\"\n  Pod:         \"Ready\", \"ContainersReady\", \"Initialized\", \"PodScheduled\"\n  Job:         \"Complete\", \"Failed\"\n  Node:        \"Ready\"\nNote: resources without .status.conditions (e.g., Service, ConfigMap)\nwill always evaluate to unhealthy — do not use them as health criteria."),
			}),
		},
		"options": {
			description: "Rendering options",
			type: {
				[optional("includeCRDs")]: boolType.default(true),
				[optional("skipTests")]: marked(boolType.default(true)).comment("+ui:advanced"),
				[optional("skipHooks")]: marked(boolType.default(false)).comment("+ui:advanced"),
				[optional("createNamespace")]: boolType.default(true),
				[optional("timeout")]: stringType.default("5m"),
				[optional("maxHistory")]: marked(intType.default(10)).comment("+ui:advanced"),
				[optional("atomic")]: boolType.default(false),
				[optional("wait")]: boolType.default(false),
				[optional("force")]: marked(boolType.default(false)).comment("+ui:advanced"),
				[optional("recreatePods")]: marked(boolType.default(false)).comment("+ui:advanced"),
				[optional("cleanupOnFail")]: marked(boolType.default(false)).comment("+ui:advanced"),
				[optional("cache")]: marked({
					[optional("key")]: marked(stringType).comment("Cache key prefix (defaults to \"{context.appName}-{context.name}\")\nExamples: \"shared\", \"dev-cluster\", \"prod-env\""),
					[optional("ttl")]: marked(stringType).comment("TTL for this specific chart (overrides automatic detection)\nExamples: \"24h\", \"5m\", \"30s\", \"0\" (disable cache)"),
					[optional("immutableTTL")]: marked(stringType).comment("Or specify different TTLs for immutable vs mutable versions.\nWhen omitted, the controller's cluster-wide defaults apply\n(--helm-cache-immutable-ttl default \"24h\",\n--helm-cache-mutable-ttl default \"5m\")."),
					[optional("mutableTTL")]: stringType,
				}).comment("Cache configuration\n+ui:advanced"),
				[optional("postRender")]: marked({
					[optional("cue")]: marked({
						template: stringType,
					}).usage("CUE template evaluated once per rendered resource, with that resource bound to context.resource. Its `patch` field is merged back into the resource with trait patch semantics. Producing no `patch` leaves the resource untouched."),
					[optional("kustomize")]: marked({
						[optional("patches")]: marked(listType({
							[optional("target")]: {
								[optional("kind")]: stringType,
								[optional("name")]: stringType,
								[optional("namespace")]: stringType,
								[optional("group")]: marked(stringType).comment("+ui:advanced"),
								[optional("version")]: marked(stringType).comment("+ui:advanced"),
								[optional("annotationSelector")]: marked(stringType).comment("+ui:advanced"),
								[optional("labelSelector")]: marked(stringType).comment("+ui:advanced"),
							},
							patch: stringType,
						})).usage("JSON 6902 or strategic-merge patches (preferred). Each entry needs an inline patch string. target is optional, since a strategic-merge patch names its resource itself."),
						[optional("patchesStrategicMerge")]: marked(listType(objectType)).usage("Strategic-merge patches, each shaped like the resource to patch (deprecated in kustomize; prefer patches)."),
						[optional("patchesJson6902")]: marked(listType({
							target: {
								[optional("kind")]: stringType,
								[optional("name")]: stringType,
								[optional("namespace")]: stringType,
								[optional("group")]: stringType,
								[optional("version")]: stringType,
							},
							patch: stringType,
						})).usage("RFC 6902 JSON Patch operations (deprecated; prefer `patches`)."),
						[optional("images")]: marked(listType({
							name: stringType,
							[optional("newName")]: stringType,
							[optional("newTag")]: stringType,
							[optional("digest")]: stringType,
						})).usage("Image tag and/or digest replacements."),
						[optional("replicas")]: marked(listType({
							name: stringType,
							count: intType.min(0),
						})).usage("Override replica counts by workload name."),
					}).usage("Kustomize patches applied to rendered manifests. All sub-fields are optional."),
				}).comment("Post-rendering transformations applied after Helm renders manifests\nbut before KubeVela stamps its ownership labels. kustomize runs first,\nthen cue, then KubeVela's labels, so neither can patch the labels away."),
			},
		},
	}),
	// Every rendered resource is an output, keyed by its position.
	outputs: {
		...spread(onlyIf(rendered.returns().resources.isSet(), objForKV(rendered.returns().resources, (key_, resource) => ({
				[key(fmt`helm-resource-${key_}`)]: {
					resource: resource,
				},
			})))),
	},
	// Healthy when every healthStatus criterion holds: the first output of the
	// kind (and name, if given) carries the condition with the expected status.
	status: {
		[Let("criteria")]: orElse(p.healthStatus, []),
		[Let("failed")]: listFor(criteria, (criteria2) => letIn(orElse(criteria2.resource.name, ""), (value) => letIn(orElse(criteria2.condition.status, "True"), (value2) => letIn(listForKV(ctx.outputs, (key_, output) => onlyIf(and(eq(output.kind, criteria2.resource.kind), or(eq(value, ""), eq(output.metadata.name, value))), output)), (value3) => letIn(firstOf(onlyIf(gt(len(value3), 0), onlyIf(field(at(value3, 0), "status", "conditions").isSet(), gt(len(listFor(field(at(value3, 0), "status", "conditions"), (item) => onlyIf(and(eq(item.type, criteria2.condition.type), eq(item.status, value2)), item))), 0))), false), (value4) => onlyIf(not(value4), criteria2)))))),
		healthy: eq(len(failed), 0),
		message: firstOf(onlyIf(ctx.status.healthy, "Deployed"), "Deploying"),
	},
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
				resourceCount: fmt`${len(rendered.returns().resources)}`,
			},
		}),
	},
}));
