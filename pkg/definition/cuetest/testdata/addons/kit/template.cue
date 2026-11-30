package main

output: {
	apiVersion: "core.oam.dev/v1beta1"
	kind:       "Application"
	spec: {
		components: []
		// A migration runs only on an upgrade from 0.x; the outer guard keeps
		// a fresh install, which has no previousVersion, from reading .major.
		if context.addon.previousVersion != _|_ {
			if context.addon.previousVersion.major < 1 {
				workflow: steps: [{
					name: "migrate-from-0"
					type: "apply-object"
					properties: value: {
						apiVersion: "v1"
						kind:       "ConfigMap"
						metadata: {name: "kit-migrated", namespace: context.addon.namespace}
						data: from: context.addon.previousVersion.semver
					}
				}]
			}
		}
	}
}
