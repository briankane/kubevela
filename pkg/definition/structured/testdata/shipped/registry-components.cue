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
	annotations: {
		"definition.oam.dev/redispatch-on-workflow-run": "true"
		// The owned Application always lives in vela-system, whichever namespace
		// installs it; this lets Applications outside it do so.
		"definition.oam.dev/allowed-system-namespace-types": "Application.v1beta1.core.oam.dev"
	}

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
			ui: ["advanced"]
		}
		placement: {
			type:        #AddonPlacement
			description: "Clusters that the addon installs on. Its inline crates, and its imported crates that set no placement of their own, follow it and keep their hub objects on the hub. Refused for an addon that defines its own topology policy or workflow."
		}
		acknowledge: {
			type: [...string]
			description: "Breaking upgrade boundaries, named in the addon's upgrade rules, that this upgrade may cross."
			ui: ["advanced"]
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
			if params.acknowledge.value != _|_ {
				acknowledge: params.acknowledge.value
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
			description: "Package version, which is the tag that `vela crate publish` writes from the `version` field of `_crate.cue`, or a semver range such as `~1.2.0` that selects the highest matching published version, checked again at most every 10 minutes. Empty selects the highest published version when the workflow of the Application runs. This is not the API line (`v1`, `v2`)."
		}
		parameters: {type: {...}, description: "Values for the parameters the crate declares in `_crate.cue`. The crate's `enabled` conditions read them."}
		onlyLines: {
			type: [...string]
			description: "The only API lines to install, by apiVersion, such as `[\"v2\"]`. A line named here still installs only if the crate enables it. Do not set it together with `skipLines`."
			ui: ["advanced"]
		}
		skipLines: {
			type: [...string]
			description: "API lines to leave out, by apiVersion. Every other line is left to the crate. Do not set it together with `onlyLines`."
			ui: ["advanced"]
		}
		deprecatedLines: {
			type: [string]: string
			description: "Lines kept for the Applications that use them although the selection leaves them out, each with what first left it out, `addon:<addon>@<version>`. Their definitions are marked deprecated. An addon upgrade sets it."
			hidden:      true
			ui: ["hidden"]
		}
		auxiliary: {
			type:        bool
			description: "If false, the crate's auxiliary resources are not installed, only its definitions. Leaving it unset installs them."
			ui: ["advanced"]
		}
		runtimeClusters: {
			type:        #CratePlacement
			description: "Clusters that receive the crate's runtime objects: those it marks `runtime`, and those with no mark unless it defaults them to `hub`. Hub objects and definitions stay on the hub. Without `runtimeClusters`, runtime objects go to every cluster, the hub included."
		}
		placement: {
			type: {
				clusters?: [...string]
				clusterLabelSelector?: [string]: string
				allowEmpty?: bool
			}
			description: "The 1.12.0-alpha.3 spelling of `runtimeClusters`, still read until v1.13. Do not set both."
			hidden:      true
			ui: ["hidden"]
		}
		// lines is not a property; the provider refuses it, naming onlyLines
		// and skipLines.
		lines: {type: _, optional: true, hidden: true}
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

	// The provider checks runtimeClusters, during admission too.
	_render: crate.#Render & {
		$params: {
			crate:     params.crate.value
			registry:  params.registry.value
			namespace: _namespace
			version:   params.version.value
			for k in ["runtimeClusters", "placement", "parameters", "onlyLines", "skipLines", "lines", "deprecatedLines", "auxiliary"] if params[k].value != _|_ {
				(k): params[k].value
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
