// Settings for compositions: which namespaces besides vela-system may hold
// the composition definitions the controller honours. The controller reads
// the Config named composition-settings in vela-system.
metadata: {
	name:        "composition-settings"
	alias:       "Composition settings"
	description: "Namespaces, besides vela-system, whose composition definitions the controller honours."
	scope:       "namespace"
	sensitive:   false
}

template: {
	parameter: {
		// +usage=Namespaces whose ComponentDefinitions of type composition are honoured, besides vela-system. A composition calls out as the controller, so list only namespaces whose definition authors you trust with that.
		allowedNamespaces: *[] | [...string & =~"^[a-z0-9]([-a-z0-9]*[a-z0-9])?$"]
	}
}
