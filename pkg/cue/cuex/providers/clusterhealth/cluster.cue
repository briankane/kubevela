package cluster

// #Health is each cluster's health as vela-core's cluster metrics manager
// last probed it, every --cluster-metrics-interval. It probes only with
// --enable-cluster-metrics; until then probing is false.
#Health: {
	#do:       "health"
	#provider: "cluster"
	$params: {}
	$returns?: {
		// +usage=Whether vela-core is probing the clusters
		probing: bool
		clusters: [...{
			// +usage=The cluster's name
			name: string
			// +usage=Whether it answered the latest probe
			healthy: bool
			// +usage=When it last turned healthy or unhealthy, RFC 3339
			since: string
			// +usage=How many seconds it has been so
			seconds: int
			// +usage=The cluster's labels
			labels: [string]: string
		}]
	}
}
