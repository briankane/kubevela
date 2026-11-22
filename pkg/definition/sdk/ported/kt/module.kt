// module, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.workload.*

private val ownedAppStatus = def("OwnedAppStatus")
private val placement = def("Placement")
private val registry = local("Registry")
private val namespace = hidden("namespace")
private val render = hidden("render")
private val first = local("first")
private val fromAddon = local("fromAddon")
private val phase = local("phase")
private val reason = local("reason")
private val s = local("s")
private val services = local("services")
private val st = local("st")
private val unhealthy = local("unhealthy")

/** module publishes module. */
fun module(): String = defineComponent(
	name = "module",
	imports = listOf("vela/module"),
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
		// The definitions install into the namespace of the Application installing
		// the module. An owned addon Application lives in vela-system, so it carries
		// the installing namespace in an annotation, honoured only there.
		Let("fromAddon") to and(at(ctx["appLabels"], "addons.oam.dev/name").isSet(), at(ctx["appAnnotations"], "modules.oam.dev/install-namespace").isSet()),
		namespace to firstOf(each(If(fromAddon), at(ctx["appAnnotations"], "modules.oam.dev/install-namespace")), ctx["namespace"]),
		// The provider checks placement, during admission too.
		render to all(ModuleRender, obj(
			"\$params" to obj(
				"module" to p("module"),
				"registry" to p("registry"),
				"namespace" to namespace,
				"version" to p("version"),
				If(p("placement").isSet()) to obj(
					"placement" to p("placement"),
				),
			),
		)),
	),
	description = "Install a module: fetch it and render its owned Application",
	params = decl(obj(
		"module" to t.string().describe("Module name; defaults to the component name.").defaultFrom(ctx["name"]),
		"registry" to t.string().describe("Registry name; empty means the configured default.").default(""),
		"version" to t.string().describe("Module package version (the OCI/ECR tag vela module publish writes from\n_module.cue's version field). Empty means the latest published version.\nThis is not the API line (apiVersion v1/v2), which is unaffected.").default(""),
		"placement" to paramOf(placement).describe("Where objects marked runtime are installed. Unmarked objects and\ndefinitions stay on the hub. Set clusters or clusterLabelSelector.").optional(),
		"namespace" to paramOf(anyType).optional().removed("namespace is no longer accepted: a module's definitions install into the namespace of the Application that installs it"),
	)),
	workload = obj(
		"resource" to render["\$returns"]["application"],
	),
)
