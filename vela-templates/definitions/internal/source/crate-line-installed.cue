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
		// +usage=The namespace the crate's definitions install in, vela-system when unset
		namespace?: string
	}

	_list: kube.#List & {
		$params: {
			resource: {
				apiVersion: "definition.oam.dev/v2alpha1"
				kind:       "Definition"
			}
			filter: {
				// Picked from a list: kube.#List's own default would cancel a default here.
				namespace: [if parameter.namespace != _|_ {parameter.namespace}, "vela-system"][0]
				matchingLabels: {
					"definition.oam.dev/crate":             parameter.crate
					"definition.oam.dev/crate-api-version": parameter.apiVersion
				}
			}
		}
	}

	// A list matching nothing may hold no items at all.
	_items: [if _list.$returns.items != _|_ {_list.$returns.items}, []][0]
	output: installed: len(_items) > 0
}
