parameter: {
	// +usage=The image to run, with its tag
	// +ui:label=Image
	// +ui:placeholder=registry.example.com/shop:1.4.0
	image: =~"^\\S+$"
	// +usage=The port it listens on
	// +ui:label=Port
	port: *8080 | int & >0 & <65536
	// +usage=A path that answers with a 2xx or 3xx once the service can take requests, such as /healthz. Without one, a copy counts as ready as soon as its port opens
	// +ui:label=Health Path
	// +ui:placeholder=/healthz
	healthPath?: =~"^/"
	// +usage=How many copies to run. Autoscaling, where it is set, never goes below this
	// +ui:label=Copies
	copies: *1 | int & >0
	// +usage=Run more copies as they get busy. Needs metrics-server on the cluster
	// +ui:label=Autoscaling
	autoscaling?: {
		// +usage=The most copies to run
		// +ui:label=Most Copies
		most: *5 | int & >0
		// +usage=How busy each copy may get before another is added, as a percentage of its CPU
		// +ui:label=CPU Target (%)
		cpuPercent: *70 | int & >0 & <=100
	}
	// +usage=An address outside the cluster, through its ingress controller
	// +ui:label=Public Address
	address?: {
		// +usage=The host name, which must already point at the ingress controller
		// +ui:label=Host
		// +ui:placeholder=shop.example.com
		host: =~"^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$"
		// +usage=The ingress class that serves it
		// +ui:label=Ingress Class
		class: *"nginx" | string
		// +usage=A TLS Secret in the same namespace, to serve it over HTTPS
		// +ui:label=TLS Secret
		tlsSecret?: string
	}
	// +usage=Environment variables the image reads. Never put a password here: use Environment From Secrets
	// +ui:label=Environment
	env?: [...{
		// +usage=The environment variable
		// +ui:label=Name
		name: =~"^[A-Za-z_][A-Za-z0-9_]*$"
		// +usage=Its value
		// +ui:label=Value
		value: string
	}]
	// +usage=Environment variables read from a Secret, such as the address and password of a database
	// +ui:label=Environment From Secrets
	secretEnv?: [...{
		// +usage=The environment variable
		// +ui:label=Name
		name: =~"^[A-Za-z_][A-Za-z0-9_]*$"
		// +usage=The Secret, in the same namespace: a Config, or one that another application makes
		// +ui:label=Secret
		// +ui:type=SecretSelect
		secret: =~"^[a-z0-9]([-a-z0-9.]*[a-z0-9])?$"
		// +usage=The key in it
		// +ui:label=Key
		key: string
	}]
	// +usage=CPU for each copy, in cores (0.5) or millicores (500m)
	// +ui:label=CPU
	// +ui:type=CPU
	// +ui:advanced
	cpu: *"250m" | =~"^[0-9]+(\\.[0-9]+)?m?$"
	// +usage=Memory for each copy. A copy that goes over it is restarted
	// +ui:label=Memory
	// +ui:type=Memory
	// +ui:advanced
	memory: *"256Mi" | =~"^[0-9]+(\\.[0-9]+)?([KMGTPE]i|[kMGTPE])?$"
}
