"default": {
	type: "component"
	attributes: workload: type: "autodetects.core.oam.dev"
	description: "A component named default."
}
template: {
	output: {
		apiVersion: "v1"
		kind:       "ConfigMap"
		metadata: name: context.name
		data: {
			class:   parameter.class
			"type":  parameter.type
			fn:      parameter.fn
			match:   parameter.match
			object:  parameter.object
			"in":    parameter.in
			is:      parameter.is
			self:    parameter.self
			val:     parameter.val
			"let":   parameter.let
			None:    parameter.None
			"true":  "\(parameter.true)"
			"max-replicas": "\(parameter["max-replicas"])"
		}
	}
	parameter: {
		class:   *"c" | string
		"type":  *"t" | string
		fn:      *"f" | string
		match:   *"m" | string
		object:  *"o" | string
		"in":    *"i" | string
		is:      *"is" | string
		self:    *"s" | string
		val:     *"v" | string
		"let":   *"l" | string
		None:    *"n" | string
		"true":  *true | bool
		"max-replicas": *3 | int
	}
}
