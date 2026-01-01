// access.cue
// These ask what whoever runs the Operation may do, before the step does it. In a step of an Operation only. In one that
// nobody started, such as a migration or an addon's hook, they say whether what it changes takes it there. A no ends the
// step and the run, and the calls written after it are not made, unless optional is true: allowed then says so, and reason
// why. KubeVela checks each cluster again when a step reaches it, so leaving these out allows nothing more.

// Whether they may operate on a cluster. It does not say that the cluster exists.
#Cluster: {
	#provider: "access"
	#do:       "cluster"

	$params: {
		name:     string & !=""
		optional: *false | bool
	}

	$returns?: {
		allowed: bool
		reason:  string
	}
}

// Whether they may operate on an Application in the Operation's namespace.
#Application: {
	#provider: "access"
	#do:       "application"

	$params: {
		name:     string & !=""
		optional: *false | bool
	}

	$returns?: {
		allowed: bool
		reason:  string
	}
}

// Whether they may run an OperationTemplate.
#OperationTemplate: {
	#provider: "access"
	#do:       "operation-template"

	$params: {
		name:      string & !=""
		namespace: *"vela-system" | string
		optional:  *false | bool
	}

	$returns?: {
		allowed: bool
		reason:  string
	}
}
