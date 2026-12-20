import (
	"encoding/json"
	"encoding/yaml"
	"strings"
	"vela/definition"
	"vela/http"
	"vela/kube"
	"vela/registry"
)

// Text decoded as JSON or YAML when it is marked as such, and kept as a string otherwise.
#Decoded: {
	#text: string
	#json: bool
	#yaml: bool
	out: [
		if #json {json.Unmarshal(#text)},
		if #yaml {yaml.Unmarshal(#text)},
		#text,
	][0]
}

"configmap-local": definition.#Source & {
	description: "Reads a ConfigMap's data from the Application's own namespace on the hub, or, with from: placement, from the cluster being rendered for. Values are strings, as Kubernetes stores them."
	schema: data: [string]: string
	storage: {storageTTL: "5m", onStaleFailure: "use-stale"}
	params: {
		name: {type: string, required: true, description: "Name of the ConfigMap"}
		from: {type: "hub" | "placement", default: "hub", description: "Where to read it. hub (the default) reads the Application's own namespace on the hub, wherever the component is placed. placement reads the cluster the component is rendered for: on the hub, the Application's own namespace; on another cluster, the namespace the Application's topology placed the component in."}
	}
	run: {
		// On a managed cluster, the placement namespace is one the Application's topology deploys
		// to, which the project is permitted to use. On the hub, a placement namespace could be
		// another project's: the read runs as the controller, so it stays in the Application's own.
		_onSpoke: params.from.value == "placement" && context.cluster != "local" && context.cluster != ""
		_cluster: [if _onSpoke {context.cluster}, "local"][0]
		_namespace: [if _onSpoke {context.namespace}, context.appNamespace][0]
		_cm: kube.#Get & {
			$params: {
				cluster: _cluster
				resource: {
					apiVersion: "v1"
					kind:       "ConfigMap"
					metadata: {
						name:      params.name.value
						namespace: _namespace
					}
				}
			}
		}
		output: data: _cm.$returns.data
	}
}

"git-file": definition.#Source & {
	description: "Reads a file from a registry configured in this cluster, optionally at a given branch or tag. YAML and JSON are parsed; anything else comes back as a string."
	schema: {
		content: _
		found:   bool
	}
	storage: {storageTTL: "30m", onStaleFailure: "use-stale"}
	params: {
		registry: {type: string, required: true, description: "Name of a registry configured in this cluster"}
		path: {type: string, required: true, description: "Path of the file within that registry"}
		ref: {type: string, description: "Branch, tag or commit to read at. Defaults to whatever the registry pinned."}
		required: {type: bool, default: true, description: "Fail resolution when the file is absent. Set false to read an optional file, which then resolves with found: false and content: null."}
	}
	run: {
		_file: registry.#ReadFile & {
			$params: {
				registry: params.registry.value
				path:     params.path.value
				if params.ref.value != _|_ {
					ref: params.ref.value
				}
			}
		}
		errs: [if params.required.value && !_file.$returns.found {
			"required file \"\(params.path.value)\" is not in registry \"\(params.registry.value)\"; set required: false to read it as an optional file"
		}]
		_path: params.path.value
		output: {
			found: _file.$returns.found
			content: [
				if !_file.$returns.found {null},
				(#Decoded & {
					#text: _file.$returns.content
					#json: strings.HasSuffix(_path, ".json")
					#yaml: strings.HasSuffix(_path, ".yaml") || strings.HasSuffix(_path, ".yml")
				}).out,
			][0]
		}
	}
}

"http-get": definition.#Source & {
	description: "GETs a URL. The response is parsed when Content-Type says JSON or YAML; a non-2xx fails the source rather than becoming its value."
	schema: {
		content:    _
		statusCode: int
	}
	storage: {storageTTL: "5m", onStaleFailure: "use-stale"}
	params: url: {type: string, required: true, description: "The URL to GET"}
	run: {
		_res: http.#Get & {
			$params: url: params.url.value
		}
		_status: _res.$returns.statusCode
		errs: [if _status < 200 || _status > 299 {"GET \(params.url.value) returned \(_status)"}]
		_contentType: *strings.ToLower(_res.$returns.header["Content-Type"][0]) | ""
		output: {
			statusCode: _status
			content: (#Decoded & {
				#text: *_res.$returns.body | ""
				#json: strings.Contains(_contentType, "json")
				#yaml: strings.Contains(_contentType, "yaml") || strings.Contains(_contentType, "yml")
			}).out
		}
	}
}
