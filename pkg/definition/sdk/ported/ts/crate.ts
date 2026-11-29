// crate, generated from its CUE by structured.GenerateSDK.
import { and, anyType, at, boolType, componentSchema, context, decl, def, eq, field, firstOf, fmt, gt, hidden, If, key, len, Let, listFor, listType, local, mapType, marked, ne, not, objectType, objForKV, onlyIf, optional, orElse, paramOf, paramRefs, spread, statusSchema, stringType, sub, t } from "../../ts/typed";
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
		// The provider checks placement, during admission too.
		[render]: crate.Render.callWith({
			crate: p.crate,
			registry: p.registry,
			namespace: namespace,
			version: p.version,
			[If(p.placement.isSet())]: {
				placement: p.placement,
			},
			[If(p.install.isSet())]: {
				install: p.install,
			},
		}),
	},
	description: "Install a crate: fetch it and render its owned Application",
	params: decl({
		"crate": t.string().describe("Crate name. It must match `crate` in the `_crate.cue` of the package. Defaults to the component name.").default(ctx.name),
		"registry": t.string().describe("Name of a crate registry added with `vela crate registry add`. Empty selects the only configured registry, or the one named `catalog` when several exist.").default(""),
		"version": t.string().describe("Package version, which is the OCI tag that `vela crate publish` writes from the `version` field of `_crate.cue`. Empty selects the highest published semver tag when the workflow of the Application runs. This is not the API line (`v1`, `v2`).").default(""),
		"placement": paramOf(cratePlacement).describe("Clusters that receive the objects that the crate marks `runtime`. Objects with no mark and definitions stay on the hub. Without `placement`, all objects install on the hub.").optional(),
		"install": paramOf(objectType).describe("Values of the crate's install parameters").optional(),
		"namespace": paramOf(anyType).optional().removed("namespace is no longer accepted: a crate's definitions install into the namespace of the Application that installs it"),
	}),
	// The members the crate's Application renders with install beside it.
	outputs: {
		...spread(objForKV(render.returns().bootstrap, (key_, bootstrap2) => ({
				[key(fmt`bootstrap-${key_}`)]: {
					resource: bootstrap2,
				},
			}))),
	},
	workload: {
		resource: render.returns().application,
	},
}));
