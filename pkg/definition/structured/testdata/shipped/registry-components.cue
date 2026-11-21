import (
	"vela/addon"
	"vela/definition"
	"vela/module"
)

// The components that fetch a package from a registry and render its own
// Application as their output.

// #OwnedAppStatus reports the owned Application's health: Ready:<healthy>/<total>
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

"addon": Registry & {
	description: "Install an addon as a component; the addon's Application is tracked by this Application."
	params: {
		addon: {type: string, default: context.name, required: true, description: "Addon name; defaults to the component name."}
		version: {type: string, default: "", description: "Exact version; empty means latest stable version."}
		registry: {type: string, default: "", description: "Registry name; empty means the configured default."}
		properties: {
			type: {...}
			required:    true
			description: "The addon's own parameters, passed through to its templates.\nAn open struct (defaults to empty) so any addon-specific parameters\nare accepted; kept as a plain struct (not a \"*{} | {...}\" union) so\nthe SDK generator produces valid code."
		}
		skipVersionValidation: {
			type:        bool
			default:     false
			description: "Skip the addon's vela/kubernetes SystemRequirements check (mirrors the\nimperative skipVersionValidate escape hatch). Defaults to enforcing it."
		}
		placement: {
			type:        #Placement
			description: "Where the addon installs, in the same form as a type: module\ncomponent's placement. Its imported modules follow it, keeping their\nhub objects on the hub. Set clusters or clusterLabelSelector. Refused\nfor an addon that defines its own topology policy or workflow."
		}
	}

	_render: addon.#Render & {
		$params: {
			addon:               params.addon.value
			version:             params.version.value
			registry:            params.registry.value
			properties:          params.properties.value
			skipVersionValidate: params.skipVersionValidation.value
			// The owned Application lives in vela-system, so this is the only
			// record of where its modules install their definitions.
			namespace: context.namespace
			if params.placement.value != _|_ {
				placement: params.placement.value
			}
		}
	}
	workload: resource: _render.$returns.application
}

"module": Registry & {
	description: "Install a module: fetch it and render its owned Application"
	params: {
		module: {type: string, default: context.name, required: true, description: "Module name; defaults to the component name."}
		registry: {type: string, default: "", description: "Registry name; empty means the configured default."}
		version: {
			type:        string
			default:     ""
			description: "Module package version (the OCI/ECR tag vela module publish writes from\n_module.cue's version field). Empty means the latest published version.\nThis is not the API line (apiVersion v1/v2), which is unaffected."
		}
		placement: {
			type:        #Placement
			description: "Where objects marked runtime are installed. Unmarked objects and\ndefinitions stay on the hub. Set clusters or clusterLabelSelector."
		}
		namespace: {
			type:    _
			// A namespace set here would install the module somewhere its
			// author did not ask for.
			removed: "namespace is no longer accepted: a module's definitions install into the namespace of the Application that installs it"
		}
	}

	// The definitions install into the namespace of the Application installing
	// the module. An owned addon Application lives in vela-system, so it carries
	// the installing namespace in an annotation, honoured only there.
	let fromAddon = context.appLabels["addons.oam.dev/name"] != _|_ && context.appAnnotations["modules.oam.dev/install-namespace"] != _|_
	_namespace: [if fromAddon {context.appAnnotations["modules.oam.dev/install-namespace"]}, context.namespace][0]

	// The provider checks placement, during admission too.
	_render: module.#Render & {
		$params: {
			module:    params.module.value
			registry:  params.registry.value
			namespace: _namespace
			version:   params.version.value
			if params.placement.value != _|_ {
				placement: params.placement.value
			}
		}
	}
	workload: resource: _render.$returns.application
}
