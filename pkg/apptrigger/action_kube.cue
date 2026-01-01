// vela/kube as a trigger's action has it: on the hub, in the Application's own
// namespace, as the Application's identity. A namespace left out is the
// Application's.
package kube

#Apply: {
	#do:       "apply"
	#provider: "kube"

	// +usage=The params of this action
	$params: {
		// +usage=The hub only: leave it out
		cluster: *"" | string
		// +usage=The resource to apply, with server-side apply
		resource: {...}
	}
	// +usage=The resource as applied
	$returns: {...}
}

#Get: {
	#do:       "get"
	#provider: "kube"

	// +usage=The params of this action
	$params: {
		// +usage=The hub only: leave it out
		cluster: *"" | string
		// +usage=The resource to get
		resource: #reference
	}
	// +usage=The resource read
	$returns: {...}
}

#List: {
	#do:       "list"
	#provider: "kube"

	// +usage=The params of this action
	$params: {
		// +usage=The hub only: leave it out
		cluster: *"" | string
		// +usage=The kind to list
		resource: {
			apiVersion: string
			kind:       string
		}
		filter?: {
			// +usage=The Application's namespace, or left out
			namespace: *"" | string
			// +usage=The labels to match
			matchingLabels?: {...}
		}
	}
	// +usage=The list read
	$returns: {...}
}

#Patch: {
	#do:       "patch"
	#provider: "kube"

	// +usage=The params of this action
	$params: {
		// +usage=The hub only: leave it out
		cluster: *"" | string
		// +usage=The resource to patch
		resource: #reference
		// +usage=The Kubernetes patch
		patch: *{
			type: "merge"
			data: {...}
		} | {
			type: "json"
			data: [...{...}]
		} | {
			type: "strategic"
			data: {...}
		}
	}
	// +usage=The resource as patched
	$returns: {...}
}

#reference: {
	apiVersion: string
	kind:       string
	metadata: {
		name:       string
		namespace?: string
	}
}
