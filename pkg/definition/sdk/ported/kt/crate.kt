// crate, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.workload.*

private val cratePlacement = def("CratePlacement")
private val ownedAppStatus = def("OwnedAppStatus")
private val registry = local("Registry")
private val namespace = hidden("namespace")
private val render = CrateRender.hidden("render")
private val first = local("first")
private val fromAddon = local("fromAddon")
private val params = local("params")
private val phase = local("phase")
private val reason = local("reason")
private val services = local("services")
private val st = local("st")
private val unhealthy = local("unhealthy")

/** crate publishes crate. */
fun crate(): String = defineComponent(
	name = "crate",
	imports = listOf("vela/crate"),
	helpers = obj(
		// #OwnedAppStatus reports the owned Application's health: Ready:<healthy>/<total>
		// of its components, the shape webservice reports, naming the first failing one.
		ownedAppStatus to statusSchema.with(obj(
			Let("st") to ctx["output", "status"],
			Let("phase") to orElse(st["status"], ""),
			Let("services") to orElse(st["services"], arr()),
			Let("unhealthy") to listFor(services, { service -> onlyIf(not(service["healthy"]), service) }),
			Let("first") to firstOf(onlyIf(gt(len(unhealthy), 0), onlyIf(field(at(unhealthy, 0), "name").isSet(), field(at(unhealthy, 0), "name"))), ""),
			Let("reason") to firstOf(onlyIf(gt(len(unhealthy), 0), fmt(" {} unhealthy", first)), onlyIf(and(ne(phase, "running"), ne(phase, "")), fmt(" {}", phase)), ""),
			"healthy" to and(eq(phase, "running"), eq(len(unhealthy), 0)),
			// With nothing to count yet, the phase is all there is to report.
			"message" to firstOf(onlyIf(gt(len(services), 0), fmt("Ready:{}/{}{}", sub(len(services), len(unhealthy)), len(services), reason)), onlyIf(eq(phase, ""), "pending"), phase),
		)),
		cratePlacement to obj(
			optional("clusters") to marked(listType(stringType)).usage("Names of the clusters, as `vela cluster list` shows them. `local` is the hub. Do not set it together with `clusterLabelSelector`."),
			optional("clusterLabelSelector") to marked(mapType(stringType)).usage("Cluster labels to match. All labels must match. Do not set it together with `clusters`."),
			optional("allowEmpty") to marked(boolType).usage("If true, the install succeeds when `clusterLabelSelector` matches no cluster. A name in `clusters` that is not a cluster always fails."),
		),
		// Registry is a component rendering an owned Application. What it renders can
		// change while the properties stay the same (a new tag, or a tag re-pushed), so
		// every workflow run applies it again.
		Let("Registry") to componentSchema.with(obj(
			"annotations" to obj(
				"definition.oam.dev/redispatch-on-workflow-run" to "true",
				// The owned Application always lives in vela-system, whichever namespace
				// installs it; this lets Applications outside it do so.
				"definition.oam.dev/allowed-system-namespace-types" to "Application.v1beta1.core.oam.dev",
			),
			"workload" to obj(
				"type" to "autodetects.core.oam.dev",
			),
			"status" to ownedAppStatus,
		)),
	),
	with = listOf(registry),
	more = obj(
		// The definitions install into the namespace of the Application installing
		// the crate. An owned addon Application lives in vela-system, so it carries
		// the installing namespace in an annotation, honoured only there.
		Let("fromAddon") to and(at(ctx["appLabels"], "addons.oam.dev/name").isSet(), at(ctx["appAnnotations"], "crates.oam.dev/install-namespace").isSet()),
		namespace to firstOf(onlyIf(fromAddon, at(ctx["appAnnotations"], "crates.oam.dev/install-namespace")), ctx["namespace"]),
		// The provider checks runtimeClusters, during admission too.
		render to CrateRender.callWith(obj(
			"crate" to p("crate"),
			"registry" to p("registry"),
			"namespace" to namespace,
			"version" to p("version"),
			spread(objFor(arr(
				"runtimeClusters",
				"placement",
				"parameters",
				"onlyLines",
				"skipLines",
				"lines",
				"deprecatedLines",
				"auxiliary",
			), { item -> onlyIf(field(at(params, item), "value").isSet(), obj(
					key(item) to field(at(params, item), "value"),
				)) })),
		)),
	),
	description = "Install a crate: fetch it and render its owned Application",
	params = decl(obj(
		"crate" to t.string().describe("Crate name. It must match `crate` in the `_crate.cue` of the package. Defaults to the component name.").defaultFrom(ctx["name"]),
		"registry" to t.string().describe("Name of a crate registry added with `vela crate registry add`. Empty selects the only configured registry, or the one named `catalog` when several exist.").default(""),
		"version" to t.string().describe("Package version, which is the tag that `vela crate publish` writes from the `version` field of `_crate.cue`, or a semver range such as `~1.2.0` that selects the highest matching published version, checked again at most every 10 minutes. Empty selects the highest published version when the workflow of the Application runs. This is not the API line (`v1`, `v2`).").default(""),
		"parameters" to paramOf(objectType).describe("Values for the parameters the crate declares in `_crate.cue`. The crate's `enabled` conditions read them.").optional(),
		"onlyLines" to t.list(t.string()).describe("The only API lines to install, by apiVersion, such as `[\"v2\"]`. A line named here still installs only if the crate enables it. Do not set it together with `skipLines`.").optional().ui("advanced"),
		"skipLines" to t.list(t.string()).describe("API lines to leave out, by apiVersion. Every other line is left to the crate. Do not set it together with `onlyLines`.").optional().ui("advanced"),
		"deprecatedLines" to paramOf(mapType(stringType)).describe("Lines kept for the Applications that use them although the selection leaves them out, each with what first left it out, `addon:<addon>@<version>`. Their definitions are marked deprecated. An addon upgrade sets it.").optional().hidden().ui("hidden"),
		"auxiliary" to t.bool().describe("If false, the crate's auxiliary resources are not installed, only its definitions. Leaving it unset installs them.").optional().ui("advanced"),
		"runtimeClusters" to paramOf(cratePlacement).describe("Clusters that receive the crate's runtime objects: those it marks `runtime`, and those with no mark unless it defaults them to `hub`. Hub objects and definitions stay on the hub. Without `runtimeClusters`, runtime objects go to every cluster, the hub included.").optional(),
		"placement" to paramOf(obj(
			optional("clusters") to listType(stringType),
			optional("clusterLabelSelector") to mapType(stringType),
			optional("allowEmpty") to boolType,
		)).describe("The 1.12.0-alpha.3 spelling of `runtimeClusters`, still read until v1.13. Do not set both.").optional().hidden().ui("hidden"),
		"lines" to paramOf(anyType).optional().hidden(),
		"namespace" to paramOf(anyType).optional().removed("namespace is no longer accepted: a crate's definitions install into the namespace of the Application that installs it"),
	)),
	// The members the crate's Application renders with install beside it.
	outputs = obj(
		spread(objForKV(render.returns().bootstrap, { key_, bootstrap -> obj(
				key(fmt("bootstrap-{}", key_)) to obj(
					"resource" to bootstrap,
				),
			) })),
	),
	workload = obj(
		"resource" to render.returns().application,
	),
)
