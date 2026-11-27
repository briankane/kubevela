"crate-line": {
	type: "component"
	annotations: {}
	labels: {}
	description: "Installs a crate API line's definitions while its condition holds, and keeps them, deprecated, once it stops holding."
	attributes: {
		workload: type:       "autodetects.core.oam.dev"
		status: healthPolicy: "isHealth: true"
	}
}

template: {
	// A line whose condition stops holding keeps its definitions, so
	// Applications using them keep working; they are only marked.
	_deprecated: !parameter.enabled && parameter.installed
	_keep:       parameter.enabled || parameter.installed

	output: {
		apiVersion: "v1"
		kind:       "ConfigMap"
		metadata: name: "crate-\(parameter.crate)-\(parameter.apiVersion)-line"
		data: {
			enabled:    "\(parameter.enabled)"
			deprecated: "\(_deprecated)"
		}
	}

	outputs: {
		if _keep {
			for i, o in parameter.objects {
				"object-\(i)": o
				if _deprecated {
					"object-\(i)": metadata: annotations: "definition.oam.dev/deprecated": "the crate's condition for API line \(parameter.apiVersion) no longer holds"
				}
			}
		}
	}

	parameter: {
		// +usage=The crate the line belongs to
		crate: string
		// +usage=The API line
		apiVersion: string
		// +usage=Whether the line's condition holds; a line with none is enabled
		enabled: *true | bool
		// +usage=Whether the line's definitions are already installed
		installed: *false | bool
		// +usage=The line's definitions
		objects: [...{...}]
	}
}
