package prometheus

// #Query runs an instant PromQL query against the Prometheus a Config in
// vela-system names by its url property. The Config is read with the access
// rules of any Config read, for the Application the call is made for.
#Query: {
	#do:       "query"
	#provider: "prometheus"
	$params: {
		// +usage=A Config in vela-system whose url property is the Prometheus
		config: string
		// +usage=The PromQL query
		query: string
	}
	$returns?: {
		// +usage=scalar or vector
		resultType: string
		// +usage=The first sample's value, as Prometheus writes it; empty with no samples
		value: string
		// +usage=How many samples the result has
		samples: int
	}
}
