// addon, generated from its CUE by structured.GenerateSDK.
import { all, and, at, boolType, call, Clause, clauses, componentSchema, context, cue, decl, def, Doc, each, eq, field, firstOf, fmt, For, gt, hidden, If, len, Let, listType, local, mapType, ne, not, objectType, optional, or, orElse, paramOf, paramRefs, rawParam, statusSchema, stringType, sub, t } from "../../ts/typed";
import { defineComponent } from "../../ts/roles";
import { addon } from "../../ts/workload";

const p = paramRefs();
const ctx = context();
const ownedAppStatus = def("OwnedAppStatus");
const placement = def("Placement");
const registry = local("Registry");
const render = hidden("render");
const first = local("first");
const phase = local("phase");
const reason = local("reason");
const s = local("s");
const services = local("services");
const st = local("st");
const unhealthy = local("unhealthy");

console.log(defineComponent({
	name: "addon",
	imports: ["vela/addon"],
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
		[render]: all(addon.Render, {
			$params: {
				addon: p.addon,
				version: p.version,
				registry: p.registry,
				properties: p.properties,
				skipVersionValidate: p.skipVersionValidation,
				// The owned Application lives in vela-system, so this is the only
				// record of where its modules install their definitions.
				namespace: ctx.namespace,
				[If(p.placement.isSet())]: {
					placement: p.placement,
				},
			},
		}),
	},
	description: "Install an addon as a component; the addon's Application is tracked by this Application.",
	params: decl({
		"addon": t.string().describe("Addon name; defaults to the component name.").default(ctx.name),
		"version": t.string().describe("Exact version; empty means latest stable version.").default(""),
		"registry": t.string().describe("Registry name; empty means the configured default.").default(""),
		"properties": paramOf(objectType).describe("The addon's own parameters, passed through to its templates.\nAn open struct (defaults to empty) so any addon-specific parameters\nare accepted; kept as a plain struct (not a \"*{} | {...}\" union) so\nthe SDK generator produces valid code."),
		"skipVersionValidation": t.bool().describe("Skip the addon's vela/kubernetes SystemRequirements check (mirrors the\nimperative skipVersionValidate escape hatch). Defaults to enforcing it.").default(false),
		"placement": paramOf(placement).describe("Where the addon installs, in the same form as a type: module\ncomponent's placement. Its imported modules follow it, keeping their\nhub objects on the hub. Set clusters or clusterLabelSelector. Refused\nfor an addon that defines its own topology policy or workflow.").optional(),
	}),
	workload: {
		resource: render.$returns.application,
	},
}));
