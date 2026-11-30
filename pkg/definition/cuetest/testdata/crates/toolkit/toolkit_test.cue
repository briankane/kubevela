import "vela/test"

"both lines install by default, stamped": test.#CrateRender & {
	crate: "."
	expect: {
		lines: {v1: true, v2: true}
		definitions: {
			TraitDefinition: {
				"toolkit-v1-gadget": {
					metadata: {
						namespace: "vela-system"
						labels: {
							"definition.oam.dev/crate":             "toolkit"
							"definition.oam.dev/crate-api-version": "v1"
							"definition.oam.dev/name":              "gadget"
						}
						annotations: "definition.oam.dev/crate-full-name": "toolkit-v1-gadget"
					}
					spec: {crate: "toolkit", apiVersion: "v1"}
				}
				"toolkit-v2-gadget": spec: {crate: "toolkit", apiVersion: "v2"}
			}
			WorkflowStepDefinition: "toolkit-v2-announce": spec: apiVersion: "v2"
		}
		application: metadata: name: "crate-toolkit"
	}
}

"a source is keyed by its installed name": test.#CrateRender & {
	crate: "."
	expect: definitions: SourceDefinition: "toolkit-v2-catalog": {
		metadata: annotations: "definition.oam.dev/cache-key-rules": =~"."
		spec: schematic: cue: template: =~#"key: "toolkit-v2-catalog-"#
	}
}

"the settings go to the runtime clusters": test.#CrateRender & {
	crate: "."
	expect: objects: ConfigMap: "toolkit-settings": {
		placement: "runtime"
		line:      "v2"
		object: data: tier: "standard"
	}
}

"a parameter leaves line v1 out": test.#CrateRender & {
	crate: "."
	parameter: legacy: false
	expect: {
		lines: {v1: false, v2: true}
		definitions: TraitDefinition: "toolkit-v1-gadget"?: _|_
	}
}

"a parameter of the wrong type is refused": test.#CrateRender & {
	crate: "."
	parameter: legacy: "yes"
	expect: error: =~"crate toolkit parameters"
}

"facts: an older cluster leaves line v2 out, with its objects": test.#CrateRender & {
	crate: "."
	facts: {vela: "v1.12.0", kubernetes: "v1.29.3", featureGates: EnableCrateComponent: true}
	expect: {
		lines: {v1: true, v2: false}
		objects: ConfigMap?: _|_
	}
}

"facts: a cluster below the crate's floor is refused": test.#CrateRender & {
	crate: "."
	facts: {vela: "v1.12.0", kubernetes: "v1.27.1", featureGates: EnableCrateComponent: true}
	expect: error: "crate system requirements not met: crate toolkit needs Kubernetes >=1.28.0; the cluster is v1.27.1"
}

"facts: line v2's feature gate is checked when it installs": test.#CrateRender & {
	crate: "."
	facts: {vela: "v1.12.0", kubernetes: "v1.31.0", featureGates: EnableCrateComponent: false}
	expect: error: =~"line v2 of crate toolkit needs the feature gate EnableCrateComponent, which is off"
}

"facts: a line that does not install is not checked": test.#CrateRender & {
	crate: "."
	parameter: next: false
	facts: {vela: "v1.12.0", kubernetes: "v1.31.0", featureGates: EnableCrateComponent: false}
	expect: lines: {v1: true, v2: false}
}

"the installer can switch a line off": test.#CrateRender & {
	crate: "."
	lines: v1: false
	expect: lines: {v1: false, v2: true}
}

"a deprecated line stays, marked": test.#CrateRender & {
	crate: "."
	lines: v1: false
	deprecatedLines: v1: "toolkit-addon@1.0.0"
	expect: {
		lines: v1: true
		definitions: TraitDefinition: "toolkit-v1-gadget": metadata: {
			labels: "definition.oam.dev/deprecated": "true"
			annotations: "addons.oam.dev/deprecated-by": "toolkit-addon@1.0.0"
		}
	}
}

"a deprecated definition stays, marked": test.#CrateRender & {
	crate: "."
	deprecatedDefinitions: "v2/announce": "toolkit-addon@1.1.0"
	expect: definitions: {
		WorkflowStepDefinition: "toolkit-v2-announce": metadata: annotations: "addons.oam.dev/deprecated-by": "toolkit-addon@1.1.0"
		TraitDefinition: "toolkit-v2-gadget": metadata: labels: "definition.oam.dev/deprecated"?: _|_
	}
}

"a line the crate does not have is refused": test.#CrateRender & {
	crate: "."
	lines: v3: true
	expect: error: =~"crate toolkit has no line v3"
}
