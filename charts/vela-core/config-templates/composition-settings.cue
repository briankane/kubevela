// Settings for compositions: which namespaces besides vela-system may hold
// the composition definitions the controller honours, when drift correction
// stops, and how many requests a second they may send each host. The controller reads the Config named
// composition-settings in vela-system.
metadata: {
	name:        "composition-settings"
	alias:       "Composition settings"
	description: "Namespaces, besides vela-system, whose composition definitions the controller honours, the limits on drift correction, and the requests a second compositions may send each host."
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
		// +usage=How many requests a second compositions may send each host, so Applications sharing an API stay inside its rate limit. Each process sending them (a controller replica, the API server or CLI previewing) holds to it on its own. A host not listed is not limited.
		rateLimits: *[] | [...{
			// +usage=The host name, such as api.github.com
			host: string & =~"^[A-Za-z0-9]([-.A-Za-z0-9]*[A-Za-z0-9])?$"
			// +usage=Requests a second, such as 5, or 0.5 for one every two seconds
			perSecond: number & >0
			// +usage=Requests that may go at once before the rate applies. 1 when unset.
			burst?: int & >0
		}]
	}
}
