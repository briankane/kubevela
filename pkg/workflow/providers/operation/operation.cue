// operation.cue
// Starts an Operation for each component it selects, and waits for them. In a step of an Operation only.
#Dispatch: {
	#provider: "operation"
	#do:       "dispatch"

	$params: {
		// Which components, by all that is given.
		selector: {
			componentType?: string
			matchLabels?: [string]: string
		}
		// The OperationTemplate each child runs, which the template of this Operation must name in a step.
		template: string
		// The cluster the children act on. The step's own, if left out.
		cluster?: string
		parameters?: {...}
		inheritParameters?: [...string]
		onChildFailure?: "continue" | "failFast" | {threshold: int & >=0}
		onMissing?:      "Fail" | "Skip"
		retention?: {...}
	}

	$returns?: {
		succeeded: int
		failed:    int
		children: [...{
			name:      string
			step:      string
			template:  string
			component: string
			cluster:   string
			phase?:    string
			message?:  string
		}]
	}
}

// Suspends, resumes, restarts, terminates or rolls back the workflow of the Application this Operation runs against. In a
// step of an Operation only. A rollback and a restart from one step need more than the Application's status: KubeVela does
// them itself for a template in the system namespace, and for any other they are done as whoever its steps run as.
#ControlWorkflow: {
	#provider: "operation"
	#do:       "control"

	$params: {
		action: "suspend" | "resume" | "restart" | "terminate" | "rollback"
		// The step to suspend, resume or restart from. The whole workflow, and for the first two its rollouts, if left out or empty.
		step?: string
		// The revision to roll back to, by its name or number, such as v3. The last that succeeded, if left out or empty.
		// No revision is deleted for one that is named.
		revision?: string
	}
}

// Has the component this Operation migrates applied as its new type, and waits for it to be healthy. In a step of an
// Operation whose template has attach.hook.migrate only. The Application's rollout applies it, as it would without a migration.
#MigrateComponent: {
	#provider: "operation"
	#do:       "migrate"

	$params: {}
}

// Lets the Tenant or the Project this Operation removes go, and waits until it is gone. In a step of an Operation whose
// template has attach.hook.remove only.
#RemoveTarget: {
	#provider: "operation"
	#do:       "remove"

	$params: {}
}

// Rolls out the new version of the addon, or of the blueprint of the Tenant or the cluster, this Operation upgrades, and waits
// until that has finished. In a step of an Operation whose template has attach.hook.upgrade only.
#UpgradeTarget: {
	#provider: "operation"
	#do:       "upgrade"

	$params: {}
}

// Records something on the target of this Operation: in status.operationStatus of its Application, in the entry for this
// component and cluster. In a step of an Operation only. KubeVela writes it, whoever the steps run as, and nowhere else.
#WriteStatus: {
	#provider: "operation"
	#do:       "write-status"

	$params: {
		// What to record. Merged into what is there: a field set to null is taken out, and a list replaces the one before it.
		patch: {...}
	}
}
