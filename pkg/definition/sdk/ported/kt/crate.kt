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
		// The provider checks placement, during admission too.
		render to CrateRender.callWith(obj(
			"crate" to p("crate"),
			"registry" to p("registry"),
			"namespace" to namespace,
			"version" to p("version"),
			If(p("placement").isSet()) to obj(
				"placement" to p("placement"),
			),
			If(p("install").isSet()) to obj(
				"install" to p("install"),
			),
		)),
	),
	description = "Install a crate: fetch it and render its owned Application",
	params = decl(obj(
		"crate" to t.string().describe("Crate name. It must match `crate` in the `_crate.cue` of the package. Defaults to the component name.").defaultFrom(ctx["name"]),
		"registry" to t.string().describe("Name of a crate registry added with `vela crate registry add`. Empty selects the only configured registry, or the one named `catalog` when several exist.").default(""),
		"version" to t.string().describe("Package version, which is the OCI tag that `vela crate publish` writes from the `version` field of `_crate.cue`. Empty selects the highest published semver tag when the workflow of the Application runs. This is not the API line (`v1`, `v2`).").default(""),
		"placement" to paramOf(cratePlacement).describe("Clusters that receive the objects that the crate marks `runtime`. Objects with no mark and definitions stay on the hub. Without `placement`, all objects install on the hub.").optional(),
		"install" to paramOf(objectType).describe("Values of the crate's install parameters").optional(),
		"namespace" to paramOf(anyType).optional().removed("namespace is no longer accepted: a crate's definitions install into the namespace of the Application that installs it"),
	)),
	// The members the crate's Application renders with install beside it.
	outputs = obj(
		spread(objForKV(render.returns().bootstrap, { key_, bootstrap2 -> obj(
				key(fmt("bootstrap-{}", key_)) to obj(
					"resource" to bootstrap2,
				),
			) })),
	),
	workload = obj(
		"resource" to render.returns().application,
	),
)
