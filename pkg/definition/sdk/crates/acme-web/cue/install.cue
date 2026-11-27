import "vela/definition"

// install is what an install of acme-web sets: the settings its workloads read.
install: definition.#Component & {
	description: "The settings every acme-web workload reads."
	params: {
		team: {type: string, default: "platform", description: "The team that owns the platform"}
		tier: {type: string, default: "standard", description: "The service tier"}
	}
	workload: {
		type: "autodetects.core.oam.dev"
		resource: {
			apiVersion: "v1"
			kind:       "ConfigMap"
			metadata: name: "acme-web-settings"
			data: {
				team: params.team.value
				tier: params.tier.value
			}
		}
	}
}
