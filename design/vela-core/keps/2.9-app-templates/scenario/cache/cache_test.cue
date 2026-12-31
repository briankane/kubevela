import "vela/test"

"its defaults": test.#TemplateRender & {
	expect: components: test: properties: memory: "64Mi"
}

"more memory": test.#TemplateRender & {
	context: install: name: "sessions"
	parameter: memory: "256Mi"
	expect: components: sessions: {type: "cache-server", properties: memory: "256Mi"}
}

"a size that is not offered": test.#TemplateRender & {
	parameter: memory: "3Gi"
	expect: error: =~"parameter.memory"
}
