import "vela/kube"

"crate-line-installed": {
	type: "source"
	annotations: {}
	labels: {}
	description: "Reports whether a crate API line's definitions are installed on the cluster being rendered for."
}

template: {
	schema: installed: bool

	storage: {
		storageTTL:     "30s"
		onStaleFailure: "use-stale"
	}

	parameter: {
		// +usage=The crate
		crate: string
		// +usage=The API line
		apiVersion: string
	}

	_list: kube.#List & {
		$params: {
			cluster: context.cluster
			resource: {
				apiVersion: "definition.oam.dev/v2alpha1"
				kind:       "Definition"
			}
			filter: matchingLabels: {
				"definition.oam.dev/crate":             parameter.crate
				"definition.oam.dev/crate-api-version": parameter.apiVersion
			}
		}
	}

	output: installed: len(_list.$returns.items) > 0
}
