import "vela/test"

"its defaults": test.#TemplateRender & {
	parameter: owner: "me"
	expect: {
		components: test: {type: "redis-cluster", properties: {memory: "1Gi", copies: 3, tier?: _|_}}
		policies: keep: type: "garbage-collect"
		workflow: steps: [{type: "suspend"}]
	}
}

"for a Tenant, by name": test.#TemplateRender & {
	context: {install: name: "sessions", tenant: attributes: tier: "gold"}
	parameter: {owner: "me", public: true}
	expect: components: sessions: {properties: tier: "gold", traits: [{type: "expose"}]}
}

"needs an owner": test.#TemplateRender & {
	expect: error: =~"parameter.owner"
}
