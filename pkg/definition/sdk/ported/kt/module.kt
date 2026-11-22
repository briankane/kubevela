// module, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** module publishes module. */
fun module(): String = define(
	kind = "component",
	name = "module",
	imports = listOf("vela/module"),
	helpers = obj(
		// #OwnedAppStatus reports the owned Application's health: Ready:<healthy>/<total>
		// of its components, the shape webservice reports, naming the first failing one.
		"#OwnedAppStatus" to all(cue("definition.#Status"), obj(
			Let("st") to ctx["output"]["status"],
			Let("phase") to cue("[if st.status != _|_ {st.status}, \"\"][0]"),
			Let("services") to cue("[if st.services != _|_ {st.services}, []][0]"),
			Let("unhealthy") to cue("[for s in services if !s.healthy {s}]"),
			Let("first") to cue("[if len(unhealthy) > 0 if unhealthy[0].name != _|_ {unhealthy[0].name}, \"\"][0]"),
			Let("reason") to cue("""[
	if len(unhealthy) > 0 {" \(first) unhealthy"},
	if phase != "running" && phase != "" {" \(phase)"},
	"",
][0]"""),
			"healthy" to and(eq(cue("phase"), "running"), eq(cue("len(unhealthy)"), 0)),
			// With nothing to count yet, the phase is all there is to report.
			"message" to cue("""[
	if len(services) > 0 {"Ready:\(len(services)-len(unhealthy))/\(len(services))\(reason)"},
	if phase == "" {"pending"},
	phase,
][0]"""),
		)),
		"#Placement" to obj(
			"clusters?" to cue("[...string]"),
			"clusterLabelSelector?" to cue("""{
	[string]: string
}"""),
			"allowEmpty?" to cue("bool"),
		),
		// Registry is a component rendering an owned Application. What it renders can
		// change while the properties stay the same (a new tag, or a tag re-pushed), so
		// every workflow run applies it again.
		Let("Registry") to all(cue("definition.#Component"), obj(
			"annotations" to obj(
				"definition.oam.dev/redispatch-on-workflow-run" to "true",
			),
			"workload" to obj(
				"type" to "autodetects.core.oam.dev",
			),
			"status" to cue("#OwnedAppStatus"),
		)),
	),
	spec = all(cue("Registry"), obj(
		"description" to "Install a module: fetch it and render its owned Application",
		"params" to decl(obj(
			"module" to t.string().describe("Module name; defaults to the component name.").defaultCue("context.name"),
			"registry" to t.string().describe("Registry name; empty means the configured default.").default(""),
			"version" to t.string().describe("Module package version (the OCI/ECR tag vela module publish writes from\n_module.cue's version field). Empty means the latest published version.\nThis is not the API line (apiVersion v1/v2), which is unaffected.").default(""),
			"placement" to t.cue("#Placement").describe("Where objects marked runtime are installed. Unmarked objects and\ndefinitions stay on the hub. Set clusters or clusterLabelSelector.").optional(),
			"namespace" to t.cue("_").optional().removed("namespace is no longer accepted: a module's definitions install into the namespace of the Application that installs it"),
		)),
		// The definitions install into the namespace of the Application installing
		// the module. An owned addon Application lives in vela-system, so it carries
		// the installing namespace in an annotation, honoured only there.
		Let("fromAddon") to and(ctx["appLabels"]["addons.oam.dev/name"].isSet(), ctx["appAnnotations"]["modules.oam.dev/install-namespace"].isSet()),
		"_namespace" to cue("[if fromAddon {context.appAnnotations[\"modules.oam.dev/install-namespace\"]}, context.namespace][0]"),
		// The provider checks placement, during admission too.
		"_render" to all(cue("module.#Render"), obj(
			"\$params" to obj(
				"module" to p("module"),
				"registry" to p("registry"),
				"namespace" to cue("_namespace"),
				"version" to p("version"),
				If(p("placement").isSet()) to obj(
					"placement" to p("placement"),
				),
			),
		)),
		"workload" to obj(
			"resource" to cue("_render.\$returns.application"),
		),
	)),
)
