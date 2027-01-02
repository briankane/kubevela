// The usernames that belong to one person, so that nobody approves under one
// what they asked for under another. Only the Config called identity-links in
// the system definition namespace is read. vela-core reads its properties; the
// template renders nothing.
metadata: {
	name:        "identity-links"
	alias:       "Identity Links"
	description: "The usernames that belong to one person. Only the Config named identity-links is read, and only hub admins write it."
	scope:       "namespace"
	sensitive:   false
}

template: {
	// Closed, so a misspelt setting is refused rather than passed over.
	parameter: close({
		// +usage=One entry for each person with more than one username. A link gives nobody any access
		people?: [...close({
			// +usage=Every username the hub knows them by: from their kubeconfig, and from VelaUX. A name goes in one entry only
			names: [...=~"^[^\\s](.*[^\\s])?$"]
		})]
	})
}
