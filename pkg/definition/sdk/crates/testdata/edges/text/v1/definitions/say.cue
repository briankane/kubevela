"say": {
	type: "component"
	attributes: workload: type: "autodetects.core.oam.dev"
	description: "Says \"hello\" in üñíçødé, with a\nsecond line and a \\backslash."
	labels: "custom.definition.oam.dev/emoji": "rocket"
}
template: {
	output: {
		apiVersion: "v1"
		kind:       "ConfigMap"
		metadata: name: context.name
		data: {
			greeting: parameter.greeting
			"with-dash": "\(parameter.greeting)-x"
			raw: #"no \(interpolation) here"#
		}
	}
	parameter: {
		// A greeting, in "quotes" and üñíçødé, or none at all. Then call(it) or not(it).
		greeting: *"héllo \"world\"\n\tand a tab" | string
	}
}
