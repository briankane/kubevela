import "vela/definition"

// #RuleSelector picks the resources a rule of the resource policies applies to.
#RuleSelector: {
	// +usage=Select resources by component names
	componentNames?: [...string]
	// +usage=Select resources by component types
	componentTypes?: [...string]
	// +usage=Select resources by oamTypes (COMPONENT or TRAIT)
	oamTypes?: [...string]
	// +usage=Select resources by trait types
	traitTypes?: [...string]
	// +usage=Select resources by resource types (like Deployment)
	resourceTypes?: [...string]
	// +usage=Select resources by their names
	resourceNames?: [...string]
}

// #SelectorRule is a rule that is only its selector.
#SelectorRule: {
	// +usage=Specify how to select the targets of the rule
	selector: #RuleSelector
}

// SelectorRules is a policy whose rules are only selectors.
let SelectorRules = definition.#Policy & {
	params: rules: type: [...#SelectorRule]
}

"read-only": SelectorRules & {
	description: "Configure the resources to be read-only in the application (no update / state-keep)."
	params: rules: description: "Specify the list of rules to control read only strategy at resource level.\nThe selected resource will be read-only to the current application. If the target resource does\nnot exist, error will be raised."
}

"shared-resource": SelectorRules & {
	description: "Configure the resources to be sharable across applications."
	params: rules: description: "Specify the list of rules to control shared-resource strategy at resource level.\nThe selected resource will be sharable across applications. (That means multiple applications\ncan all read it without conflict, but only the first one can write it)"
}

"take-over": SelectorRules & {
	description: "Configure the resources to be able to take over when it belongs to no application."
	params: rules: description: "Specify the list of rules to control take over strategy at resource level.\nThe selected resource will be able to be taken over by the current application when the resource belongs to no\none."
}

"resource-update": definition.#Policy & {
	description: "Configure the update strategy for selected resources."
	params: rules: {
		description: "Specify the list of rules to control resource update strategy at resource level."
		type: [...{
			// +usage=Specify how to select the targets of the rule
			selector: #RuleSelector
			// +usage=The update strategy for the target resources
			strategy: {
				// +usage=Specify the op for updating target resources
				op: *"patch" | "replace"
				// +usage=Specify which fields would trigger recreation when updated
				recreateFields?: [...string]
			}
		}]
	}
}

"garbage-collect": definition.#Policy & {
	description: "Configure the garbage collect behaviour for the application."
	params: {
		applicationRevisionLimit: {type: int, description: "If set, it will override the default revision limit number and customize this number for the current application"}
		keepLegacyResource: {type: bool, default: false, description: "If is set, outdated versioned resourcetracker will not be recycled automatically, outdated resources will be kept until resourcetracker be deleted manually"}
		continueOnFailure: {type: bool, default: false, description: "If is set, continue to execute gc when the workflow fails, by default gc will be executed only after the workflow succeeds"}
		rules: {
			description: "Specify the list of rules to control gc strategy at resource level, if one resource is controlled by multiple rules, first rule will be used"
			type: [...{
				// +usage=Specify how to select the targets of the rule
				selector: #RuleSelector
				// +usage=Specify the strategy for target resource to recycle
				strategy: *"onAppUpdate" | "onAppDelete" | "never"
				// +usage=Specify the deletion propagation strategy for target resource to delete
				propagation?: "orphan" | "cascading"
			}]
		}
	}
}

"apply-once": definition.#Policy & {
	description: "Allow configuration drift for applied resources, delivery the resource without continuously reconciliation."
	params: {
		enable: {type: bool, default: false, description: "Whether to enable apply-once for the whole application"}
		rules: {
			description: "Specify the rules for configuring apply-once policy in resource level"
			type: [...{
				// +usage=Specify how to select the targets of the rule
				selector?: #RuleSelector
				// +usage=Specify the strategy for configuring the resource level configuration drift behaviour
				strategy: {
					// +usage=When the strategy takes effect,e.g. onUpdate、onStateKeep
					affect?: string
					// +usage=Specify the path of the resource that allow configuration drift
					path: [...string]
				}
			}]
		}
	}
}
