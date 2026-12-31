import "vela/test"

"a cache by default": test.#TemplateRender & {
	context: install: name: "shop-cache"
	expect: components: "shop-cache": {
		type: "valkey/v1alpha1/cluster"
		properties: {
			mode:        "standalone"
			persistence: "none"
			config:      "maxmemory 192mb\nmaxmemory-policy allkeys-lru"
			resources: limits: memory: "256Mi"
		}
	}
}

"a store keeps its data": test.#TemplateRender & {
	context: install: name: "sessions"
	parameter: {use: "store", memory: 1024, disk: "4Gi"}
	expect: components: sessions: properties: {
		persistence: "rdb+aof"
		keepVolumes: true
		storage: size: "4Gi"
		config: "maxmemory 768mb\nmaxmemory-policy noeviction"
	}
}

"a store whose data goes with it": test.#TemplateRender & {
	context: install: name: "sessions"
	parameter: {use: "store", whenUninstalled: "delete", storageClass: "fast"}
	expect: components: sessions: properties: {
		keepVolumes: false
		storage: {size: "2Gi", class: "fast"}
	}
}

"shared with another namespace": test.#TemplateRender & {
	context: install: name: "shop-cache"
	parameter: shareWith: ["reports"]
	expect: components: "shop-cache": properties: shareWith: ["reports"]
}

"too little memory": test.#TemplateRender & {
	parameter: memory: 16
	expect: error:     =~"parameter.memory"
}
