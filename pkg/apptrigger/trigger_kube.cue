// vela/kube as a TriggerDefinition has it: reads only, on the hub, in the
// Application's own namespace. A namespace left out is the Application's.
package kube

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

#reference: {
	apiVersion: string
	kind:       string
	metadata: {
		name:       string
		namespace?: string
	}
}
