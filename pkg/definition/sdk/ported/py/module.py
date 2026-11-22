"""module, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, any_type, at, bool_type, call,
                                     component_schema, context, cue, decl, def_, each, eq, hidden, len_, list_type,
                                     local, map_type, ne, not_, optional, or_, or_else, param_of, param_refs, raw_param,
                                     status_schema, string_type)
from vela_definitions.roles import define_component
from vela_definitions.workload import ModuleRender

p = param_refs()
ctx = context()
ownedAppStatus = def_("OwnedAppStatus")
placement = def_("Placement")
registry = local("Registry")
namespace = hidden("namespace")
render = hidden("render")
phase = local("phase")
s = local("s")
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
				each(Clause("for s in services if !s.healthy"), s),
			],
			Let("first"): cue("[if len(unhealthy) \u003e 0 if unhealthy[0].name != _|_ {unhealthy[0].name}, \"\"][0]"),
			Let("reason"): cue(r'''[
	if len(unhealthy) > 0 {" \(first) unhealthy"},
	if phase != "running" && phase != "" {" \(phase)"},
	"",
][0]'''),
			"healthy": and_(eq(phase, "running"), eq(len_(unhealthy), 0)),
			# With nothing to count yet, the phase is all there is to report.
			"message": cue(r'''[
	if len(services) > 0 {"Ready:\(len(services)-len(unhealthy))/\(len(services))\(reason)"},
	if phase == "" {"pending"},
	phase,
][0]'''),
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
		namespace: cue("[if fromAddon {context.appAnnotations[\"modules.oam.dev/install-namespace\"]}, context.namespace][0]"),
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
