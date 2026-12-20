"""addon, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, fmt, list_of, string
from vela_definitions.define import (If, Let, and_, at, bool_type, component_schema, context, decl, def_, eq, field,
                                     first_of, gt, hidden, len_, list_for, list_type, local, map_type, marked, ne, not_,
                                     object_type, only_if, optional, or_else, param_of, param_refs, status_schema,
                                     string_type, sub)
from vela_definitions.roles import define_component
from vela_definitions.workload import AddonRender

p = param_refs()
ctx = context()
addonPlacement = def_("AddonPlacement")
ownedAppStatus = def_("OwnedAppStatus")
registry = local("Registry")
render = AddonRender.hidden("render")
first = local("first")
phase = local("phase")
reason = local("reason")
services = local("services")
st = local("st")
unhealthy = local("unhealthy")

print(define_component(
	"addon",
	imports=["vela/addon"],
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
		addonPlacement: {
			optional("clusters"): marked(list_type(string_type)).usage("Names of the clusters, as `vela cluster list` shows them. `local` is the hub. Do not set it together with `clusterLabelSelector`."),
			optional("clusterLabelSelector"): marked(map_type(string_type)).usage("Cluster labels to match. All labels must match. Do not set it together with `clusters`."),
			optional("allowEmpty"): marked(bool_type).usage("If true, the install succeeds when `clusterLabelSelector` matches no cluster."),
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
		render: AddonRender.call_with({
			"addon": p.addon,
			"version": p.version,
			"registry": p.registry,
			"properties": p.properties,
			"skipVersionValidate": p.skipVersionValidation,
			# The owned Application lives in vela-system, so this is the only
			# record of where its crates install their definitions.
			"namespace": ctx.namespace,
			If(p.placement.is_set()): {
				"placement": p.placement,
			},
			If(p.acknowledge.is_set()): {
				"acknowledge": p.acknowledge,
			},
		}),
	},
	description="Install an addon as a component; the addon's Application is tracked by this Application.",
	params=decl({
		"addon": string().describe("Addon name. Defaults to the component name.").default(ctx.name),
		"version": string().describe("Exact addon version. Empty selects the latest stable version.").default(""),
		"registry": string().describe("Name of an addon registry added with `vela addon registry add`. Empty searches the configured registries.").default(""),
		"properties": param_of(object_type).describe("The parameters of the addon itself, passed to its templates.\nAn open struct (defaults to empty) so any addon-specific parameters\nare accepted; kept as a plain struct (not a \"*{} | {...}\" union) so\nthe SDK generator produces valid code."),
		"skipVersionValidation": boolean().describe("If true, skip the check of the KubeVela and Kubernetes versions that the addon requires.").default(False).ui("advanced"),
		"placement": param_of(addonPlacement).describe("Clusters that the addon installs on. Its inline crates, and its imported crates that set no placement of their own, follow it and keep their hub objects on the hub. Refused for an addon that defines its own topology policy or workflow.").optional(),
		"acknowledge": list_of(string()).describe("Breaking upgrade boundaries, named in the addon's upgrade rules, that this upgrade may cross.").optional().ui("advanced"),
	}),
	workload={
		"resource": render.returns().application,
	},
))
