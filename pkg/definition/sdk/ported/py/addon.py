"""addon, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, at, bool_type, call, clauses,
                                     component_schema, context, cue, decl, def_, each, eq, field, first_of, gt, hidden,
                                     len_, list_type, local, map_type, ne, not_, object_type, optional, or_, or_else,
                                     param_of, param_refs, raw_param, status_schema, string_type, sub)
from vela_definitions.roles import define_component
from vela_definitions.workload import AddonRender

p = param_refs()
ctx = context()
ownedAppStatus = def_("OwnedAppStatus")
placement = def_("Placement")
registry = local("Registry")
render = hidden("render")
first = local("first")
phase = local("phase")
reason = local("reason")
s = local("s")
services = local("services")
st = local("st")
unhealthy = local("unhealthy")

print(define_component(
	"addon",
	imports=["vela/addon"],
	helpers={
		# #OwnedAppStatus reports the owned Application's health: Ready:<healthy>/<total>
		# of its components, the shape webservice reports, naming the first failing one.
		ownedAppStatus: all_of(status_schema, {
			Let("st"): ctx.output.status,
			Let("phase"): or_else(st.status, ""),
			Let("services"): or_else(st.services, []),
			Let("unhealthy"): [
				each(clauses(For("s", services), If(not_(s.healthy))), s),
			],
			Let("first"): first_of(each(clauses(If(gt(len_(unhealthy), 0)), If(field(at(unhealthy, 0), "name").is_set())), field(at(unhealthy, 0), "name")), ""),
			Let("reason"): first_of(each(If(gt(len_(unhealthy), 0)), fmt(" {} unhealthy", first)), each(If(and_(ne(phase, "running"), ne(phase, ""))), fmt(" {}", phase)), ""),
			"healthy": and_(eq(phase, "running"), eq(len_(unhealthy), 0)),
			# With nothing to count yet, the phase is all there is to report.
			"message": first_of(each(If(gt(len_(services), 0)), fmt("Ready:{}/{}{}", sub(len_(services), len_(unhealthy)), len_(services), reason)), each(If(eq(phase, "")), "pending"), phase),
		}),
		placement: {
			optional("clusters"): list_type(string_type),
			optional("clusterLabelSelector"): map_type(string_type),
			optional("allowEmpty"): bool_type,
		},
		# Registry is a component rendering an owned Application. What it renders can
		# change while the properties stay the same (a new tag, or a tag re-pushed), so
		# every workflow run applies it again.
		Let("Registry"): all_of(component_schema, {
			"annotations": {
				"definition.oam.dev/redispatch-on-workflow-run": "true",
			},
			"workload": {
				"type": "autodetects.core.oam.dev",
			},
			"status": ownedAppStatus,
		}),
	},
	with_=[registry],
	more={
		render: all_of(AddonRender, {
			"$params": {
				"addon": p.addon,
				"version": p.version,
				"registry": p.registry,
				"properties": p.properties,
				"skipVersionValidate": p.skipVersionValidation,
				# The owned Application lives in vela-system, so this is the only
				# record of where its modules install their definitions.
				"namespace": ctx.namespace,
				If(p.placement.is_set()): {
					"placement": p.placement,
				},
			},
		}),
	},
	description="Install an addon as a component; the addon's Application is tracked by this Application.",
	params=decl({
		"addon": string().describe("Addon name; defaults to the component name.").default(ctx.name),
		"version": string().describe("Exact version; empty means latest stable version.").default(""),
		"registry": string().describe("Registry name; empty means the configured default.").default(""),
		"properties": param_of(object_type).describe("The addon's own parameters, passed through to its templates.\nAn open struct (defaults to empty) so any addon-specific parameters\nare accepted; kept as a plain struct (not a \"*{} | {...}\" union) so\nthe SDK generator produces valid code."),
		"skipVersionValidation": boolean().describe("Skip the addon's vela/kubernetes SystemRequirements check (mirrors the\nimperative skipVersionValidate escape hatch). Defaults to enforcing it.").default(False),
		"placement": param_of(placement).describe("Where the addon installs, in the same form as a type: module\ncomponent's placement. Its imported modules follow it, keeping their\nhub objects on the hub. Set clusters or clusterLabelSelector. Refused\nfor an addon that defines its own topology policy or workflow.").optional(),
	}),
	workload={
		"resource": render["$returns"].application,
	},
))
