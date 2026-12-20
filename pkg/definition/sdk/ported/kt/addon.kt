// addon, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.workload.*

private val addonPlacement = def("AddonPlacement")
private val ownedAppStatus = def("OwnedAppStatus")
private val registry = local("Registry")
private val render = AddonRender.hidden("render")
private val first = local("first")
private val phase = local("phase")
private val reason = local("reason")
private val services = local("services")
private val st = local("st")
private val unhealthy = local("unhealthy")

/** addon publishes addon. */
fun addon(): String = defineComponent(
	name = "addon",
	imports = listOf("vela/addon"),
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
		addonPlacement to obj(
			optional("clusters") to marked(listType(stringType)).usage("Names of the clusters, as `vela cluster list` shows them. `local` is the hub. Do not set it together with `clusterLabelSelector`."),
			optional("clusterLabelSelector") to marked(mapType(stringType)).usage("Cluster labels to match. All labels must match. Do not set it together with `clusters`."),
			optional("allowEmpty") to marked(boolType).usage("If true, the install succeeds when `clusterLabelSelector` matches no cluster."),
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
		render to AddonRender.callWith(obj(
			"addon" to p("addon"),
			"version" to p("version"),
			"registry" to p("registry"),
			"properties" to p("properties"),
			"skipVersionValidate" to p("skipVersionValidation"),
			// The owned Application lives in vela-system, so this is the only
			// record of where its crates install their definitions.
			"namespace" to ctx["namespace"],
			If(p("placement").isSet()) to obj(
				"placement" to p("placement"),
			),
			If(p("acknowledge").isSet()) to obj(
				"acknowledge" to p("acknowledge"),
			),
		)),
	),
	description = "Install an addon as a component; the addon's Application is tracked by this Application.",
	params = decl(obj(
		"addon" to t.string().describe("Addon name. Defaults to the component name.").defaultFrom(ctx["name"]),
		"version" to t.string().describe("Exact addon version. Empty selects the latest stable version.").default(""),
		"registry" to t.string().describe("Name of an addon registry added with `vela addon registry add`. Empty searches the configured registries.").default(""),
		"properties" to paramOf(objectType).describe("The parameters of the addon itself, passed to its templates.\nAn open struct (defaults to empty) so any addon-specific parameters\nare accepted; kept as a plain struct (not a \"*{} | {...}\" union) so\nthe SDK generator produces valid code."),
		"skipVersionValidation" to t.bool().describe("If true, skip the check of the KubeVela and Kubernetes versions that the addon requires.").default(false).ui("advanced"),
		"placement" to paramOf(addonPlacement).describe("Clusters that the addon installs on. Its inline crates, and its imported crates that set no placement of their own, follow it and keep their hub objects on the hub. Refused for an addon that defines its own topology policy or workflow.").optional(),
		"acknowledge" to t.list(t.string()).describe("Breaking upgrade boundaries, named in the addon's upgrade rules, that this upgrade may cross.").optional().ui("advanced"),
	)),
	workload = obj(
		"resource" to render.returns().application,
	),
)
