"""addon, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"component",
	"addon",
	all_of(cue("Registry"), {
		"description": "Install an addon as a component; the addon's Application is tracked by this Application.",
		"params": decl({
			"addon": string().describe("Addon name; defaults to the component name.").default(cue("context.name")),
			"version": string().describe("Exact version; empty means latest stable version.").default(""),
			"registry": string().describe("Registry name; empty means the configured default.").default(""),
			"properties": cue_type("{...}").describe("The addon's own parameters, passed through to its templates.\nAn open struct (defaults to empty) so any addon-specific parameters\nare accepted; kept as a plain struct (not a \"*{} | {...}\" union) so\nthe SDK generator produces valid code."),
			"skipVersionValidation": boolean().describe("Skip the addon's vela/kubernetes SystemRequirements check (mirrors the\nimperative skipVersionValidate escape hatch). Defaults to enforcing it.").default(False),
			"placement": cue_type("#Placement").describe("Where the addon installs, in the same form as a type: module\ncomponent's placement. Its imported modules follow it, keeping their\nhub objects on the hub. Set clusters or clusterLabelSelector. Refused\nfor an addon that defines its own topology policy or workflow.").optional(),
		}),
		"_render": cue(r'''addon.#Render & {
	$params: {
		addon:               params.addon.value
		version:             params.version.value
		registry:            params.registry.value
		properties:          params.properties.value
		skipVersionValidate: params.skipVersionValidation.value
		// The owned Application lives in vela-system, so this is the only
		// record of where its modules install their definitions.
		namespace: context.namespace
		if params.placement.value != _|_ {
			placement: params.placement.value
		}
	}
}'''),
		"workload": {
			"resource": cue("_render.$returns.application"),
		},
	}),
	imports=["vela/addon"],
	prelude=r'''// #OwnedAppStatus reports the owned Application's health: Ready:<healthy>/<total>
// of its components, the shape webservice reports, naming the first failing one.
#OwnedAppStatus: definition.#Status & {
	let st = context.output.status
	let phase = [if st.status != _|_ {st.status}, ""][0]
	let services = [if st.services != _|_ {st.services}, []][0]
	let unhealthy = [for s in services if !s.healthy {s}]
	let first = [if len(unhealthy) > 0 if unhealthy[0].name != _|_ {unhealthy[0].name}, ""][0]
	let reason = [
		if len(unhealthy) > 0 {" \(first) unhealthy"},
		if phase != "running" && phase != "" {" \(phase)"},
		"",
	][0]
	healthy: phase == "running" && len(unhealthy) == 0
	// With nothing to count yet, the phase is all there is to report.
	message: [
		if len(services) > 0 {"Ready:\(len(services)-len(unhealthy))/\(len(services))\(reason)"},
		if phase == "" {"pending"},
		phase,
	][0]
}

#Placement: {
	clusters?: [...string]
	clusterLabelSelector?: [string]: string
	allowEmpty?: bool
}

// Registry is a component rendering an owned Application. What it renders can
// change while the properties stay the same (a new tag, or a tag re-pushed), so
// every workflow run applies it again.
let Registry = definition.#Component & {
	annotations: "definition.oam.dev/redispatch-on-workflow-run": "true"

	workload: type: "autodetects.core.oam.dev"
	status: #OwnedAppStatus
}
''',
))
