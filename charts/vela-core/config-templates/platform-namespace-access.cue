// Access rules: namespaces no project owns, such as monitoring, that Tenants'
// projects may read and write into. Honoured only in the system definition
// namespace. vela-core reads the Config's properties; the template renders
// nothing.
metadata: {
	name:        "platform-namespace-access"
	alias:       "Platform Namespace Access"
	description: "Lets Tenants' projects reach namespaces no project owns."
	scope:       "namespace"
	sensitive:   false
}

template: {
	parameter: {
		rules?: [...{
			// +usage=Names the rule in logs, Events and the metric
			name: string
			// +usage=What people choosing the rule read
			title?: string
			// +usage=Tenants whose projects may take the rule up, those of the Tenants below them included
			tenants?: [...string]
			// +usage=Projects given the rule directly, as <tenant>/<project>
			projects?: [...string]
			// +usage=The clusters it covers, local being the hub; every cluster the project may deploy to when left out
			clusters?: [...string]
			// +usage=The namespaces reached; never one of a project's or a Tenant's
			namespaces: [...string]
			// +usage=Read the Configs in them
			configs?: bool
			// +usage=Read the ConfigMaps in them
			configMaps?: bool
			// +usage=Read the Secrets in them
			secrets?: bool
			// +usage=Further kinds, each as Kind.version[.group], with the verbs allowed
			rules?: [...{
				kinds: [...string]
				verbs: [...string]
			}]
			// +usage=Log, record an Event and count every use
			report?: bool
			// +usage=A date (2027-03-01) or RFC 3339 time after which the rule is ignored
			expires?: string
		}]
	}
}
