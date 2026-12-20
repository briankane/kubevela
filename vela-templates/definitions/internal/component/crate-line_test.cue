import "vela/test"

_def: {apiVersion: "definition.oam.dev/v2alpha1", kind: "Definition", metadata: name: "acme-web-v2-web-service"}

"an enabled line installs its definitions": test.#ComponentRender & {
	definition: "crate-line"
	parameter: {crate: "acme-web", apiVersion: "v2", enabled: true, objects: [_def]}
	expect: {
		output: {kind: "ConfigMap", metadata: name: "crate-acme-web-v2-line", data: {enabled: "true", deprecated: "false"}}
		outputs: "object-0": {metadata: name: "acme-web-v2-web-service"}
	}
}

"a line with no condition is enabled": test.#ComponentRender & {
	definition: "crate-line"
	parameter: {crate: "acme-web", apiVersion: "v1", objects: [_def]}
	expect: output: data: enabled: "true"
}

"a disabled line that was never installed installs nothing": test.#ComponentRender & {
	definition: "crate-line"
	parameter: {crate: "acme-web", apiVersion: "v2", enabled: false, objects: [_def]}
	expect: {
		output: data: {enabled: "false", deprecated: "false"}
		outputs: {} @exact()
	}
}

"a line whose condition stops holding keeps its definitions, deprecated": test.#ComponentRender & {
	definition: "crate-line"
	parameter: {crate: "acme-web", apiVersion: "v2", enabled: false, installed: true, objects: [_def]}
	expect: {
		output: data: deprecated: "true"
		outputs: "object-0": metadata: annotations: "definition.oam.dev/deprecated": "the crate's condition for API line v2 no longer holds"
	}
}
