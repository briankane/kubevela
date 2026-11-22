// module, generated from its CUE by structured.GenerateSDK.
import { all, and, anyType, at, boolType, call, Clause, clauses, componentSchema, context, cue, decl, def, Doc, each, eq, field, firstOf, fmt, For, gt, hidden, If, len, Let, listType, local, mapType, ne, not, optional, or, orElse, paramOf, paramRefs, rawParam, statusSchema, stringType, sub, t } from "../../ts/typed";
import { defineComponent } from "../../ts/roles";
import { module_ } from "../../ts/workload";

const p = paramRefs();
const ctx = context();
const ownedAppStatus = def("OwnedAppStatus");
const placement = def("Placement");
const registry = local("Registry");
const namespace = hidden("namespace");
const render = hidden("render");
const first = local("first");
const fromAddon = local("fromAddon");
const phase = local("phase");
const reason = local("reason");
const s = local("s");
const services = local("services");
const st = local("st");
const unhealthy = local("unhealthy");

console.log(defineComponent({
	name: "module",
	imports: ["vela/module"],
	helpers: {
		// #OwnedAppStatus reports the owned Application's health: Ready:<healthy>/<total>
		// of its components, the shape webservice reports, naming the first failing one.
		[ownedAppStatus]: all(statusSchema, {
			[Let("st")]: ctx.output.status,
			[Let("phase")]: orElse(st.status, ""),
			[Let("services")]: orElse(st.services, []),
			[Let("unhealthy")]: [
				each(clauses(For("s", services), If(not(s.healthy))), s),
			],
			[Let("first")]: firstOf(each(clauses(If(gt(len(unhealthy), 0)), If(field(at(unhealthy, 0), "name").isSet())), field(at(unhealthy, 0), "name")), ""),
			[Let("reason")]: firstOf(each(If(gt(len(unhealthy), 0)), fmt` ${first} unhealthy`), each(If(and(ne(phase, "running"), ne(phase, ""))), fmt` ${phase}`), ""),
			healthy: and(eq(phase, "running"), eq(len(unhealthy), 0)),
			// With nothing to count yet, the phase is all there is to report.
			message: firstOf(each(If(gt(len(services), 0)), fmt`Ready:${sub(len(services), len(unhealthy))}/${len(services)}${reason}`), each(If(eq(phase, "")), "pending"), phase),
		}),
		[placement]: {
			[optional("clusters")]: listType(stringType),
			[optional("clusterLabelSelector")]: mapType(stringType),
			[optional("allowEmpty")]: boolType,
		},
		// Registry is a component rendering an owned Application. What it renders can
		// change while the properties stay the same (a new tag, or a tag re-pushed), so
		// every workflow run applies it again.
		[Let("Registry")]: all(componentSchema, {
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
		// the module. An owned addon Application lives in vela-system, so it carries
		// the installing namespace in an annotation, honoured only there.
		[Let("fromAddon")]: and(at(ctx.appLabels, "addons.oam.dev/name").isSet(), at(ctx.appAnnotations, "modules.oam.dev/install-namespace").isSet()),
		[namespace]: firstOf(each(If(fromAddon), at(ctx.appAnnotations, "modules.oam.dev/install-namespace")), ctx.namespace),
		// The provider checks placement, during admission too.
		[render]: all(module_.Render, {
			$params: {
				module: p.module,
				registry: p.registry,
				namespace: namespace,
				version: p.version,
				[If(p.placement.isSet())]: {
					placement: p.placement,
				},
			},
		}),
	},
	description: "Install a module: fetch it and render its owned Application",
	params: decl({
		"module": t.string().describe("Module name; defaults to the component name.").default(ctx.name),
		"registry": t.string().describe("Registry name; empty means the configured default.").default(""),
		"version": t.string().describe("Module package version (the OCI/ECR tag vela module publish writes from\n_module.cue's version field). Empty means the latest published version.\nThis is not the API line (apiVersion v1/v2), which is unaffected.").default(""),
		"placement": paramOf(placement).describe("Where objects marked runtime are installed. Unmarked objects and\ndefinitions stay on the hub. Set clusters or clusterLabelSelector.").optional(),
		"namespace": paramOf(anyType).optional().removed("namespace is no longer accepted: a module's definitions install into the namespace of the Application that installs it"),
	}),
	workload: {
		resource: render.$returns.application,
	},
}));
