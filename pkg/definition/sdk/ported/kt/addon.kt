// addon, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** addon publishes addon. */
fun addon(): String = define(
	kind = "component",
	name = "addon",
	imports = listOf("vela/addon"),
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
		"description" to "Install an addon as a component; the addon's Application is tracked by this Application.",
		"params" to decl(obj(
			"addon" to t.string().describe("Addon name; defaults to the component name.").defaultCue("context.name"),
			"version" to t.string().describe("Exact version; empty means latest stable version.").default(""),
			"registry" to t.string().describe("Registry name; empty means the configured default.").default(""),
			"properties" to t.cue("{...}").describe("The addon's own parameters, passed through to its templates.\nAn open struct (defaults to empty) so any addon-specific parameters\nare accepted; kept as a plain struct (not a \"*{} | {...}\" union) so\nthe SDK generator produces valid code."),
			"skipVersionValidation" to t.bool().describe("Skip the addon's vela/kubernetes SystemRequirements check (mirrors the\nimperative skipVersionValidate escape hatch). Defaults to enforcing it.").default(false),
			"placement" to t.cue("#Placement").describe("Where the addon installs, in the same form as a type: module\ncomponent's placement. Its imported modules follow it, keeping their\nhub objects on the hub. Set clusters or clusterLabelSelector. Refused\nfor an addon that defines its own topology policy or workflow.").optional(),
		)),
		"_render" to all(cue("addon.#Render"), obj(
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
		"workload" to obj(
			"resource" to cue("_render.\$returns.application"),
		),
	)),
)
