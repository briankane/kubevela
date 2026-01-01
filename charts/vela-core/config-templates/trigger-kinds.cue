metadata: {
	name:        "vela-core-trigger-kinds"
	alias:       "Application Trigger Kinds"
	description: "The kinds an Application's resource-watcher triggers may watch."
	scope:       "system"
	sensitive:   false
}

template: {
	parameter: {
		// +usage=Kinds a resource-watcher trigger may watch. In vela-system these are the kinds for every namespace (Secret and ConfigMap when no Config sets them); in another namespace they narrow those for its Applications, and never widen them.
		kinds: [...{
			// +usage=The kind's apiVersion, such as v1 or apps/v1
			apiVersion: string
			// +usage=The kind, such as Secret
			kind: string
		}]
	}
}
