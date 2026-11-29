"sized": {
	type: "component"
	attributes: workload: type: "autodetects.core.oam.dev"
	description: "Defaults past what a float holds."
}
template: {
	output: {
		apiVersion: "v1"
		kind:       "ConfigMap"
		metadata: name: context.name
		data: {
			big:  "\(parameter.big)"
			neg:  "\(parameter.neg)"
			frac: "\(parameter.frac)"
		}
	}
	parameter: {
		big:  *9007199254740993 | int
		neg:  *-7 | int
		frac: *0.25 | float
		min:  int & >=-9223372036854775808
	}
}
