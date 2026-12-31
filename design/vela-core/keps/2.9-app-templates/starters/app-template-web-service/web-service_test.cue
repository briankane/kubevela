import "vela/test"

"an image is all it needs": test.#TemplateRender & {
	context: install: name: "shop"
	parameter: image: "example/shop:1.0"
	expect: components: shop: {
		type: "webservice"
		properties: {
			image: "example/shop:1.0"
			ports: [{port: 8080, expose: true}]
			readinessProbe: tcpSocket: port: 8080
		}
		traits: [{type: "scaler", properties: replicas: 1}]
	}
}

"no image": test.#TemplateRender & {
	expect: error: =~"image"
}

"a health path": test.#TemplateRender & {
	context: install: name: "shop"
	parameter: {image: "example/shop:1.0", port: 3000, healthPath: "/healthz"}
	expect: components: shop: properties: {
		readinessProbe: httpGet: {path: "/healthz", port: 3000}
		livenessProbe: tcpSocket: port: 3000
	}
}

"autoscaling takes the place of a fixed number": test.#TemplateRender & {
	context: install: name: "shop"
	parameter: {image: "example/shop:1.0", copies: 2, autoscaling: most: 8}
	expect: components: shop: traits: [{type: "hpa", properties: {min: 2, max: 8, cpu: value: 70}}]
}

"a public address over HTTPS": test.#TemplateRender & {
	context: install: name: "shop"
	parameter: {image: "example/shop:1.0", address: {host: "shop.example.com", tlsSecret: "shop-tls"}}
	expect: components: shop: traits: [
		{type: "scaler"},
		{type: "gateway", properties: {
			domain: "shop.example.com"
			http: "/": 8080
			existingServiceName: "shop"
			secretName:          "shop-tls"
		}},
	]
}

"settings, plain and from a Secret": test.#TemplateRender & {
	context: install: name: "shop"
	parameter: {
		image: "example/shop:1.0"
		env: [{name: "LOG_LEVEL", value: "debug"}]
		secretEnv: [{name: "DATABASE_URL", secret: "shop-db-app", key: "uri"}]
	}
	expect: components: shop: properties: env: [
		{name: "LOG_LEVEL", value: "debug"},
		{name: "DATABASE_URL", valueFrom: secretKeyRef: {name: "shop-db-app", key: "uri"}},
	]
}

"a host that is a URL": test.#TemplateRender & {
	parameter: {image: "example/shop:1.0", address: host: "https://shop.example.com"}
	expect: error: =~"address.host"
}

"fewer copies at most than at least": test.#TemplateRender & {
	parameter: {image: "example/shop:1.0", copies: 8, autoscaling: most: 5}
	expect: error: =~"out of bound >=8"
}
