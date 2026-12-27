import (
	"list"
	"strings"
	"vela/definition"
	"vela/builtin"
	"vela/multicluster"
	"vela/oam"
)

// A step delivering the Application's own components.
let DeliveryStep = definition.#WorkflowStep & {
	category: "Application Delivery"
	scope:    "Application"
}

"apply-component": DeliveryStep & {
	idempotent: true
	description: "Apply a specific component and its corresponding traits in application"
	params: {
		component: {type: string, required: true, description: "Specify the component name to apply"}
		environment: {type: string, description: "The project's environment to use, in place of a namespace"}
		cluster: {type: string, default: "", description: "Specify the cluster"}
		namespace: {type: string, default: "", description: "Specify the namespace"}
	}
}

"deploy": DeliveryStep & {
	idempotent: true
	description: "A powerful and unified deploy step for components multi-cluster delivery with policies."
	params: {
		auto: {type: bool, default: true, description: "If set to false, the workflow will suspend automatically before this step, default to be true."}
		policies: {type: [...string], default: [], description: "Declare the policies that used for this deployment. If not specified, the components will be deployed to the hub cluster."}
		parallelism: {type: int, default: 5, description: "Maximum number of concurrent delivered components."}
		ignoreTerraformComponent: {type: bool, default: true, description: "If set false, this step will apply the components with the terraform workload."}
	}
	run: {
		if params.auto.value == false {
			suspend: builtin.#Suspend & {$params: message: "Waiting approval to the deploy step \"\(context.stepName)\""}
		}
		deploy: multicluster.#Deploy & {
			$params: {
				policies:                 params.policies.value
				parallelism:              params.parallelism.value
				ignoreTerraformComponent: params.ignoreTerraformComponent.value
			}
		}
	}
}

"deploy-components": DeliveryStep & {
	idempotent: true
	description: "Deploy each component to the cluster(s) resolved from its own topology policies. Applies are executed sequentially, one at a time -- unlike \"deploy\", there is no parallelism setting to configure."
	params: components: {
		type: [...{
			// +usage=the name of the component in the application to apply
			name: string
			// +usage=names of topology policies (declared at the Application level) used to resolve this component's target cluster(s)
			policies: [...string]
		}]
		required:    true
		description: "Per-component mapping of which topology policies determine its target cluster(s)"
	}
	run: {
		components: oam.#LoadComponets

		// Iterating (not an indexed lookup) avoids evaluating before "components" resolves.
		_loadedNames: [for name, _ in components.$returns.value {name}]

		_missingComponents: [for entry in params.components.value if !list.Contains(_loadedNames, entry.name) {entry.name}]

		if len(_missingComponents) > 0 {
			validateComponents: builtin.#Fail & {
				$params: message: "component(s) not found in application: \(strings.Join(_missingComponents, ", "))"
			}
		}

		// Gated so nothing is applied unless every component name is valid.
		if len(_missingComponents) == 0 {
			deploy: {
				// "comp", not "value": "value" would shadow the $params.value field below.
				for name, comp in components.$returns.value {
					for entry in params.components.value if entry.name == name {
						"\(name)": {
							placements: multicluster.#GetPlacementsFromTopologyPolicies & {
								$params: policies: entry.policies
							}
							apply: {
								for p in placements.$returns.placements {
									"\(p.cluster)-\(p.namespace)": oam.#ApplyComponent & {
										$params: {
											value:     comp
											cluster:   p.cluster
											namespace: p.namespace
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
