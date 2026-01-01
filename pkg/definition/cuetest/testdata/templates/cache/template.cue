parameter: {
	memory: *"1Gi" | "2Gi"
	owner:  string
	public: *false | bool
}
output: {
	components: [{
		name: context.install.name
		type: "redis-cluster"
		properties: {
			memory: parameter.memory
			owner:  parameter.owner
			copies: 3
			if context.tenant.attributes.tier != _|_ {tier: context.tenant.attributes.tier}
		}
		if parameter.public {traits: [{type: "expose"}]}
	}]
	policies: [{name: "keep", type: "garbage-collect", properties: keepLegacyResource: true}]
	workflow: steps: [{name: "check", type: "suspend"}]
}
