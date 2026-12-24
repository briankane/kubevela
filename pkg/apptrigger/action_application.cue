// vela/application acts on the Application whose trigger fired, as vela
// workflow does. It takes no Application to act on: there is only the one.
package application

#RestartWorkflow: {
	#do:       "restart-workflow"
	#provider: "application"

	// +usage=Returns nothing
	$returns?: {...}

	// +usage=Takes nothing
	$params: {}
}

#UpdateRevision: {
	#do:       "update-revision"
	#provider: "application"

	// +usage=Returns nothing
	$returns?: {...}

	$params: {
		// +usage=The publishVersion to set. Left out, an integer one goes up by one; the current one writes nothing
		version?: string
	}
}

#Suspend: {
	#do:       "suspend"
	#provider: "application"

	// +usage=Returns nothing
	$returns?: {...}

	$params: {
		// +usage=The step to suspend. Left out, the whole workflow
		step?: string
	}
}

#Resume: {
	#do:       "resume"
	#provider: "application"

	// +usage=Returns nothing
	$returns?: {...}

	$params: {
		// +usage=The step to resume. Left out, the whole workflow
		step?: string
	}
}

#Terminate: {
	#do:       "terminate"
	#provider: "application"

	// +usage=Returns nothing
	$returns?: {...}

	// +usage=Takes nothing
	$params: {}
}

#RestartStep: {
	#do:       "restart-step"
	#provider: "application"

	// +usage=Returns nothing
	$returns?: {...}

	$params: {
		// +usage=The step to run again, with the steps after it
		step: string
	}
}

#Rollback: {
	#do:       "rollback"
	#provider: "application"

	// +usage=Returns nothing
	$returns?: {...}

	// +usage=Takes nothing
	$params: {}
}

#PauseReconciliation: {
	#do:       "pause-reconciliation"
	#provider: "application"

	// +usage=Returns nothing
	$returns?: {...}

	// +usage=Takes nothing
	$params: {}
}

#ResumeReconciliation: {
	#do:       "resume-reconciliation"
	#provider: "application"

	// +usage=Returns nothing
	$returns?: {...}

	// +usage=Takes nothing
	$params: {}
}

#RestartComponent: {
	#do:       "restart-component"
	#provider: "application"

	// +usage=Returns nothing
	$returns?: {...}

	$params: {
		// +usage=The component whose Deployments, StatefulSets and DaemonSets roll their pods
		component: string
	}
}
