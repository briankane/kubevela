import "vela/test"

"one server by default": test.#TemplateRender & {
	context: install: name: "shop-db"
	expect: components: "shop-db": {
		type: "cloudnative-pg/v1alpha1/cluster"
		properties: {
			instances:       1
			postgresVersion: 18
			storage: size: "10Gi"
			resources: limits: memory: "512Mi"
			parameters: shared_buffers: "128MB"
			bootstrap: initdb: {database: "app", owner: "app"}
		}
	}
}

"three servers for production": test.#TemplateRender & {
	context: install: name: "shop-db"
	parameter: {servers: 3, version: 17, disk: "50Gi", memory: 4096, storageClass: "fast"}
	expect: components: "shop-db": properties: {
		instances:       3
		postgresVersion: 17
		storage: {size: "50Gi", class: "fast"}
		parameters: shared_buffers: "1024MB"
	}
}

"a database and user of its own": test.#TemplateRender & {
	context: install: name: "shop-db"
	parameter: {database: "orders", owner: "shop"}
	expect: components: "shop-db": properties: bootstrap: initdb: {database: "orders", owner: "shop"}
}

"two servers": test.#TemplateRender & {
	parameter: servers: 2
	expect: error:      =~"parameter.servers"
}

"a database name that needs quoting": test.#TemplateRender & {
	parameter: database: "my-shop"
	expect: error:       =~"parameter.database"
}
