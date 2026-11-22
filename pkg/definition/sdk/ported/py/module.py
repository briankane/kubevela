"""module, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, any_type, at, bool_type, call,
                                     clauses, component_schema, context, cue, decl, def_, each, eq, field, first_of, gt,
                                     hidden, len_, list_type, local, map_type, ne, not_, optional, or_, or_else,
                                     param_of, param_refs, raw_param, status_schema, string_type, sub)
from vela_definitions.roles import define_component
from vela_definitions.workload import ModuleRender

p = param_refs()
ctx = context()
ownedAppStatus = def_("OwnedAppStatus")
placement = def_("Placement")
registry = local("Registry")
namespace = hidden("namespace")
render = hidden("render")
first = local("first")
fromAddon = local("fromAddon")
phase = local("phase")
reason = local("reason")
s = local("s")
services = local("services")
st = local("st")
unhealthy = local("unhealthy")

print(define_component(
	"module",
	imports=["vela/module"],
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
		# The definitions install into the namespace of the Application installing
		# the module. An owned addon Application lives in vela-system, so it carries
		# the installing namespace in an annotation, honoured only there.
		Let("fromAddon"): and_(at(ctx.appLabels, "addons.oam.dev/name").is_set(), at(ctx.appAnnotations, "modules.oam.dev/install-namespace").is_set()),
		namespace: first_of(each(If(fromAddon), at(ctx.appAnnotations, "modules.oam.dev/install-namespace")), ctx.namespace),
		# The provider checks placement, during admission too.
		render: all_of(ModuleRender, {
			"$params": {
				"module": p.module,
				"registry": p.registry,
				"namespace": namespace,
				"version": p.version,
				If(p.placement.is_set()): {
					"placement": p.placement,
				},
			},
		}),
	},
	description="Install a module: fetch it and render its owned Application",
	params=decl({
		"module": string().describe("Module name; defaults to the component name.").default(ctx.name),
		"registry": string().describe("Registry name; empty means the configured default.").default(""),
		"version": string().describe("Module package version (the OCI/ECR tag vela module publish writes from\n_module.cue's version field). Empty means the latest published version.\nThis is not the API line (apiVersion v1/v2), which is unaffected.").default(""),
		"placement": param_of(placement).describe("Where objects marked runtime are installed. Unmarked objects and\ndefinitions stay on the hub. Set clusters or clusterLabelSelector.").optional(),
		"namespace": param_of(any_type).optional().removed("namespace is no longer accepted: a module's definitions install into the namespace of the Application that installs it"),
	}),
	workload={
		"resource": render["$returns"].application,
	},
))
