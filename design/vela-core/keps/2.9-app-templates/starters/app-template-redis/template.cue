_store: parameter.use == "store"

output: components: [{
	name: context.install.name
	type: "valkey/v1alpha1/cluster"
	properties: {
		mode:   "standalone"
		config: """
			maxmemory \(div(parameter.memory*3, 4))mb
			maxmemory-policy \([if _store {"noeviction"}, "allkeys-lru"][0])
			"""
		resources: {
			requests: {cpu: "100m", memory: "\(parameter.memory)Mi"}
			limits: memory: "\(parameter.memory)Mi"
		}
		if !_store {persistence: "none"}
		if _store {
			persistence: "rdb+aof"
			keepVolumes: parameter.whenUninstalled == "keep"
			storage: {
				size: parameter.disk
				if parameter.storageClass != _|_ {class: parameter.storageClass}
			}
		}
		if parameter.shareWith != _|_ {shareWith: parameter.shareWith}
	}
}]
