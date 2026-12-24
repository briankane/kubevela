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
		// The step to restart from. From the start, if left out or empty.
		step?: string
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

// Puts the clusters that follow a ClusterBlueprint in waves, to be moved to one of its revisions, and keeps other rollouts
// off them until this Operation is over. Clusters already on the revision are left out. In a step of an Operation whose
// template is in the system namespace only, and refused unless whoever started it may update every cluster in the plan.
#PlanRollout: {
	#provider: "operation"
	#do:       "plan-rollout"

	$params: {
		// The ClusterBlueprint, in the Operation's namespace.
		blueprint: string
		// Its ClusterBlueprintRevision. The newest published, if left out.
		revision?: string
		// In order. A cluster is in the first that picks it.
		waves: [...{
			name: string
			matchLabels?: [string]: string
			// How many at most. The rest are left to the waves after it.
			maxClusters?: int
		}]
	}

	$returns?: {
		revision: string
		// Those with any cluster in them.
		waves: [...{name: string, clusters: [...string]}]
	}
}

// Moves clusters that this Operation planned, and waits until each is healthy. It fails when one is not in time. One that
// was detached meanwhile is passed over.
#RollWave: {
	#provider: "operation"
	#do:       "roll-wave"

	$params: {
		clusters: [...string]
		// How long each has to be healthy, such as 10m.
		timeout: string
	}
}

// Puts back every cluster this Operation moved, and waits until each that is connected is healthy again.
#UndoRollout: {
	#provider: "operation"
	#do:       "undo-rollout"

	$params: {
		timeout: string
	}
}
