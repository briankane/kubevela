// addon, generated from its CUE by structured.GenerateSDK.
import { and, at, boolType, componentSchema, context, decl, def, eq, field, firstOf, fmt, gt, hidden, If, len, Let, listFor, listType, local, mapType, marked, ne, not, objectType, onlyIf, optional, orElse, paramOf, paramRefs, statusSchema, stringType, sub, t } from "../../ts/typed";
import { defineComponent } from "../../ts/roles";
import { addon } from "../../ts/workload";

const p = paramRefs();
const ctx = context();
const addonPlacement = def("AddonPlacement");
const ownedAppStatus = def("OwnedAppStatus");
const registry = local("Registry");
const render = addon.Render.hidden("render");
const first = local("first");
const phase = local("phase");
const reason = local("reason");
const services = local("services");
const st = local("st");
const unhealthy = local("unhealthy");

console.log(defineComponent({
	name: "addon",
	imports: ["vela/addon"],
	helpers: {
		// #OwnedAppStatus reports the owned Application's health: Ready:<healthy>/<total>
		// of its components, the shape webservice reports, naming the first failing one.
		[ownedAppStatus]: statusSchema.with({
			[Let("st")]: ctx.output.status,
			[Let("phase")]: orElse(st.status, ""),
			[Let("services")]: orElse(st.services, []),
			[Let("unhealthy")]: listFor(services, (service) => onlyIf(not(service.healthy), service)),
			[Let("first")]: firstOf(onlyIf(gt(len(unhealthy), 0), onlyIf(field(at(unhealthy, 0), "name").isSet(), field(at(unhealthy, 0), "name"))), ""),
			[Let("reason")]: firstOf(onlyIf(gt(len(unhealthy), 0), fmt` ${first} unhealthy`), onlyIf(and(ne(phase, "running"), ne(phase, "")), fmt` ${phase}`), ""),
			healthy: and(eq(phase, "running"), eq(len(unhealthy), 0)),
			// With nothing to count yet, the phase is all there is to report.
			message: firstOf(onlyIf(gt(len(services), 0), fmt`Ready:${sub(len(services), len(unhealthy))}/${len(services)}${reason}`), onlyIf(eq(phase, ""), "pending"), phase),
		}),
		[addonPlacement]: {
			[optional("clusters")]: marked(listType(stringType)).usage("Names of the clusters, as `vela cluster list` shows them. `local` is the hub. Do not set it together with `clusterLabelSelector`."),
			[optional("clusterLabelSelector")]: marked(mapType(stringType)).usage("Cluster labels to match. All labels must match. Do not set it together with `clusters`."),
			[optional("allowEmpty")]: marked(boolType).usage("If true, the install succeeds when `clusterLabelSelector` matches no cluster."),
		},
		// Registry is a component rendering an owned Application. What it renders can
		// change while the properties stay the same (a new tag, or a tag re-pushed), so
		// every workflow run applies it again.
		[Let("Registry")]: componentSchema.with({
			annotations: {
				"definition.oam.dev/redispatch-on-workflow-run": "true",
				// The owned Application always lives in vela-system, whichever namespace
				// installs it; this lets Applications outside it do so.
				"definition.oam.dev/allowed-system-namespace-types": "Application.v1beta1.core.oam.dev",
			},
			workload: {
				type: "autodetects.core.oam.dev",
			},
			status: ownedAppStatus,
		}),
	},
	with: [registry],
	more: {
		[render]: addon.Render.callWith({
			addon: p.addon,
			version: p.version,
			registry: p.registry,
			properties: p.properties,
			skipVersionValidate: p.skipVersionValidation,
			// The owned Application lives in vela-system, so this is the only
			// record of where its crates install their definitions.
			namespace: ctx.namespace,
			[If(p.placement.isSet())]: {
				placement: p.placement,
			},
			[If(p.acknowledge.isSet())]: {
				acknowledge: p.acknowledge,
			},
		}),
	},
	description: "Install an addon as a component; the addon's Application is tracked by this Application.",
	params: decl({
		"addon": t.string().describe("Addon name. Defaults to the component name.").default(ctx.name),
		"version": t.string().describe("Exact addon version. Empty selects the latest stable version.").default(""),
		"registry": t.string().describe("Name of an addon registry added with `vela addon registry add`. Empty searches the configured registries.").default(""),
		"properties": paramOf(objectType).describe("The parameters of the addon itself, passed to its templates.\nAn open struct (defaults to empty) so any addon-specific parameters\nare accepted; kept as a plain struct (not a \"*{} | {...}\" union) so\nthe SDK generator produces valid code."),
		"skipVersionValidation": t.bool().describe("If true, skip the check of the KubeVela and Kubernetes versions that the addon requires.").default(false).ui("advanced"),
		"placement": paramOf(addonPlacement).describe("Clusters that the addon installs on. Its inline crates, and its imported crates that set no placement of their own, follow it and keep their hub objects on the hub. Refused for an addon that defines its own topology policy or workflow.").optional(),
		"acknowledge": t.list(t.string()).describe("Breaking upgrade boundaries, named in the addon's upgrade rules, that this upgrade may cross.").optional().ui("advanced"),
	}),
	workload: {
		resource: render.returns().application,
	},
}));
