import "vela/test"

_v2: {
	apiVersion: "definition.oam.dev/v2alpha1"
	kind:       "Definition"
	metadata: {
		name:      "acme-web-v2-web-service"
		namespace: "vela-system"
		labels: {
			"definition.oam.dev/crate":             "acme-web"
			"definition.oam.dev/crate-api-version": "v2"
		}
	}
	spec: {role: "#Component", name: "web-service", header: {}, params: [], body: "{}"}
}

"a line with a definition on the cluster is installed": test.#SourceExec & {
	definition: "crate-line-installed"
	parameter: {crate: "acme-web", apiVersion: "v2"}
	resources: [_v2]
	expect: {
		output: installed: true
		calls: "vela/kube": "#List": [{$params: filter: matchingLabels: {
			"definition.oam.dev/crate":             "acme-web"
			"definition.oam.dev/crate-api-version": "v2"
		}}]
	}
}

"a line with none is not": test.#SourceExec & {
	definition: "crate-line-installed"
	parameter: {crate: "acme-web", apiVersion: "v3"}
	resources: [_v2]
	expect: output: installed: false
}

"is kept for thirty seconds, serving stale on failure": test.#SourceExec & {
	definition: "crate-line-installed"
	parameter: {crate: "acme-web", apiVersion: "v2"}
	expect: storage: {ttl: "30s", onStaleFailure: "use-stale"}
}
