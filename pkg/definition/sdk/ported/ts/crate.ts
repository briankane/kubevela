// crate, generated from its CUE by structured.GenerateSDK.
import { and, anyType, at, boolType, componentSchema, context, decl, def, eq, field, firstOf, fmt, gt, hidden, key, len, Let, listFor, listType, local, mapType, marked, ne, not, objectType, objFor, objForKV, onlyIf, optional, orElse, paramOf, paramRefs, spread, statusSchema, stringType, sub, t } from "../../ts/typed";
import { defineComponent } from "../../ts/roles";
import { crate } from "../../ts/workload";

const p = paramRefs();
const ctx = context();
const cratePlacement = def("CratePlacement");
const ownedAppStatus = def("OwnedAppStatus");
const registry = local("Registry");
const namespace = hidden("namespace");
const render = crate.Render.hidden("render");
const first = local("first");
const fromAddon = local("fromAddon");
const params = local("params");
const phase = local("phase");
const reason = local("reason");
const services = local("services");
const st = local("st");
const unhealthy = local("unhealthy");

console.log(defineComponent({
	name: "crate",
	imports: ["vela/crate"],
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
		[cratePlacement]: {
			[optional("clusters")]: marked(listType(stringType)).usage("Names of the clusters, as `vela cluster list` shows them. `local` is the hub. Do not set it together with `clusterLabelSelector`."),
			[optional("clusterLabelSelector")]: marked(mapType(stringType)).usage("Cluster labels to match. All labels must match. Do not set it together with `clusters`."),
			[optional("allowEmpty")]: marked(boolType).usage("If true, the install succeeds when `clusterLabelSelector` matches no cluster. A name in `clusters` that is not a cluster always fails."),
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
		// The definitions install into the namespace of the Application installing
		// the crate. An owned addon Application lives in vela-system, so it carries
		// the installing namespace in an annotation, honoured only there.
		[Let("fromAddon")]: and(at(ctx.appLabels, "addons.oam.dev/name").isSet(), at(ctx.appAnnotations, "crates.oam.dev/install-namespace").isSet()),
		[namespace]: firstOf(onlyIf(fromAddon, at(ctx.appAnnotations, "crates.oam.dev/install-namespace")), ctx.namespace),
		// The provider checks runtimeClusters, during admission too.
		[render]: crate.Render.callWith({
			crate: p.crate,
			registry: p.registry,
			namespace: namespace,
			version: p.version,
			...spread(objFor([
				"runtimeClusters",
				"placement",
				"parameters",
				"onlyLines",
				"skipLines",
				"lines",
				"deprecatedLines",
				"auxiliary",
			], (item) => onlyIf(field(at(params, item), "value").isSet(), {
					[key(item)]: field(at(params, item), "value"),
				}))),
		}),
	},
	description: "Install a crate: fetch it and render its owned Application",
	params: decl({
		"crate": t.string().describe("Crate name. It must match `crate` in the `_crate.cue` of the package. Defaults to the component name.").default(ctx.name),
		"registry": t.string().describe("Name of a crate registry added with `vela crate registry add`. Empty selects the only configured registry, or the one named `catalog` when several exist.").default(""),
		"version": t.string().describe("Package version, which is the tag that `vela crate publish` writes from the `version` field of `_crate.cue`, or a semver range such as `~1.2.0` that selects the highest matching published version, checked again at most every 10 minutes. Empty selects the highest published version when the workflow of the Application runs. This is not the API line (`v1`, `v2`).").default(""),
		"parameters": paramOf(objectType).describe("Values for the parameters the crate declares in `_crate.cue`. The crate's `enabled` conditions read them.").optional(),
		"onlyLines": t.list(t.string()).describe("The only API lines to install, by apiVersion, such as `[\"v2\"]`. A line named here still installs only if the crate enables it. Do not set it together with `skipLines`.").optional().ui("advanced"),
		"skipLines": t.list(t.string()).describe("API lines to leave out, by apiVersion. Every other line is left to the crate. Do not set it together with `onlyLines`.").optional().ui("advanced"),
		"deprecatedLines": paramOf(mapType(stringType)).describe("Lines kept for the Applications that use them although the selection leaves them out, each with what first left it out, `addon:\u003caddon\u003e@\u003cversion\u003e`. Their definitions are marked deprecated. An addon upgrade sets it.").optional().hidden().ui("hidden"),
		"auxiliary": t.bool().describe("If false, the crate's auxiliary resources are not installed, only its definitions. Leaving it unset installs them.").optional().ui("advanced"),
		"runtimeClusters": paramOf(cratePlacement).describe("Clusters that receive the crate's runtime objects: those it marks `runtime`, and those with no mark unless it defaults them to `hub`. Hub objects and definitions stay on the hub. Without `runtimeClusters`, runtime objects go to every cluster, the hub included.").optional(),
		"placement": paramOf({
	[optional("clusters")]: listType(stringType),
	[optional("clusterLabelSelector")]: mapType(stringType),
	[optional("allowEmpty")]: boolType,
}).describe("The 1.12.0-alpha.3 spelling of `runtimeClusters`, still read until v1.13. Do not set both.").optional().hidden().ui("hidden"),
		"lines": paramOf(anyType).optional().hidden(),
		"namespace": paramOf(anyType).optional().removed("namespace is no longer accepted: a crate's definitions install into the namespace of the Application that installs it"),
	}),
	// The members the crate's Application renders with install beside it.
	outputs: {
		...spread(objForKV(render.returns().bootstrap, (key_, bootstrap) => ({
				[key(fmt`bootstrap-${key_}`)]: {
					resource: bootstrap,
				},
			}))),
	},
	workload: {
		resource: render.returns().application,
	},
}));
