// What the Platform's people hold on joined clusters. Only the Config called
// cluster-access in the system definition namespace is read. vela-core reads
// its properties; the template renders nothing.
metadata: {
	name:        "cluster-access"
	alias:       "Cluster Access"
	description: "What the Platform's people hold on joined clusters. Only the Config named cluster-access is read, and only hub admins write it."
	scope:       "namespace"
	sensitive:   false
}

template: {
	// Closed, so a misspelt setting is refused rather than passed over.
	parameter: close({
		rules?: [...close({
			// +usage=Names the rule, and what it writes on each cluster
			name: =~"^[a-z0-9]([-a-z0-9]*[a-z0-9])?$"
			// +usage=People and groups who hold the role always
			subjects?: [...close({
				kind: "User" | "Group"
				name: =~"."
			})]
			// +usage=Hub roles that hold it for as long as somebody is in one
			accessRoles?: [...=~"."]
			// +usage=A ClusterRole on the hub, such as view or cluster-admin
			role: =~"."
			// +usage=The clusters it covers, by name; every joined cluster when neither this nor clusterLabels is set, and none when it is an empty list
			clusters?: [...=~"."]
			// +usage=Or the labels a cluster carries, all of them
			clusterLabels?: [string]: string
		})]
	})
}
