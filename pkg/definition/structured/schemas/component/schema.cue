#Definition: {
	#Common
	podDisruptive?: bool
	workload: {
		definition?: {apiVersion: string, kind: string}
		type?:    string
		resource: #Resource
	}
}
