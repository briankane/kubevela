import (
	"vela/operation"
)

"dispatch-operations": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Operations"
	}
	labels: {
		"scope.oam.dev/operation": "true"
	}
	description: "Start an Operation for each component selected, and wait for them. In an OperationTemplate only."
}
template: {
	dispatch: operation.#Dispatch & {
		$params: parameter
	}

	parameter: {
		// +usage=Which of the Application's components to act on, by all that is given
		selector: {
			// +usage=The type of the components, such as postgres. One with no version is any version of it
			componentType?: string
			// +usage=Labels that the component's main object has
			matchLabels?: [string]: string
		}
		// +usage=The OperationTemplate each component gets, of scope Component: its name, or <crate>/<line>/<name> for one a crate ships. It has to be written here, not come from an input
		template: string
		// +usage=The cluster to act on. If left out, the one this workflow runs in, or in the removal of an Application each one it is in
		cluster?: string
		// +usage=Parameters for the OperationTemplate
		parameters?: {...}
		// +usage=Names of this Operation's own parameters to pass on with their values
		inheritParameters?: [...string]
		// +usage=What happens when some fail: continue succeeds if any did, failFast stops the others and fails, and threshold succeeds if at least so many did, 0 being whatever they do. It is continue if left out, but each must succeed in the removal of an Application. One not over at the step's timeout is ended, and has failed
		onChildFailure?: "continue" | "failFast" | close({threshold: int & >=0})
		// +usage=What happens when no component is selected
		onMissing: *"Skip" | "Fail"
		// +usage=How long each Operation is kept once over. As this one, if left out
		retention?: {
			ttlSecondsAfterFinished?: int & >=0
			onFailure?:               "Retain" | "Delete"
		}
	}
}
