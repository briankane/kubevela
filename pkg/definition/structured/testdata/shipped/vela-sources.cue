import (
	"encoding/json"
	"strings"
	"vela/definition"
	"vela/kube"
	"vela/velaconfig"
)

#ApplicationKind: {
	apiVersion: "core.oam.dev/v1beta1"
	kind:       "Application"
}

// An Application by name and namespace, as kube.#Get takes it.
#Application: {
	#ApplicationKind
	#name:      string
	#namespace: string
	metadata: {
		name:      #name
		namespace: #namespace
	}
}

// The cluster an Application's service entry is placed in, the hub reporting none.
#ClusterOf: {
	#service: _
	out: [if (*#service.cluster | "") != "" {*#service.cluster | ""}, "local"][0]
}

// A source reporting live status: kept for a minute, and never served stale.
let LiveStatus = definition.#Source & {
	storage: {storageTTL: "1m", onStaleFailure: "fail"}
}

"vela-addon": LiveStatus & {
	description: "Whether a KubeVela addon is installed and running, and the name and namespace of the Application it built - chain into vela-app for the detail. It lists the addon's Applications in vela-system (or the namespace given), so it is for Applications in that namespace; an Application elsewhere needs that namespace to grant it reads (definition.oam.dev/readable-from)."
	schema: {
		installed: bool
		running:   bool
		app:       string
		namespace: string
	}
	params: {
		name: {type: string, required: true, description: "Name of the addon, as `vela addon list` reports it"}
		namespace: {type: string, default: "vela-system", description: "Namespace addon Applications are installed into. Set it where the chart was installed with a non-default systemDefinitionNamespace. An Application outside it needs it to grant reads with definition.oam.dev/readable-from."}
	}
	run: {
		// interpolated, so the parameter's default is settled before it meets kube.#List's own default for filter.namespace
		_addonNamespace: "\(params.namespace.value)"
		_apps: kube.#List & {
			$params: {
				resource: #ApplicationKind
				filter: {
					namespace: _addonNamespace
					matchingLabels: "addons.oam.dev/name": params.name.value
				}
			}
		}
		_items: *_apps.$returns.items | []
		_found: len(_items) > 0
		output: {
			installed: _found
			running: [if _found if (*_items[0].status.status | "") == "running" {true}, false][0]
			app: [if _found {_items[0].metadata.name}, ""][0]
			namespace: _addonNamespace
		}
	}
}

"vela-app": LiveStatus & {
	description: "The status of another KubeVela Application - phase, overall health, workflow state, and per-component status broken down by the cluster each is placed in; for a crate's Application, the crate version, the registry, range and revision it was read at, which of its lines installed and the definition module each line was read from. It reads the Application's status, and a crate Application's labels and annotations; never its spec."
	schema: {
		name:      string
		namespace: string
		phase:     string
		healthy:   bool
		revision?: string
		workflow?: {
			mode:       string
			phase:      string
			suspend:    bool
			terminated: bool
			finished:   bool
			message:    string
		}
		components: [...string]
		clusters: [...string]
		crate?: {
			name:    string
			version: string
			lines: [string]: bool
			lineSources: [string]: {
				name:      string
				version:   string
				registry?: string
				range?:    string
				revision?: string
			}
			origin?: {
				name:      string
				version:   string
				registry?: string
				range?:    string
				revision?: string
			}
		}
		services: [string]: {
			healthy: bool
			clusters: [string]: {
				healthy:   bool
				message:   string
				namespace: string
			}
		}
	}
	params: {
		name: {type: string, required: true, description: "Name of the Application to read"}
		namespace: {type: string, description: "Namespace it lives in. Defaults to the consuming Application's own."}
	}
	run: {
		// The consuming Application's namespace, not the one its component is placed in.
		_ns: *params.namespace.value | context.appNamespace
		_app: kube.#Get & {
			$params: resource: #Application & {#name: params.name.value, #namespace: _ns}
		}
		_status: *_app.$returns.status | {}
		_labels: *_app.$returns.metadata.labels | {}
		_annos: *_app.$returns.metadata.annotations | {}
		_services: *_status.services | []
		_placed: [for s in _services {
			name: s.name
			cluster: (#ClusterOf & {#service: s}).out
			healthy:   s.healthy
			message:   *s.message | ""
			namespace: *s.namespace | ""
		}]
		// Each component's placements in order, keyed by name and then position, so a
		// component's are found without scanning every placement.
		_placedByName: {for i, p in _placed {"\(p.name)": "\(i)": p}}
		_names: [for n, _ in _placedByName {n}]
		// Keyed to true, not to p.cluster: a key every placement in a cluster sets to a
		// computed value costs the evaluator quadratic time in their number.
		_clusters: [for c, _ in {for p in _placed {"\(p.cluster)": true}} {c}]
		output: {
			name:      params.name.value
			namespace: _ns
			phase:     *_status.status | "unknown"
			healthy: len(_services) > 0 && len([for s in _services if !s.healthy {s}]) == 0
			if _status.latestRevision != _|_ {
				revision: _status.latestRevision.name
			}
			if _status.workflow != _|_ {
				workflow: {
					mode:       *_status.workflow.mode | ""
					phase:      *_status.workflow.status | "unknown"
					suspend:    *_status.workflow.suspend | false
					terminated: *_status.workflow.terminated | false
					finished:   *_status.workflow.finished | false
					message:    *_status.workflow.message | ""
				}
			}
			if _labels["definition.oam.dev/crate"] != _|_ {
				crate: {
					name: _labels["definition.oam.dev/crate"]
					// definition.oam.dev/crate-version is 1.12.0-alpha.3's spelling of
					// crates.oam.dev/version, read until v1.13.
					version: [
						if _annos["crates.oam.dev/version"] != _|_ {_annos["crates.oam.dev/version"]},
						if _annos["definition.oam.dev/crate-version"] != _|_ {_annos["definition.oam.dev/crate-version"]},
						"",
					][0]
					lines: [
						if _annos["crates.oam.dev/lines"] != _|_ {json.Unmarshal(_annos["crates.oam.dev/lines"])},
						{},
					][0]
					lineSources: [
						if _annos["crates.oam.dev/line-sources"] != _|_ {json.Unmarshal(_annos["crates.oam.dev/line-sources"])},
						{},
					][0]
					if _annos["crates.oam.dev/origin"] != _|_ {
						origin: json.Unmarshal(_annos["crates.oam.dev/origin"])
					}
				}
			}
			components: _names
			clusters:   _clusters
			services: {
				for n, placements in _placedByName {
					"\(n)": {
						healthy: len([for _, p in placements if !p.healthy {p}]) == 0
						clusters: {
							for _, p in placements {
								"\(p.cluster)": {
									healthy:   p.healthy
									message:   p.message
									namespace: p.namespace
								}
							}
						}
					}
				}
			}
		}
	}
}

"vela-component": LiveStatus & {
	description: "The status of one placement of one component of a KubeVela Application - health, message, details and traits keyed by type, the first of each type where a component carries more than one. Status only; never its spec."
	schema: {
		name:            string
		healthy:         bool
		workloadHealthy: bool
		message:         string
		details: [string]: string
		cluster:   string
		namespace: string
		traits: [string]: {
			healthy: bool
			pending: bool
			message: string
			details: [string]: string
		}
	}
	params: {
		app: {type: string, required: true, description: "Name of the Application"}
		component: {type: string, required: true, description: "Name of the component within it"}
		namespace: {type: string, description: "Namespace the Application lives in. Defaults to the consumer's own."}
		cluster: {type: string, description: "Which placement of the component to read. Defaults to local, the hub."}
	}
	run: {
		// The consuming Application's namespace, not the one its component is placed in.
		_ns: *params.namespace.value | context.appNamespace
		_app: kube.#Get & {
			$params: resource: #Application & {#name: params.app.value, #namespace: _ns}
		}
		_cluster: *params.cluster.value | "local"
		_services: *_app.$returns.status.services | []
		_named: [for s in _services if s.name == params.component.value {
			cluster: (#ClusterOf & {#service: s}).out
			svc: s
		}]
		_matches: [for p in _named if p.cluster == _cluster {p}]
		errs: [
			if len(_named) == 0 {
				"application \(_ns)/\(params.app.value) reports no component \(params.component.value)"
			},
			if len(_named) > 0 && len(_matches) == 0 {
				"component \(params.component.value) of application \(_ns)/\(params.app.value) is not placed in cluster \(_cluster); it is in: " +
				strings.Join([for p in _named {p.cluster}], ", ")
			},
		]
		_svc: [if len(_matches) > 0 {_matches[0].svc}, {}][0]
		_traits: *_svc.traits | []
		output: {
			name:            params.component.value
			healthy:         *_svc.healthy | false
			workloadHealthy: *_svc.workloadHealthy | false
			message:         *_svc.message | ""
			details: *_svc.details | {}
			cluster:   _cluster
			namespace: *_svc.namespace | _ns
			// Keyed by type, so where a component carries two traits of one type the first wins:
			// the guard emits an entry only at the first index of its type.
			traits: {
				for i, t in _traits if [for j, u in _traits if u.type == t.type {j}][0] == i {
					"\(t.type)": {
						healthy: t.healthy
						pending: *t.pending | false
						message: *t.message | ""
						details: *t.details | {}
					}
				}
			}
		}
	}
}

"vela-config": definition.#Source & {
	description: "Reads a KubeVela Config: its properties, the ConfigTemplate it satisfies, and references to the Secret and named objects that template produced. Output values are never returned, only their references. A Config marked sensitive is refused."
	schema: {
		// +sensitive
		properties: _
		template: {
			name:       string
			namespace?: string
		}
		output: {
			apiVersion: string
			kind:       string
			name:       string
			namespace?: string
		}
		outputs: [string]: {
			apiVersion: string
			kind:       string
			name:       string
			namespace?: string
		}
	}
	storage: {storageTTL: "5m", onStaleFailure: "use-stale"}
	params: {
		name: {type: string, required: true, description: "Name of the Config"}
		namespace: {type: string, description: "Namespace it lives in. Defaults to vela-system."}
	}
	run: {
		// Which configs a source may read depends on the namespace of the Application it resolves
		// for, so the resolved value is cached per namespace rather than shared across them.
		_consumerNamespace: context.appNamespace
		_cfg: velaconfig.#Read & {
			$params: {
				name: params.name.value
				if params.namespace.value != _|_ {
					namespace: params.namespace.value
				}
			}
		}
		output: {
			properties: _cfg.$returns.properties
			template:   _cfg.$returns.template
			output:     _cfg.$returns.output
			outputs:    _cfg.$returns.outputs
		}
	}
}
