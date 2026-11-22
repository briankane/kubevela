// addon, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.workload.*

private val ownedAppStatus = def("OwnedAppStatus")
private val placement = def("Placement")
private val registry = local("Registry")
private val render = hidden("render")
private val first = local("first")
private val phase = local("phase")
private val reason = local("reason")
private val s = local("s")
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
		ownedAppStatus to all(statusSchema, obj(
			Let("st") to ctx["output"]["status"],
			Let("phase") to orElse(st["status"], ""),
			Let("services") to orElse(st["services"], arr()),
			Let("unhealthy") to arr(
				each(clauses(For("s", services), If(not(s["healthy"]))), s),
			),
			Let("first") to firstOf(each(clauses(If(gt(len(unhealthy), 0)), If(field(at(unhealthy, 0), "name").isSet())), field(at(unhealthy, 0), "name")), ""),
			Let("reason") to firstOf(each(If(gt(len(unhealthy), 0)), fmt(" {} unhealthy", first)), each(If(and(ne(phase, "running"), ne(phase, ""))), fmt(" {}", phase)), ""),
			"healthy" to and(eq(phase, "running"), eq(len(unhealthy), 0)),
			// With nothing to count yet, the phase is all there is to report.
			"message" to firstOf(each(If(gt(len(services), 0)), fmt("Ready:{}/{}{}", sub(len(services), len(unhealthy)), len(services), reason)), each(If(eq(phase, "")), "pending"), phase),
		)),
		placement to obj(
			optional("clusters") to listType(stringType),
			optional("clusterLabelSelector") to mapType(stringType),
			optional("allowEmpty") to boolType,
		),
		// Registry is a component rendering an owned Application. What it renders can
		// change while the properties stay the same (a new tag, or a tag re-pushed), so
		// every workflow run applies it again.
		Let("Registry") to all(componentSchema, obj(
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
		render to all(AddonRender, obj(
			"\$params" to obj(
				"addon" to p("addon"),
				"version" to p("version"),
				"registry" to p("registry"),
				"properties" to p("properties"),
				"skipVersionValidate" to p("skipVersionValidation"),
				// The owned Application lives in vela-system, so this is the only
				// record of where its modules install their definitions.
				"namespace" to ctx["namespace"],
				If(p("placement").isSet()) to obj(
					"placement" to p("placement"),
				),
			),
		)),
	),
	description = "Install an addon as a component; the addon's Application is tracked by this Application.",
	params = decl(obj(
		"addon" to t.string().describe("Addon name; defaults to the component name.").defaultFrom(ctx["name"]),
		"version" to t.string().describe("Exact version; empty means latest stable version.").default(""),
		"registry" to t.string().describe("Registry name; empty means the configured default.").default(""),
		"properties" to paramOf(objectType).describe("The addon's own parameters, passed through to its templates.\nAn open struct (defaults to empty) so any addon-specific parameters\nare accepted; kept as a plain struct (not a \"*{} | {...}\" union) so\nthe SDK generator produces valid code."),
		"skipVersionValidation" to t.bool().describe("Skip the addon's vela/kubernetes SystemRequirements check (mirrors the\nimperative skipVersionValidate escape hatch). Defaults to enforcing it.").default(false),
		"placement" to paramOf(placement).describe("Where the addon installs, in the same form as a type: module\ncomponent's placement. Its imported modules follow it, keeping their\nhub objects on the hub. Set clusters or clusterLabelSelector. Refused\nfor an addon that defines its own topology policy or workflow.").optional(),
	)),
	workload = obj(
		"resource" to render["\$returns"]["application"],
	),
)
