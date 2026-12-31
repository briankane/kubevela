_name: context.install.name

_ready: {
	if parameter.healthPath != _|_ {httpGet: {path: parameter.healthPath, port: parameter.port}}
	if parameter.healthPath == _|_ {tcpSocket: port: parameter.port}
}

_env: [
	if parameter.env != _|_ for e in parameter.env {name: e.name, value: e.value},
	if parameter.secretEnv != _|_ for e in parameter.secretEnv {
		name: e.name
		valueFrom: secretKeyRef: {name: e.secret, key: e.key}
	},
]

output: components: [{
	name: _name
	type: "webservice"
	properties: {
		image: parameter.image
		ports: [{port: parameter.port, expose: true}]
		cpu:            parameter.cpu
		memory:         parameter.memory
		readinessProbe: _ready
		// Only that it still takes connections: restarting a copy over a slow dependency makes an outage worse.
		livenessProbe: {tcpSocket: port: parameter.port, initialDelaySeconds: 30}
		if len(_env) > 0 {env: _env}
	}
	traits: [
		if parameter.autoscaling == _|_ {
			type: "scaler"
			properties: replicas: parameter.copies
		},
		if parameter.autoscaling != _|_ {
			type: "hpa"
			properties: {
				min: parameter.copies
				max: parameter.autoscaling.most & >=parameter.copies
				cpu: {type: "Utilization", value: parameter.autoscaling.cpuPercent}
			}
		},
		if parameter.address != _|_ {
			type: "gateway"
			properties: {
				domain: parameter.address.host
				http: "/": parameter.port
				class:       parameter.address.class
				classInSpec: true
				pathType:    "Prefix"
				// The one the component makes: without this the trait makes a second of the same name.
				existingServiceName: _name
				if parameter.address.tlsSecret != _|_ {secretName: parameter.address.tlsSecret}
			}
		},
	]
}]
