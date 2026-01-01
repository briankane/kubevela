// What Tenants get by default. Only the Config called tenancy in the system
// definition namespace is read. vela-core reads its properties; the template
// renders nothing.
metadata: {
	name:        "tenancy"
	alias:       "Tenancy"
	description: "What the Platform sets up for every Tenant. Only the Config named tenancy is read."
	scope:       "namespace"
	sensitive:   false
}

template: {
	// Closed, so a misspelt setting is refused rather than passed over.
	parameter: close({
		// +usage=The blueprint for every top-level Tenant that names none. With none here, nothing is set up for them
		// +ui:label=Default Blueprint
		defaultBlueprint?: close({
			// +usage=The TenantBlueprint's name
			name: =~"^[a-z0-9]([-a-z0-9.]*[a-z0-9])?$"
			// +usage=The namespace it lives in, vela-system when left out
			namespace?: string
			// +usage=Stay at one published version, such as standard-team-v1.2.0. Left out, Tenants take each new version as it is published
			// +ui:label=Version
			revision?: string
		})
	})
}
