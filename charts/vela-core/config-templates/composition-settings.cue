// Settings for compositions: which namespaces besides vela-system may hold
// the composition definitions the controller honours, and when drift
// correction stops. The controller reads the Config named
// composition-settings in vela-system.
metadata: {
	name:        "composition-settings"
	alias:       "Composition settings"
	description: "Namespaces, besides vela-system, whose composition definitions the controller honours, and the limits on drift correction."
	scope:       "namespace"
	sensitive:   false
}

template: {
	parameter: {
		// +usage=Namespaces whose ComponentDefinitions of type composition are honoured, besides vela-system. A composition calls out as the controller, so list only namespaces whose definition authors you trust with that.
		allowedNamespaces: *[] | [...string & =~"^[a-z0-9]([-a-z0-9]*[a-z0-9])?$"]
		// +usage=When drift correction stops. A drift policy on an Application overrides these for its components.
		drift?: {
			// +usage=Corrections within window after which drift is reported and no longer corrected, so a fight with another writer stops. 5 when unset.
			maxCorrections?: int & >0
			// +usage=The window the corrections are counted in, a duration such as 1h. 1h when unset.
			window?: string & =~"^([0-9]+(ns|us|ms|s|m|h))+$"
		}
	}
}
