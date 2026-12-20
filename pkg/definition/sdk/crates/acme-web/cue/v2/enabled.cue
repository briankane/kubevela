import (
	"vela/definition"
	"vela/kube"
)

// enabled holds while a ConfigMap in the crate's namespace switches v2 on.
enabled: definition.#Source & {
	description: "Whether acme-web's v2 line is switched on."
	schema: enabled: bool
	storage: {
		storageTTL:     "30s"
		onStaleFailure: "use-stale"
	}
	run: {
		_flags: kube.#List & {$params: {
			resource: {apiVersion: "v1", kind: "ConfigMap"}
			filter: {
				namespace: context.namespace
				matchingLabels: {
					"acme.com/flags":     "acme-web"
					"acme.com/enable-v2": "true"
				}
			}
		}}
		// A list matching nothing may hold no items at all.
		_items: *_flags.$returns.items | []
		output: enabled: len(_items) > 0
	}
}
