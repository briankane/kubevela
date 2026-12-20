"""crate, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, fmt, list_of, string
from vela_definitions.define import (If, Let, and_, any_type, at, bool_type, component_schema, context, cue, decl, def_,
                                     eq, field, first_of, gt, hidden, key, len_, list_for, list_type, local, map_type,
                                     marked, ne, not_, obj_for, obj_for_kv, object_type, only_if, optional, or_else,
                                     param_of, param_refs, spread, status_schema, string_type, sub)
from vela_definitions.roles import define_component
from vela_definitions.workload import CrateRender

p = param_refs()
ctx = context()
cratePlacement = def_("CratePlacement")
ownedAppStatus = def_("OwnedAppStatus")
registry = local("Registry")
namespace = hidden("namespace")
render = CrateRender.hidden("render")
first = local("first")
fromAddon = local("fromAddon")
params = local("params")
phase = local("phase")
reason = local("reason")
services = local("services")
st = local("st")
unhealthy = local("unhealthy")

print(define_component(
	"crate",
	imports=["vela/crate"],
	helpers={
		# #OwnedAppStatus reports the owned Application's health: Ready:<healthy>/<total>
		# of its components, the shape webservice reports, naming the first failing one.
		ownedAppStatus: status_schema.with_({
			Let("st"): ctx.output.status,
			Let("phase"): or_else(st.status, ""),
			Let("services"): or_else(st.services, []),
			Let("unhealthy"): list_for(services, lambda service: only_if(not_(service.healthy), service)),
			Let("first"): first_of(only_if(gt(len_(unhealthy), 0), only_if(field(at(unhealthy, 0), "name").is_set(), field(at(unhealthy, 0), "name"))), ""),
			Let("reason"): first_of(only_if(gt(len_(unhealthy), 0), fmt(" {} unhealthy", first)), only_if(and_(ne(phase, "running"), ne(phase, "")), fmt(" {}", phase)), ""),
			"healthy": and_(eq(phase, "running"), eq(len_(unhealthy), 0)),
			# With nothing to count yet, the phase is all there is to report.
			"message": first_of(only_if(gt(len_(services), 0), fmt("Ready:{}/{}{}", sub(len_(services), len_(unhealthy)), len_(services), reason)), only_if(eq(phase, ""), "pending"), phase),
		}),
		cratePlacement: {
			optional("clusters"): marked(list_type(string_type)).usage("Names of the clusters, as `vela cluster list` shows them. `local` is the hub. Do not set it together with `clusterLabelSelector`."),
			optional("clusterLabelSelector"): marked(map_type(string_type)).usage("Cluster labels to match. All labels must match. Do not set it together with `clusters`."),
			optional("allowEmpty"): marked(bool_type).usage("If true, the install succeeds when `clusterLabelSelector` matches no cluster. A name in `clusters` that is not a cluster always fails."),
		},
		# Registry is a component rendering an owned Application. What it renders can
		# change while the properties stay the same (a new tag, or a tag re-pushed), so
		# every workflow run applies it again.
		Let("Registry"): component_schema.with_({
			"annotations": {
				"definition.oam.dev/redispatch-on-workflow-run": "true",
				# The owned Application always lives in vela-system, whichever namespace
				# installs it; this lets Applications outside it do so.
				"definition.oam.dev/allowed-system-namespace-types": "Application.v1beta1.core.oam.dev",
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
		# the crate. An owned addon Application lives in vela-system, so it carries
		# the installing namespace in an annotation, honoured only there.
		Let("fromAddon"): and_(at(ctx.appLabels, "addons.oam.dev/name").is_set(), at(ctx.appAnnotations, "crates.oam.dev/install-namespace").is_set()),
		namespace: first_of(only_if(fromAddon, at(ctx.appAnnotations, "crates.oam.dev/install-namespace")), ctx.namespace),
		# The provider checks runtimeClusters, during admission too.
		render: CrateRender.call_with({
			"crate": p.crate,
			"registry": p.registry,
			"namespace": namespace,
			"version": p.version,
			**spread(obj_for([
				"runtimeClusters",
				"placement",
				"parameters",
				"onlyLines",
				"skipLines",
				"lines",
				"deprecatedLines",
				"auxiliary",
			], lambda item: only_if(field(at(params, item), "value").is_set(), {
					key(item): field(at(params, item), "value"),
				}))),
		}),
	},
	description="Install a crate: fetch it and render its owned Application",
	params=decl({
		"crate": string().describe("Crate name. It must match `crate` in the `_crate.cue` of the package. Defaults to the component name.").default(ctx.name),
		"registry": string().describe("Name of a crate registry added with `vela crate registry add`. Empty selects the only configured registry, or the one named `catalog` when several exist.").default(""),
		"version": string().describe("Package version, which is the tag that `vela crate publish` writes from the `version` field of `_crate.cue`, or a semver range such as `~1.2.0` that selects the highest matching published version, checked again at most every 10 minutes. Empty selects the highest published version when the workflow of the Application runs. This is not the API line (`v1`, `v2`).").default(""),
		"parameters": param_of(object_type).describe("Values for the parameters the crate declares in `_crate.cue`. The crate's `enabled` conditions read them.").optional(),
		"onlyLines": list_of(string()).describe("The only API lines to install, by apiVersion, such as `[\"v2\"]`. A line named here still installs only if the crate enables it. Do not set it together with `skipLines`.").optional().ui("advanced"),
		"skipLines": list_of(string()).describe("API lines to leave out, by apiVersion. Every other line is left to the crate. Do not set it together with `onlyLines`.").optional().ui("advanced"),
		"deprecatedLines": param_of(map_type(string_type)).describe("Lines kept for the Applications that use them although the selection leaves them out, each with what first left it out, `addon:\u003caddon\u003e@\u003cversion\u003e`. Their definitions are marked deprecated. An addon upgrade sets it.").optional().hidden().ui("hidden"),
		"auxiliary": boolean().describe("If false, the crate's auxiliary resources are not installed, only its definitions. Leaving it unset installs them.").optional().ui("advanced"),
		"runtimeClusters": param_of(cratePlacement).describe("Clusters that receive the crate's runtime objects: those it marks `runtime`, and those with no mark unless it defaults them to `hub`. Hub objects and definitions stay on the hub. Without `runtimeClusters`, runtime objects go to every cluster, the hub included.").optional(),
		"placement": param_of({
	optional("clusters"): list_type(string_type),
	optional("clusterLabelSelector"): map_type(string_type),
	optional("allowEmpty"): bool_type,
}).describe("The 1.12.0-alpha.3 spelling of `runtimeClusters`, still read until v1.13. Do not set both.").optional().hidden().ui("hidden"),
		"lines": param_of(any_type).optional().hidden(),
		"namespace": param_of(any_type).optional().removed("namespace is no longer accepted: a crate's definitions install into the namespace of the Application that installs it"),
	}),
	# The members the crate's Application renders with install beside it.
	outputs={
		**spread(obj_for_kv(render.returns().bootstrap, lambda key_, bootstrap: {
				key(fmt("bootstrap-{}", key_)): {
					"resource": bootstrap,
				},
			})),
	},
	workload={
		"resource": render.returns().application,
	},
))
