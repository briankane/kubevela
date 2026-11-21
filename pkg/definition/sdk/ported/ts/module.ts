// module, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "component",
	name: "module",
	imports: ["vela/module"],
	prelude: String.raw`// #OwnedAppStatus reports the owned Application's health: Ready:<healthy>/<total>
// of its components, the shape webservice reports, naming the first failing one.
#OwnedAppStatus: definition.#Status & {
	let st = context.output.status
	let phase = [if st.status != _|_ {st.status}, ""][0]
	let services = [if st.services != _|_ {st.services}, []][0]
	let unhealthy = [for s in services if !s.healthy {s}]
	let first = [if len(unhealthy) > 0 if unhealthy[0].name != _|_ {unhealthy[0].name}, ""][0]
	let reason = [
		if len(unhealthy) > 0 {" \(first) unhealthy"},
		if phase != "running" && phase != "" {" \(phase)"},
		"",
	][0]
	healthy: phase == "running" && len(unhealthy) == 0
	// With nothing to count yet, the phase is all there is to report.
	message: [
		if len(services) > 0 {"Ready:\(len(services)-len(unhealthy))/\(len(services))\(reason)"},
		if phase == "" {"pending"},
		phase,
	][0]
}

#Placement: {
	clusters?: [...string]
	clusterLabelSelector?: [string]: string
	allowEmpty?: bool
}

// Registry is a component rendering an owned Application. What it renders can
// change while the properties stay the same (a new tag, or a tag re-pushed), so
// every workflow run applies it again.
let Registry = definition.#Component & {
	annotations: "definition.oam.dev/redispatch-on-workflow-run": "true"

	workload: type: "autodetects.core.oam.dev"
	status: #OwnedAppStatus
}
`,
	spec: all(cue("Registry"), {
		description: "Install a module: fetch it and render its owned Application",
		params: decl({
			"module": t.string().describe("Module name; defaults to the component name.").default(cue("context.name")),
			"registry": t.string().describe("Registry name; empty means the configured default.").default(""),
			"version": t.string().describe("Module package version (the OCI/ECR tag vela module publish writes from\n_module.cue's version field). Empty means the latest published version.\nThis is not the API line (apiVersion v1/v2), which is unaffected.").default(""),
			"placement": t.cue("#Placement").describe("Where objects marked runtime are installed. Unmarked objects and\ndefinitions stay on the hub. Set clusters or clusterLabelSelector.").optional(),
			"namespace": t.cue("_").optional().removed("namespace is no longer accepted: a module's definitions install into the namespace of the Application that installs it"),
		}),
		[Let("fromAddon")]: and(ctx.appLabels["addons.oam.dev/name"].isSet(), ctx.appAnnotations["modules.oam.dev/install-namespace"].isSet()),
		_namespace: cue("[if fromAddon {context.appAnnotations[\"modules.oam.dev/install-namespace\"]}, context.namespace][0]"),
		_render: cue(String.raw`module.#Render & {
	$params: {
		module:    params.module.value
		registry:  params.registry.value
		namespace: _namespace
		version:   params.version.value
		if params.placement.value != _|_ {
			placement: params.placement.value
		}
	}
}`),
		workload: {
			resource: cue("_render.$returns.application"),
		},
	}),
}));
