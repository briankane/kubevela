import (
	"vela/definition"
	"vela/op"
)

// The env-binding policy and env a cloud resource is delivered through.
#EnvBindingParams: definition.#Params & {
	policy: {type: string, default: "", description: "Declare the name of the env-binding policy, if empty, the first env-binding policy will be used"}
	env: {type: string, required: true, description: "Declare the name of the env in policy"}
}

// The Application the step runs in.
#ThisApp: {
	namespace: context.namespace
	name:      context.name
	...
}

let CloudResourceStep = definition.#WorkflowStep & {
	category: "Application Delivery"
	scope:    "Application"
	params:   #EnvBindingParams
}

"deploy-cloud-resource": CloudResourceStep & {
	idempotent: true
	description: "Deploy cloud resource and deliver secret to multi clusters."
	// Declared here so run can read it: a reference resolves lexically.
	params: #EnvBindingParams
	run: app: op.#DeployCloudResource & #ThisApp & {
		env:    params.env.value
		policy: params.policy.value
	}
}

"share-cloud-resource": CloudResourceStep & {
	idempotent: true
	description: "Sync secrets created by terraform component to runtime clusters so that runtime clusters can share the created cloud resource."
	params: placements: {
		type: [...{
			namespace?: string
			cluster?:   string
		}]
		required:    true
		description: "Declare the location to bind"
	}
	run: app: op.#ShareCloudResource & #ThisApp & {
		env:        params.env.value
		policy:     params.policy.value
		placements: params.placements.value
	}
}
