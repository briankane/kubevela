import "vela/kube"

// v2 installs while a ConfigMap in the crate's namespace switches it on.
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
_items: [if _flags.$returns.items != _|_ {_flags.$returns.items}, []][0]
enabled: len(_items) > 0
