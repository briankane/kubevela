import (
	"vela/addon"
	"vela/definition"
	"vela/crate"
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

#AddonPlacement: {
	// +usage=Names of the clusters, as `vela cluster list` shows them. `local` is the hub. Do not set it together with `clusterLabelSelector`.
	clusters?: [...string]
	// +usage=Cluster labels to match. All labels must match. Do not set it together with `clusters`.
	clusterLabelSelector?: [string]: string
	// +usage=If true, the install succeeds when `clusterLabelSelector` matches no cluster.
	allowEmpty?: bool
}

#CratePlacement: {
	// +usage=Names of the clusters, as `vela cluster list` shows them. `local` is the hub. Do not set it together with `clusterLabelSelector`.
	clusters?: [...string]
	// +usage=Cluster labels to match. All labels must match. Do not set it together with `clusters`.
	clusterLabelSelector?: [string]: string
	// +usage=If true, the install succeeds when `clusterLabelSelector` matches no cluster. A name in `clusters` that is not a cluster always fails.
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
		addon: {type: string, default: context.name, required: true, description: "Addon name. Defaults to the component name."}
		version: {type: string, default: "", description: "Exact addon version. Empty selects the latest stable version."}
		registry: {type: string, default: "", description: "Name of an addon registry added with `vela addon registry add`. Empty searches the configured registries."}
		properties: {
			type: {...}
			required:    true
			description: "The parameters of the addon itself, passed to its templates.\nAn open struct (defaults to empty) so any addon-specific parameters\nare accepted; kept as a plain struct (not a \"*{} | {...}\" union) so\nthe SDK generator produces valid code."
		}
		skipVersionValidation: {
			type:        bool
			default:     false
			description: "If true, skip the check of the KubeVela and Kubernetes versions that the addon requires."
		}
		placement: {
			type:        #AddonPlacement
			description: "Clusters that the addon installs on. Its inline crates, and its imported crates that set no placement of their own, follow it and keep their hub objects on the hub. Refused for an addon that defines its own topology policy or workflow."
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
			// record of where its crates install their definitions.
			namespace: context.namespace
			if params.placement.value != _|_ {
				placement: params.placement.value
			}
		}
	}
	workload: resource: _render.$returns.application
}

"crate": Registry & {
	description: "Install a crate: fetch it and render its owned Application"
	params: {
		crate: {type: string, default: context.name, required: true, description: "Crate name. It must match `crate` in the `_crate.cue` of the package. Defaults to the component name."}
		registry: {type: string, default: "", description: "Name of a crate registry added with `vela crate registry add`. Empty selects the only configured registry, or the one named `catalog` when several exist."}
		version: {
			type:        string
			default:     ""
			description: "Package version, which is the OCI tag that `vela crate publish` writes from the `version` field of `_crate.cue`. Empty selects the highest published semver tag when the workflow of the Application runs. This is not the API line (`v1`, `v2`)."
		}
		placement: {
			type:        #CratePlacement
			description: "Clusters that receive the objects that the crate marks `runtime`. Objects with no mark and definitions stay on the hub. Without `placement`, all objects install on the hub."
		}
		install: {type: {...}, description: "Values of the crate's install parameters"}
		namespace: {
			type: _
			// A namespace set here would install the crate somewhere its
			// author did not ask for.
			removed: "namespace is no longer accepted: a crate's definitions install into the namespace of the Application that installs it"
		}
	}

	// The definitions install into the namespace of the Application installing
	// the crate. An owned addon Application lives in vela-system, so it carries
	// the installing namespace in an annotation, honoured only there.
	let fromAddon = context.appLabels["addons.oam.dev/name"] != _|_ && context.appAnnotations["crates.oam.dev/install-namespace"] != _|_
	_namespace: [if fromAddon {context.appAnnotations["crates.oam.dev/install-namespace"]}, context.namespace][0]

	// The provider checks placement, during admission too.
	_render: crate.#Render & {
		$params: {
			crate:     params.crate.value
			registry:  params.registry.value
			namespace: _namespace
			version:   params.version.value
			if params.placement.value != _|_ {
				placement: params.placement.value
			}
			if params.install.value != _|_ {
				install: params.install.value
			}
		}
	}
	workload: resource: _render.$returns.application
	// The members the crate's Application renders with install beside it.
	outputs: {
		for i, o in _render.$returns.bootstrap {
			"bootstrap-\(i)": resource: o
		}
	}
}
